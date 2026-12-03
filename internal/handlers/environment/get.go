package environment

import (
	"context"

	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type environmentGetHandler struct {
	capabilities Capabilities
}

type getRequest struct {
	Ref string `json:"ref" jsonschema:"environment reference; may be an environment ID, name, or supported reference prefix"`
}

func NewEnvironmentGetHandler(
	capabilities Capabilities,
) handlers.Handler[getRequest, *capabilitiesmodel.Environment] {
	return &environmentGetHandler{
		capabilities: capabilities,
	}
}

func (h *environmentGetHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	req getRequest,
) (*mcp.CallToolResult, *capabilitiesmodel.Environment, error) {
	env, err := h.capabilities.GetEnvironment(
		ctx,
		req.Ref,
	)
	if err != nil {
		return nil, nil, err
	}

	return nil, env, nil
}
