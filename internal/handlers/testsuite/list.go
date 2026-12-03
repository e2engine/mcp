package testsuite

import (
	"context"

	"github.com/e2engine/capabilities/api"
	capabilities "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type testSuiteListHandler struct {
	capabilities Capabilities
}

type listRequest struct {
	PageSize       int                         `json:"page_size,omitempty" jsonschema:"maximum number of test suites to return"`
	Cursor         string                      `json:"cursor,omitempty" jsonschema:"pagination cursor returned by a previous call"`
	OrderBy        capabilities.OrderBy        `json:"order_by,omitempty" jsonschema:"field used to order test suites"`
	OrderDirection capabilities.OrderDirection `json:"order_direction,omitempty" jsonschema:"sort direction"`
}

type listResponse struct {
	TestSuites []capabilities.TestSuiteSummary `json:"test_suites" jsonschema:"list of test suites"`
	Before     string                          `json:"before,omitempty" jsonschema:"pagination cursor for the previous page"`
	After      string                          `json:"after,omitempty" jsonschema:"pagination cursor for the next page"`
}

func NewTestSuiteListHandler(
	c Capabilities,
) handlers.Handler[listRequest, listResponse] {
	return &testSuiteListHandler{capabilities: c}
}

func (h *testSuiteListHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input listRequest,
) (*mcp.CallToolResult, listResponse, error) {
	page, err := h.capabilities.ListTestSuites(
		ctx,
		&api.ListTestSuitesRequest{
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
		TestSuites: page.TestSuites,
		Before:     page.Before,
		After:      page.After,
	}, nil
}
