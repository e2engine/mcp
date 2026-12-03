package server

import (
	"github.com/e2engine/mcp/internal/handlers/environment"
	"github.com/e2engine/mcp/internal/handlers/test"
	"github.com/e2engine/mcp/internal/handlers/testsuite"
)

type Capabilities interface {
	environment.Capabilities
	test.Capabilities
	testsuite.Capabilities
}

//go:generate go run -mod=mod go.uber.org/mock/mockgen -source=capabilities.go -destination=mock_capabilities_test.go -package=server
