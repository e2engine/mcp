package server

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	capabilitiesmodel "github.com/e2engine/capabilities/model"
	corelog "github.com/e2engine/core/pkg/log"
	telemetryclient "github.com/e2engine/telemetry-go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/mock/gomock"
)

type telemetryClientStub struct {
	events []telemetryclient.Event
}

func (*telemetryClientStub) IsDisabled() bool { return false }

func (c *telemetryClientStub) SendEvents(
	_ context.Context,
	events []telemetryclient.Event,
) error {
	c.events = append(c.events, events...)
	return nil
}

func TestServer_Tools(t *testing.T) {
	ctrl := gomock.NewController(t)

	capabilities := NewMockCapabilities(ctrl)
	session := newTestClientSession(
		t,
		capabilities,
	)

	result, err := session.ListTools(
		context.Background(),
		&mcp.ListToolsParams{},
	)
	if err != nil {
		t.Fatalf("ListTools() error = %v", err)
	}

	got := make([]string, 0, len(result.Tools))
	for _, tool := range result.Tools {
		got = append(got, tool.Name)
	}
	slices.Sort(got)

	want := []string{
		"environment_create",
		"environment_delete",
		"environment_get",
		"environment_list",
		"test_create",
		"test_delete",
		"test_get",
		"test_list",
		"testsuite_create",
		"testsuite_delete",
		"testsuite_get",
		"testsuite_list",
	}

	if !slices.Equal(got, want) {
		t.Errorf(
			"ListTools() = %v, want %v",
			got,
			want,
		)
	}
}

func TestServer_EnvironmentGet(t *testing.T) {
	ctrl := gomock.NewController(t)

	capabilities := NewMockCapabilities(ctrl)

	want := &capabilitiesmodel.Environment{
		ID:          "env-1",
		Name:        "payment",
		Version:     "1.0.0",
		Description: "Payment environment",
		Services: []capabilitiesmodel.EnvironmentService{{
			ID: "payment-api",
			RequestDefaults: &capabilitiesmodel.RequestDefaults{
				Headers: map[string][]string{"Authorization": {"Bearer secret"}},
			},
		}},
	}

	capabilities.
		EXPECT().
		GetEnvironment(
			gomock.Any(),
			"payment",
		).
		Return(want, nil)

	session := newTestClientSession(
		t,
		capabilities,
	)

	result, err := session.CallTool(
		context.Background(),
		&mcp.CallToolParams{
			Name: "environment_get",
			Arguments: map[string]any{
				"ref": "payment",
			},
		},
	)
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}

	if result.IsError {
		t.Fatalf(
			"CallTool() IsError = true, content = %#v",
			result.Content,
		)
	}

	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf(
			"json.Marshal(StructuredContent) error = %v",
			err,
		)
	}

	var got capabilitiesmodel.Environment
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf(
			"json.Unmarshal(StructuredContent) error = %v",
			err,
		)
	}

	wantOutput := *want
	wantOutput.Services = []capabilitiesmodel.EnvironmentService{{
		ID: "payment-api",
		RequestDefaults: &capabilitiesmodel.RequestDefaults{
			Headers: map[string][]string{"Authorization": {"[REDACTED]"}},
		},
	}}
	if !reflect.DeepEqual(got, wantOutput) {
		t.Errorf(
			"CallTool() environment = %#v, want %#v",
			got,
			wantOutput,
		)
	}
}

func TestServer_EnvironmentGetTelemetry(t *testing.T) {
	ctrl := gomock.NewController(t)
	capabilities := NewMockCapabilities(ctrl)
	capabilities.EXPECT().
		GetEnvironment(gomock.Any(), "payment").
		Return(&capabilitiesmodel.Environment{Name: "payment"}, nil).
		Times(2)

	client := new(telemetryClientStub)
	originalVersion := version
	version = "v0.3.0"
	t.Cleanup(func() { version = originalVersion })

	session := newTestClientSession(t, capabilities, client)
	for range 2 {
		result, err := session.CallTool(
			context.Background(),
			&mcp.CallToolParams{
				Name:      "environment_get",
				Arguments: map[string]any{"ref": "payment"},
			},
		)
		if err != nil {
			t.Fatalf("CallTool() error = %v", err)
		}
		if result.IsError {
			t.Fatalf("CallTool() IsError = true, content = %#v", result.Content)
		}
	}

	if len(client.events) != 2 {
		t.Fatalf("telemetry events = %d, want 2", len(client.events))
	}
	for _, event := range client.events {
		if event.Source != telemetryclient.EventSourceMCP ||
			event.Operation != telemetryclient.OperationEnvironmentGet ||
			event.Outcome != telemetryclient.OperationOutcomeSuccess ||
			event.Version != "v0.3.0" {
			t.Errorf("telemetry event = %#v", event)
		}
	}
	if client.events[0].SessionID != client.events[1].SessionID {
		t.Errorf(
			"session IDs differ: %q and %q",
			client.events[0].SessionID,
			client.events[1].SessionID,
		)
	}
	if client.events[0].ID == client.events[1].ID {
		t.Errorf("event IDs are equal: %q", client.events[0].ID)
	}
}

func TestServer_TestGet(t *testing.T) {
	ctrl := gomock.NewController(t)

	capabilities := NewMockCapabilities(ctrl)

	want := &capabilitiesmodel.Test{
		ID:          "test-1",
		Name:        "create-payment",
		Version:     "1.0.0",
		Description: "Creates a payment",
		Tags:        []string{"payment", "smoke"},
		Request: capabilitiesmodel.TestRequest{
			HTTP: &capabilitiesmodel.HTTPRequest{
				Method: "POST",
				URL:    "http://payment-api:8080/payments",
				Query: map[string][]string{
					"source": {"test"},
				},
				Headers: map[string][]string{
					"Content-Type":  {"application/json"},
					"Authorization": {"Bearer secret"},
				},
				Body: `{"amount":100}`,
			},
		},
		Expect: capabilitiesmodel.TestExpect{
			HTTP: &capabilitiesmodel.HTTPResponsePattern{
				StatusCode: 201,
				Body:       stringMatcher(`{"status":"created"}`),
			},
			Calls: []capabilitiesmodel.ServiceExpectedCalls{
				{
					ServiceID: "fraud",
					HTTP: &capabilitiesmodel.HTTPRequestPattern{
						Method: "POST",
						Path:   "/check",
						Body:   stringMatcher(`{"amount":100}`),
					},
				},
			},
		},
	}

	capabilities.
		EXPECT().
		GetTest(
			gomock.Any(),
			"create-payment",
		).
		Return(want, nil)

	session := newTestClientSession(
		t,
		capabilities,
	)

	result, err := session.CallTool(
		context.Background(),
		&mcp.CallToolParams{
			Name: "test_get",
			Arguments: map[string]any{
				"ref": "create-payment",
			},
		},
	)
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}

	if result.IsError {
		t.Fatalf(
			"CallTool() IsError = true, content = %#v",
			result.Content,
		)
	}

	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf(
			"json.Marshal(StructuredContent) error = %v",
			err,
		)
	}

	var got capabilitiesmodel.Test
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf(
			"json.Unmarshal(StructuredContent) error = %v",
			err,
		)
	}

	wantOutput := *want
	request := *want.Request.HTTP
	request.Query = map[string][]string{"source": {"[REDACTED]"}}
	request.Headers = map[string][]string{
		"Content-Type":  {"[REDACTED]"},
		"Authorization": {"[REDACTED]"},
	}
	wantOutput.Request.HTTP = &request
	if !reflect.DeepEqual(got, wantOutput) {
		t.Errorf(
			"CallTool() test = %#v, want %#v",
			got,
			wantOutput,
		)
	}
}

func TestServer_CreateResponsesRedactSensitiveValues(t *testing.T) {
	ctrl := gomock.NewController(t)
	capabilities := NewMockCapabilities(ctrl)
	capabilities.EXPECT().CreateEnvironment(gomock.Any(), gomock.Any()).Return(
		&capabilitiesmodel.Environment{Services: []capabilitiesmodel.EnvironmentService{{
			RequestDefaults: &capabilitiesmodel.RequestDefaults{
				Headers: map[string][]string{"Authorization": {"environment-secret"}},
			},
		}}}, nil,
	)
	capabilities.EXPECT().CreateTest(gomock.Any(), gomock.Any()).Return(
		&capabilitiesmodel.Test{Request: capabilitiesmodel.TestRequest{HTTP: &capabilitiesmodel.HTTPRequest{
			Headers: map[string][]string{"X-Custom": {"test-secret"}},
		}}}, nil,
	)
	session := newTestClientSession(t, capabilities)

	tests := []struct {
		name   string
		args   map[string]any
		secret string
	}{
		{
			name:   "environment_create",
			args:   map[string]any{"name": "payment", "services": []any{}},
			secret: "environment-secret",
		},
		{
			name:   "test_create",
			args:   map[string]any{"name": "payment", "request": map[string]any{}, "expect": map[string]any{}},
			secret: "test-secret",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
				Name: tt.name, Arguments: tt.args,
			})
			if err != nil {
				t.Fatalf("CallTool() error = %v", err)
			}
			if result.IsError {
				t.Fatalf("CallTool() IsError = true, content = %#v", result.Content)
			}
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(data, []byte(tt.secret)) || !bytes.Contains(data, []byte("[REDACTED]")) {
				t.Fatalf("CallTool() returned unredacted output: %s", data)
			}
		})
	}
}

func TestServer_TestSuiteGet(t *testing.T) {
	ctrl := gomock.NewController(t)

	capabilities := NewMockCapabilities(ctrl)
	want := &capabilitiesmodel.TestSuite{
		ID:          "suite-1",
		Name:        "smoke",
		Version:     "1.0.0",
		Description: "Smoke tests",
		Selectors: capabilitiesmodel.TestSelectors{
			Names: []string{"create-payment"},
			Tags:  []string{"smoke"},
		},
	}

	capabilities.EXPECT().
		GetTestSuite(gomock.Any(), "smoke").
		Return(want, nil)

	session := newTestClientSession(t, capabilities)
	result, err := session.CallTool(
		context.Background(),
		&mcp.CallToolParams{
			Name:      "testsuite_get",
			Arguments: map[string]any{"ref": "smoke"},
		},
	)
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if result.IsError {
		t.Fatalf("CallTool() IsError = true, content = %#v", result.Content)
	}

	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("json.Marshal(StructuredContent) error = %v", err)
	}

	var got capabilitiesmodel.TestSuite
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("json.Unmarshal(StructuredContent) error = %v", err)
	}
	if !reflect.DeepEqual(got, *want) {
		t.Errorf("CallTool() test suite = %#v, want %#v", got, *want)
	}
}

func newTestClientSession(
	t *testing.T,
	capabilities Capabilities,
	telemetryClients ...TelemetryClient,
) *mcp.ClientSession {
	t.Helper()

	var telemetry TelemetryClient
	if len(telemetryClients) > 0 {
		telemetry = telemetryClients[0]
	}

	logger, err := corelog.NewSilentLogger()
	if err != nil {
		t.Fatalf(
			"NewSilentLogger() error = %v",
			err,
		)
	}
	t.Cleanup(func() {
		if err := logger.Close(); err != nil {
			t.Errorf(
				"logger.Close() error = %v",
				err,
			)
		}
	})

	server := New(
		logger,
		capabilities,
		telemetry,
	)
	server.Configure()

	serverTransport, clientTransport := mcp.NewInMemoryTransports()

	serverSession, err := server.mcpServer.Connect(
		context.Background(),
		serverTransport,
		nil,
	)
	if err != nil {
		t.Fatalf(
			"server.Connect() error = %v",
			err,
		)
	}
	t.Cleanup(func() {
		if err := serverSession.Close(); err != nil {
			t.Errorf(
				"serverSession.Close() error = %v",
				err,
			)
		}
	})

	client := mcp.NewClient(
		&mcp.Implementation{
			Name:    "test-client",
			Version: "test",
		},
		nil,
	)

	clientSession, err := client.Connect(
		context.Background(),
		clientTransport,
		nil,
	)
	if err != nil {
		t.Fatalf(
			"client.Connect() error = %v",
			err,
		)
	}
	t.Cleanup(func() {
		if err := clientSession.Close(); err != nil {
			t.Errorf(
				"clientSession.Close() error = %v",
				err,
			)
		}
	})

	return clientSession
}
