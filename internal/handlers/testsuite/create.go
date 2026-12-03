package testsuite

import (
	"context"

	capabilitiesapi "github.com/e2engine/capabilities/api"
	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
)

type testSuiteCreateHandler struct {
	capabilities Capabilities
}

type createRequest struct {
	Name        string                          `json:"name" jsonschema:"name of the test suite"`
	Description string                          `json:"description,omitempty" jsonschema:"optional description of the test suite"`
	Selectors   capabilitiesmodel.TestSelectors `json:"selectors" jsonschema:"selectors identifying tests included in the test suite"`
}

func NewTestSuiteCreateHandler(
	capabilities Capabilities,
) handlers.Handler[createRequest, *capabilitiesmodel.TestSuite] {
	return &testSuiteCreateHandler{capabilities: capabilities}
}

func (h *testSuiteCreateHandler) Handle(
	ctx context.Context,
	_ *mcp.CallToolRequest,
	req createRequest,
) (*mcp.CallToolResult, *capabilitiesmodel.TestSuite, error) {
	testSuite, err := h.capabilities.CreateTestSuite(
		ctx,
		&capabilitiesapi.CreateTestSuiteRequest{
			Name:        req.Name,
			Description: req.Description,
			Selectors:   req.Selectors,
		},
	)
	if err != nil {
		return nil, nil, err
	}

	return nil, testSuite, nil
}
