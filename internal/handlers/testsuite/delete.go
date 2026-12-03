package testsuite

import (
	"context"

	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type testSuiteDeleteHandler struct {
	capabilities Capabilities
}

type deleteRequest struct {
	Ref string `json:"ref" jsonschema:"test suite reference; may be a test suite ID, name, or supported reference prefix"`
}

func NewTestSuiteDeleteHandler(
	capabilities Capabilities,
) handlers.Handler[deleteRequest, *capabilitiesmodel.DeleteTestSuiteResult] {
	return &testSuiteDeleteHandler{capabilities: capabilities}
}

func (h *testSuiteDeleteHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	req deleteRequest,
) (*mcp.CallToolResult, *capabilitiesmodel.DeleteTestSuiteResult, error) {
	result, err := h.capabilities.DeleteTestSuite(ctx, req.Ref)
	if err != nil {
		return nil, nil, err
	}

	return nil, result, nil
}
