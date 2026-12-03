package environment

import (
	"context"

	"github.com/e2engine/capabilities/api"
	capabilities "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type environmentListHandler struct {
	capabilities Capabilities
}

type listRequest struct {
	PageSize       int                         `json:"page_size,omitempty" jsonschema:"maximum number of environments to return"`
	Cursor         string                      `json:"cursor,omitempty" jsonschema:"pagination cursor returned by a previous call"`
	OrderBy        capabilities.OrderBy        `json:"order_by,omitempty" jsonschema:"field used to order environments"`
	OrderDirection capabilities.OrderDirection `json:"order_direction,omitempty" jsonschema:"sort direction"`
}

type listResponse struct {
	Environments []capabilities.EnvironmentSummary `json:"environments" jsonschema:"list of environments"`
	Before       string                            `json:"before,omitempty" jsonschema:"pagination cursor for the previous page"`
	After        string                            `json:"after,omitempty" jsonschema:"pagination cursor for the next page"`
}

func NewEnvironmentListHandler(
	c Capabilities,
) handlers.Handler[listRequest, listResponse] {
	return &environmentListHandler{
		capabilities: c,
	}
}

func (h *environmentListHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	input listRequest,
) (*mcp.CallToolResult, listResponse, error) {
	page, err := h.capabilities.ListEnvironments(
		ctx,
		&api.ListEnvironmentsRequest{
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
		Environments: page.Environments,
		Before:       page.Before,
		After:        page.After,
	}, nil
}
