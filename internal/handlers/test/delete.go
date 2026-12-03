package test

import (
	"context"

	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type testDeleteHandler struct {
	capabilities Capabilities
}

type deleteRequest struct {
	Ref string `json:"ref" jsonschema:"test reference; may be a test ID, name, or supported reference prefix"`
}

func NewTestDeleteHandler(
	capabilities Capabilities,
) handlers.Handler[deleteRequest, *capabilitiesmodel.DeleteTestResult] {
	return &testDeleteHandler{
		capabilities: capabilities,
	}
}

func (h *testDeleteHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	req deleteRequest,
) (*mcp.CallToolResult, *capabilitiesmodel.DeleteTestResult, error) {
	result, err := h.capabilities.DeleteTest(
		ctx,
		req.Ref,
	)
	if err != nil {
		return nil, nil, err
	}

	return nil, result, nil
}
