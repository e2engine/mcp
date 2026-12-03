package environment

import (
	"context"

	capabilitiesapi "github.com/e2engine/capabilities/api"
	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type environmentCreateHandler struct {
	capabilities Capabilities
}

type createRequest struct {
	Name        string                                 `json:"name" jsonschema:"name of the environment"`
	Description string                                 `json:"description,omitempty" jsonschema:"optional description of the environment"`
	Services    []capabilitiesmodel.EnvironmentService `json:"services,omitempty" jsonschema:"services that belong to the environment; omit or use an empty array to create an environment without services"`
}

func NewEnvironmentCreateHandler(
	capabilities Capabilities,
) handlers.Handler[createRequest, *capabilitiesmodel.Environment] {
	return &environmentCreateHandler{
		capabilities: capabilities,
	}
}

func (h *environmentCreateHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	req createRequest,
) (*mcp.CallToolResult, *capabilitiesmodel.Environment, error) {
	env, err := h.capabilities.CreateEnvironment(
		ctx,
		&capabilitiesapi.CreateEnvironmentRequest{
			Name:        req.Name,
			Description: req.Description,
			Services:    req.Services,
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return nil, env, nil
}
