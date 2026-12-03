ROOT_PATH := $(dir $(realpath $(lastword $(MAKEFILE_LIST))))
COVERAGE_PATH := $(ROOT_PATH).coverage/
BIN_PATH ?= $(ROOT_PATH)bin
MOCK_GENERATED_PATHS := ':(glob)**/mock_*_test.go'

# Use the locally installed Go toolchain.
export GOTOOLCHAIN=local

# Ensure our local tools are preferred
export PATH := $(ROOT_PATH)tools/bin:$(PATH)

include $(ROOT_PATH)tools/tools.mk

GORELEASER ?= goreleaser
MCPB_TOOL := $(MCPB_LINK)
MCPB_OUTPUT ?= $(ROOT_PATH)release/mcpb
MCP_SERVER_JSON ?= $(ROOT_PATH)release/server.json
GORELEASER_GIT_ENV := \
	GIT_CONFIG_COUNT=2 \
	GIT_CONFIG_KEY_0=remote.origin.url \
	GIT_CONFIG_VALUE_0=https://github.com/e2engine/mcp.git \
	GIT_CONFIG_KEY_1=remote.origin.fetch \
	GIT_CONFIG_VALUE_1=+refs/heads/*:refs/remotes/origin/*

.PHONY: mockgen
mockgen: install-mockgen
	@echo "Generating mocks..."
	@go generate ./...
	@git diff HEAD --exit-code -- $(MOCK_GENERATED_PATHS)
	@test -z "$$(git ls-files --others --exclude-standard -- $(MOCK_GENERATED_PATHS))"

.PHONY: lint
lint: install-golangci-lint
	@echo "Running Go linter..."
	$(GOLANGCI_LINT) run
	cd tools && $(GOLANGCI_LINT) run --config $(ROOT_PATH).golangci.yml ./mcpb/...

.PHONY: vulncheck
vulncheck: install-govulncheck
	@echo "Checking for known vulnerabilities..."
	$(GOVULNCHECK) ./...

.PHONY: test
test:
	@echo "Running tests..."
	@go clean -testcache
	@go test ./... -count=1 -timeout=600s
	@go -C tools test ./mcpb/... -count=1 -timeout=600s

.PHONY: test-cov
test-cov:
	@echo "Running tests with coverage..."
	@go clean -testcache
	@rm -rf $(COVERAGE_PATH)
	@mkdir -p $(COVERAGE_PATH)
	@go test -v -coverpkg=./... ./... -coverprofile $(COVERAGE_PATH)coverage.txt -count=1 -timeout=600s -tags=debug
	@go tool cover -func=$(COVERAGE_PATH)coverage.txt -o $(COVERAGE_PATH)functions.txt
	@go tool cover -html=$(COVERAGE_PATH)coverage.txt -o $(COVERAGE_PATH)coverage.html

.PHONY: test-race
test-race:
	@echo "Running tests with race detector..."
	@go clean -testcache
	@go test ./... -race -count=1 -timeout=600s
	@go -C tools test ./mcpb/... -race -count=1 -timeout=600s

.PHONY: verify
verify: mockgen lint vulncheck test-race
	@echo "All verifications passed successfully."

.PHONY: release-check
release-check:
	@command -v $(GORELEASER) >/dev/null || { \
		echo "GoReleaser is not installed: https://goreleaser.com/install/"; \
		exit 1; \
	}
	$(GORELEASER_GIT_ENV) $(GORELEASER) check

.PHONY: release-snapshot
release-snapshot: release-check install-mcpb
	$(GORELEASER_GIT_ENV) $(GORELEASER) build --snapshot --clean
	$(MCPB_TOOL) pack \
		-artifacts $(ROOT_PATH)dist/artifacts.json \
		-output $(MCPB_OUTPUT) \
		-server-json $(MCP_SERVER_JSON)
	$(MCPB_TOOL) validate \
		-bundles $(MCPB_OUTPUT) \
		-server-json $(MCP_SERVER_JSON)
	$(GORELEASER_GIT_ENV) $(GORELEASER) release --snapshot --clean --skip=publish
	$(MCPB_TOOL) validate \
		-bundles $(MCPB_OUTPUT) \
		-server-json $(MCP_SERVER_JSON)

.PHONY: mcpb
mcpb: install-mcpb
	$(MCPB_TOOL) pack \
		-artifacts $(ROOT_PATH)dist/artifacts.json \
		-output $(MCPB_OUTPUT) \
		-server-json $(MCP_SERVER_JSON) \
		$(if $(MCPB_VERSION),-version $(MCPB_VERSION)) \
		$(if $(RELEASE_TAG),-tag $(RELEASE_TAG))

.PHONY: mcpb-validate
mcpb-validate: install-mcpb
	$(MCPB_TOOL) validate \
		-bundles $(MCPB_OUTPUT) \
		-server-json $(MCP_SERVER_JSON)

.PHONY: release-preflight
release-preflight: release-check
	@if grep -q '^replace github.com/e2engine/' go.mod; then \
		echo "Local E2Engine module replacements must be removed before release."; \
		exit 1; \
	fi

VERSION_PKG := github.com/e2engine/mcp/internal/server

VERSION ?= $(shell git describe --tags --exact-match 2>/dev/null || echo dev)
TELEMETRY_BASE_URL ?= https://telemetry.e2engine.dev
E2E_VERSION ?= v0.0.0-e2e
E2E_TELEMETRY_BASE_URL ?= http://127.0.0.1:39093

BUILD_TIME ?= $(shell date -u +'%Y-%m-%dT%H:%M:%SZ')
GIT_COMMIT ?= $(shell git rev-parse HEAD)
GIT_TREE_STATE ?= $(shell if git diff --quiet --ignore-submodules HEAD; then echo "clean"; else echo "dirty"; fi)

GOOS ?= $(shell uname -s | tr '[:upper:]' '[:lower:]')
GOARCH ?= $(shell uname -m)
ifeq ($(GOARCH), x86_64)
	override GOARCH = amd64
else ifeq ($(GOARCH), aarch64)
	override GOARCH = arm64
endif

MCP_BINARY ?= $(BIN_PATH)/e2engine-mcp-$(GOOS)-$(GOARCH)$(shell [ "$(GOOS)" = windows ] && echo .exe)
E2E_MCP_PATH ?= $(BIN_PATH)/e2engine-mcp-e2e$(shell [ "$(GOOS)" = windows ] && echo .exe)

define build_mcp_binary
	@mkdir -p $(dir $(1))
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build \
		-ldflags "-s -w \
		-X $(VERSION_PKG).version=$(2) \
		-X $(VERSION_PKG).buildTime=$(BUILD_TIME) \
		-X $(VERSION_PKG).gitCommit=$(GIT_COMMIT) \
		-X $(VERSION_PKG).gitTreeState=$(GIT_TREE_STATE) \
		-X github.com/e2engine/telemetry-go.defaultBaseURL=$(3)" \
		-o $(1) \
		./cmd/mcp
endef

.PHONY: build
build:
	@echo "Building E2Engine MCP..."
	@rm -f $(MCP_BINARY)
	$(call build_mcp_binary,$(MCP_BINARY),$(VERSION),$(TELEMETRY_BASE_URL))

.PHONY: build-e2e
build-e2e:
	@echo "Building E2Engine MCP for E2E tests..."
	$(call build_mcp_binary,$(E2E_MCP_PATH),$(E2E_VERSION),$(E2E_TELEMETRY_BASE_URL))

.PHONY: run-inspector
run-inspector:
	@echo "Running Model Context Protocol Inspector..."
	npx @modelcontextprotocol/inspector $(MCP_BINARY)
