package testsuite

import (
	"context"

	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type testSuiteGetHandler struct {
	capabilities Capabilities
}

type getRequest struct {
	Ref string `json:"ref" jsonschema:"test suite reference; may be a test suite ID, name, or supported reference prefix"`
}

func NewTestSuiteGetHandler(
	capabilities Capabilities,
) handlers.Handler[getRequest, *capabilitiesmodel.TestSuite] {
	return &testSuiteGetHandler{capabilities: capabilities}
}

func (h *testSuiteGetHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	req getRequest,
) (*mcp.CallToolResult, *capabilitiesmodel.TestSuite, error) {
	testSuite, err := h.capabilities.GetTestSuite(ctx, req.Ref)
	if err != nil {
		return nil, nil, err
	}

	return nil, testSuite, nil
}
