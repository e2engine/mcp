package environment

import (
	"context"

	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type environmentDeleteHandler struct {
	capabilities Capabilities
}

type deleteRequest struct {
	Ref string `json:"ref" jsonschema:"environment reference; may be an environment ID, name, or supported reference prefix"`
}

func NewEnvironmentDeleteHandler(
	capabilities Capabilities,
) handlers.Handler[deleteRequest, *capabilitiesmodel.DeleteEnvironmentResult] {
	return &environmentDeleteHandler{
		capabilities: capabilities,
	}
}

func (h *environmentDeleteHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	req deleteRequest,
) (*mcp.CallToolResult, *capabilitiesmodel.DeleteEnvironmentResult, error) {
	result, err := h.capabilities.DeleteEnvironment(
		ctx,
		req.Ref,
	)
	if err != nil {
		return nil, nil, err
	}

	return nil, result, nil
}
