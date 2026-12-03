package test

import (
	"context"

	"github.com/e2engine/capabilities/api"
	capabilities "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type testListHandler struct {
	capabilities Capabilities
}

type listRequest struct {
	PageSize       int                         `json:"page_size,omitempty" jsonschema:"maximum number of tests to return"`
	Cursor         string                      `json:"cursor,omitempty" jsonschema:"pagination cursor returned by a previous call"`
	OrderBy        capabilities.OrderBy        `json:"order_by,omitempty" jsonschema:"field used to order tests"`
	OrderDirection capabilities.OrderDirection `json:"order_direction,omitempty" jsonschema:"sort direction"`
}

type listResponse struct {
	Tests  []capabilities.TestSummary `json:"tests" jsonschema:"list of tests"`
	Before string                     `json:"before,omitempty" jsonschema:"pagination cursor for the previous page"`
	After  string                     `json:"after,omitempty" jsonschema:"pagination cursor for the next page"`
}

func NewTestListHandler(
	c Capabilities,
) handlers.Handler[listRequest, listResponse] {
	return &testListHandler{
		capabilities: c,
	}
}

func (h *testListHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input listRequest,
) (*mcp.CallToolResult, listResponse, error) {
	page, err := h.capabilities.ListTests(
		ctx,
		&api.ListTestsRequest{
			PageSize:       input.PageSize,
			Cursor:         input.Cursor,
			OrderBy:        input.OrderBy,
			OrderDirection: input.OrderDirection,
		},
	)
	if err != nil {
		return nil, listResponse{}, err
	}

	return nil, listResponse{
		Tests:  page.Tests,
		Before: page.Before,
		After:  page.After,
	}, nil
}
