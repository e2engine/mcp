package test

import (
	"context"

	capabilitiesapi "github.com/e2engine/capabilities/api"
	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type testCreateHandler struct {
	capabilities Capabilities
}

type createRequest struct {
	Name        string                        `json:"name" jsonschema:"name of the test"`
	Description string                        `json:"description,omitempty" jsonschema:"optional description of the test"`
	Tags        []string                      `json:"tags,omitempty" jsonschema:"tags associated with the test"`
	Request     capabilitiesmodel.TestRequest `json:"request" jsonschema:"test request"`
	Expect      capabilitiesmodel.TestExpect  `json:"expect" jsonschema:"expected test result"`
}

func NewTestCreateHandler(
	capabilities Capabilities,
) handlers.Handler[createRequest, *capabilitiesmodel.Test] {
	return &testCreateHandler{
		capabilities: capabilities,
	}
}

func (h *testCreateHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	req createRequest,
) (*mcp.CallToolResult, *capabilitiesmodel.Test, error) {
	test, err := h.capabilities.CreateTest(
		ctx,
		&capabilitiesapi.CreateTestRequest{
			Name:        req.Name,
			Description: req.Description,
			Tags:        req.Tags,
			Request:     req.Request,
			Expect:      req.Expect,
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return nil, test, nil
}
