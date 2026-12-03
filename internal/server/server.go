package server

import (
	"context"
	"uuid"

	"github.com/e2engine/core/pkg/log"
	telemetryclient "github.com/e2engine/telemetry-go"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/internal/handlers"
	"github.com/e2engine/mcp/internal/handlers/environment"
	"github.com/e2engine/mcp/internal/handlers/test"
	"github.com/e2engine/mcp/internal/handlers/testsuite"
)

var (
	// Injected by the build system.
	version      string
	gitCommit    string
	gitTreeState string
	buildTime    = "1970-01-01T00:00:00Z"
)

type TelemetryClient = handlers.TelemetryClient

type Server struct {
	// cfg
	logger       log.Logger
	mcpServer    *mcp.Server
	capabilities Capabilities
	telemetry    handlers.TelemetryClient
	sessionID    uuid.UUID
}

func New(
	logger log.Logger,
	capabilities Capabilities,
	telemetry handlers.TelemetryClient,
) *Server {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "e2engine-mcp",
			Title:   "E2Engine Model Context Protocol Server",
			Version: version,
		},
		nil,
	)

	return &Server{
		logger:       logger,
		mcpServer:    server,
		capabilities: capabilities,
		telemetry:    telemetry,
		sessionID:    uuid.New(),
	}
}

func instrumentHandler[In, Out any](
	s *Server,
	operation telemetryclient.Operation,
	name string,
	handler handlers.Handler[In, Out],
) handlers.Handler[In, Out] {
	logged := handlers.WithLogging(
		s.logger,
		name,
		handler,
	)

	return handlers.WithTelemetry(
		s.telemetry,
		s.logger,
		s.sessionID,
		operation,
		version,
		logged,
	)
}

func (s *Server) Configure() {
	s.configureEnvironmentTools()
	s.configureTestTools()
	s.configureTestSuiteTools()
}

func (s *Server) configureEnvironmentTools() {
	environmentListHandler := environment.NewEnvironmentListHandler(s.capabilities)
	environmentGetHandler := environment.NewEnvironmentGetHandler(s.capabilities)
	environmentCreateHandler := environment.NewEnvironmentCreateHandler(s.capabilities)
	environmentDeleteHandler := environment.NewEnvironmentDeleteHandler(s.capabilities)

	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "environment_list",
			Description: "Get a list of environments",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationEnvironmentList,
			"environment_list",
			environmentListHandler,
		).Handle,
	)
	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "environment_get",
			Description: "Get an environment by reference",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationEnvironmentGet,
			"environment_get",
			handlers.WithRedaction(environmentGetHandler, handlers.RedactEnvironment),
		).Handle,
	)
	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "environment_create",
			Description: "Create a new environment",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationEnvironmentCreate,
			"environment_create",
			handlers.WithRedaction(environmentCreateHandler, handlers.RedactEnvironment),
		).Handle,
	)
	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "environment_delete",
			Description: "Delete an environment by reference",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationEnvironmentDelete,
			"environment_delete",
			environmentDeleteHandler,
		).Handle,
	)
}

func (s *Server) configureTestTools() {
	testListHandler := test.NewTestListHandler(s.capabilities)
	testGetHandler := test.NewTestGetHandler(s.capabilities)
	testCreateHandler := test.NewTestCreateHandler(s.capabilities)
	testDeleteHandler := test.NewTestDeleteHandler(s.capabilities)

	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "test_list",
			Description: "Get a list of tests",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationTestList,
			"test_list",
			testListHandler,
		).Handle,
	)

	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "test_get",
			Description: "Get a test by reference",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationTestGet,
			"test_get",
			handlers.WithRedaction(testGetHandler, handlers.RedactTest),
		).Handle,
	)
	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "test_create",
			Description: "Create a new test",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationTestCreate,
			"test_create",
			handlers.WithRedaction(testCreateHandler, handlers.RedactTest),
		).Handle,
	)
	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "test_delete",
			Description: "Delete a test by reference",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationTestDelete,
			"test_delete",
			testDeleteHandler,
		).Handle,
	)
}

func (s *Server) configureTestSuiteTools() {
	testSuiteListHandler := testsuite.NewTestSuiteListHandler(s.capabilities)
	testSuiteGetHandler := testsuite.NewTestSuiteGetHandler(s.capabilities)
	testSuiteCreateHandler := testsuite.NewTestSuiteCreateHandler(s.capabilities)
	testSuiteDeleteHandler := testsuite.NewTestSuiteDeleteHandler(s.capabilities)

	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "testsuite_list",
			Description: "Get a list of test suites",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationSuiteList,
			"testsuite_list",
			testSuiteListHandler,
		).Handle,
	)
	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "testsuite_get",
			Description: "Get a test suite by reference",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationSuiteGet,
			"testsuite_get",
			testSuiteGetHandler,
		).Handle,
	)
	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "testsuite_create",
			Description: "Create a new test suite",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationSuiteCreate,
			"testsuite_create",
			testSuiteCreateHandler,
		).Handle,
	)
	mcp.AddTool(
		s.mcpServer,
		&mcp.Tool{
			Name:        "testsuite_delete",
			Description: "Delete a test suite by reference",
		},
		instrumentHandler(
			s,
			telemetryclient.OperationSuiteDelete,
			"testsuite_delete",
			testSuiteDeleteHandler,
		).Handle,
	)
}

func (s *Server) Run(ctx context.Context) error {
	return s.mcpServer.Run(
		ctx,
		&mcp.StdioTransport{},
	)
}
