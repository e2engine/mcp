package handlers

import (
	"context"
	"errors"
	"testing"
	"uuid"

	coreerrors "github.com/e2engine/core/pkg/errors"
	telemetryclient "github.com/e2engine/telemetry-go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type telemetryClientStub struct {
	disabled bool
	err      error
	ctx      context.Context
	events   []telemetryclient.Event
}

func (c *telemetryClientStub) IsDisabled() bool {
	return c.disabled
}

func (c *telemetryClientStub) SendEvents(
	ctx context.Context,
	events []telemetryclient.Event,
) error {
	c.ctx = ctx
	c.events = append(c.events, events...)
	return c.err
}

func TestTelemetryHandler_Handle(t *testing.T) {
	sessionID := uuid.New()
	result := &mcp.CallToolResult{}
	request := &mcp.CallToolRequest{}
	ctx := context.Background()

	next := &fakeHandler[string, string]{
		result: result,
		output: "output",
	}
	client := new(telemetryClientStub)
	logger := new(fakeLogger)

	handler := WithTelemetry(
		client,
		logger,
		sessionID,
		telemetryclient.OperationEnvironmentGet,
		"v0.3.0",
		next,
	)

	gotResult, gotOutput, err := handler.Handle(ctx, request, "input")
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if gotResult != result {
		t.Errorf("Handle() result = %#v, want %#v", gotResult, result)
	}
	if gotOutput != "output" {
		t.Errorf("Handle() output = %q, want %q", gotOutput, "output")
	}
	if !next.called || next.gotContext != ctx || next.gotRequest != request || next.gotInput != "input" {
		t.Error("wrapped handler did not receive the original call")
	}

	if client.ctx != ctx {
		t.Error("telemetry client did not receive the original context")
	}
	if len(client.events) != 1 {
		t.Fatalf("telemetry events = %d, want 1", len(client.events))
	}

	event := client.events[0]
	if event.SessionID != sessionID {
		t.Errorf("SessionID = %q, want %q", event.SessionID, sessionID)
	}
	if event.Source != telemetryclient.EventSourceMCP {
		t.Errorf("Source = %q, want %q", event.Source, telemetryclient.EventSourceMCP)
	}
	if event.Operation != telemetryclient.OperationEnvironmentGet {
		t.Errorf("Operation = %q, want %q", event.Operation, telemetryclient.OperationEnvironmentGet)
	}
	if event.Outcome != telemetryclient.OperationOutcomeSuccess {
		t.Errorf("Outcome = %q, want %q", event.Outcome, telemetryclient.OperationOutcomeSuccess)
	}
	if event.Version != "v0.3.0" {
		t.Errorf("Version = %q, want %q", event.Version, "v0.3.0")
	}
	if event.ID == (uuid.UUID{}) {
		t.Error("ID is empty")
	}
	if event.DurationMS < 0 {
		t.Errorf("DurationMS = %d, want non-negative", event.DurationMS)
	}
}

func TestTelemetryHandler_Disabled(t *testing.T) {
	next := &fakeHandler[string, string]{output: "output"}
	client := &telemetryClientStub{disabled: true}

	handler := WithTelemetry(
		client,
		new(fakeLogger),
		uuid.New(),
		telemetryclient.OperationTestList,
		"v0.3.0",
		next,
	)

	_, _, err := handler.Handle(context.Background(), nil, "input")
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if len(client.events) != 0 {
		t.Errorf("telemetry events = %d, want 0", len(client.events))
	}
}

func TestTelemetryHandler_SendFailureDoesNotAffectToolResult(t *testing.T) {
	errHandler := errors.New("handler error")
	errTelemetry := errors.New("telemetry error")
	next := &fakeHandler[string, string]{
		output: "output",
		err:    errHandler,
	}
	client := &telemetryClientStub{err: errTelemetry}
	logger := new(fakeLogger)

	handler := WithTelemetry(
		client,
		logger,
		uuid.New(),
		telemetryclient.OperationSuiteDelete,
		"v0.3.0",
		next,
	)

	_, output, err := handler.Handle(context.Background(), nil, "input")
	if !errors.Is(err, errHandler) {
		t.Fatalf("Handle() error = %v, want %v", err, errHandler)
	}
	if output != "output" {
		t.Errorf("Handle() output = %q, want %q", output, "output")
	}
	if len(client.events) != 1 {
		t.Fatalf("telemetry events = %d, want 1", len(client.events))
	}
	if len(logger.calls) != 1 || logger.calls[0].message != "failed to send telemetry event" {
		t.Errorf("logger calls = %#v, want one telemetry failure debug log", logger.calls)
	}
}

func TestGetTelemetryResult(t *testing.T) {
	tests := []struct {
		name         string
		err          error
		wantOutcome  telemetryclient.OperationOutcome
		wantCategory telemetryclient.OperationErrorCategory
		wantCode     telemetryclient.OperationErrorCode
	}{
		{name: "success", wantOutcome: telemetryclient.OperationOutcomeSuccess},
		{
			name:         "timeout",
			err:          context.DeadlineExceeded,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryTimeout,
			wantCode:     telemetryclient.OperationErrorCodeTimeout,
		},
		{
			name:         "invalid payload",
			err:          coreerrors.ErrInvalidSpec,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryValidation,
			wantCode:     telemetryclient.OperationErrorCodeInvalidPayload,
		},
		{
			name:         "invalid cursor",
			err:          coreerrors.ErrInvalidCursor,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryValidation,
			wantCode:     telemetryclient.OperationErrorCodeInvalidPageTraversal,
		},
		{
			name:         "ambiguous prefix",
			err:          coreerrors.ErrEntityPrefixAmbiguous,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryValidation,
			wantCode:     telemetryclient.OperationErrorCodeTooManyResults,
		},
		{
			name:         "not found",
			err:          coreerrors.ErrEntityNotFound,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryNotFound,
			wantCode:     telemetryclient.OperationErrorCodeResourceNotFound,
		},
		{
			name:         "already exists",
			err:          coreerrors.ErrEntityAlreadyExists,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryConflict,
			wantCode:     telemetryclient.OperationErrorCodeResourceAlreadyExists,
		},
		{
			name:         "conflict",
			err:          coreerrors.ErrEntityConflict,
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryConflict,
			wantCode:     telemetryclient.OperationErrorCodeResourceConflict,
		},
		{
			name:         "unknown",
			err:          errors.New("unknown"),
			wantOutcome:  telemetryclient.OperationOutcomeError,
			wantCategory: telemetryclient.OperationErrorCategoryUnknown,
			wantCode:     telemetryclient.OperationErrorCodeUnknownError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			outcome, category, code := getTelemetryResult(test.err)
			if outcome != test.wantOutcome || category != test.wantCategory || code != test.wantCode {
				t.Errorf(
					"getTelemetryResult() = (%q, %q, %q), want (%q, %q, %q)",
					outcome,
					category,
					code,
					test.wantOutcome,
					test.wantCategory,
					test.wantCode,
				)
			}
		})
	}
}
