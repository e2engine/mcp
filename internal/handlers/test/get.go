package test

import (
	"context"

	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type testGetHandler struct {
	capabilities Capabilities
}

type getRequest struct {
	Ref string `json:"ref" jsonschema:"test reference; may be a test ID, name, or supported reference prefix"`
}

func NewTestGetHandler(
	capabilities Capabilities,
) handlers.Handler[getRequest, *capabilitiesmodel.Test] {
	return &testGetHandler{
		capabilities: capabilities,
	}
}

func (h *testGetHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	req getRequest,
) (*mcp.CallToolResult, *capabilitiesmodel.Test, error) {
	test, err := h.capabilities.GetTest(
		ctx,
		req.Ref,
	)
	if err != nil {
		return nil, nil, err
	}

	return nil, test, nil
}
