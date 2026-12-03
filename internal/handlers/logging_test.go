package handlers

import (
	"context"
	"errors"
	"testing"

	"github.com/e2engine/core/pkg/log"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeHandler[In, Out any] struct {
	result *mcp.CallToolResult
	output Out
	err    error

	gotContext context.Context
	gotRequest *mcp.CallToolRequest
	gotInput   In
	called     bool
}

func (h *fakeHandler[In, Out]) Handle(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input In,
) (*mcp.CallToolResult, Out, error) {
	h.called = true
	h.gotContext = ctx
	h.gotRequest = request
	h.gotInput = input

	return h.result, h.output, h.err
}

type logCall struct {
	level   log.Level
	message string
	fields  []log.Field
}

type fakeLogger struct {
	calls []logCall
}

func (l *fakeLogger) Log(
	level log.Level,
	message string,
	fields ...log.Field,
) {
	l.calls = append(l.calls, logCall{
		level:   level,
		message: message,
		fields:  fields,
	})
}

func (l *fakeLogger) LogRecord(_ log.Record) {}

func (l *fakeLogger) Debug(
	message string,
	fields ...log.Field,
) {
	l.Log(log.LevelDebug, message, fields...)
}

func (l *fakeLogger) Info(
	message string,
	fields ...log.Field,
) {
	l.Log(log.LevelInfo, message, fields...)
}

func (l *fakeLogger) Warn(
	message string,
	fields ...log.Field,
) {
	l.Log(log.LevelWarn, message, fields...)
}

func (l *fakeLogger) Error(
	message string,
	fields ...log.Field,
) {
	l.Log(log.LevelError, message, fields...)
}

func (l *fakeLogger) With(_ ...log.Field) log.Logger {
	return l
}

func (l *fakeLogger) Close() error {
	return nil
}

func TestLoggingHandler_Handle(t *testing.T) {
	errHandler := errors.New("handler error")

	tests := []struct {
		name string

		nextResult *mcp.CallToolResult
		nextOutput string
		nextErr    error

		wantLevel   log.Level
		wantMessage string
		wantFields  int
	}{
		{
			name:        "logs successful call",
			nextResult:  &mcp.CallToolResult{},
			nextOutput:  "output",
			wantLevel:   log.LevelInfo,
			wantMessage: "tool call succeeded",
			wantFields:  2,
		},
		{
			name:        "logs failed call",
			nextOutput:  "output",
			nextErr:     errHandler,
			wantLevel:   log.LevelError,
			wantMessage: "tool call failed",
			wantFields:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := &fakeLogger{}

			next := &fakeHandler[string, string]{
				result: tt.nextResult,
				output: tt.nextOutput,
				err:    tt.nextErr,
			}

			handler := WithLogging(
				logger,
				"environment_test",
				next,
			)

			ctx := context.Background()
			request := &mcp.CallToolRequest{}

			result, output, err := handler.Handle(
				ctx,
				request,
				"input",
			)

			if !next.called {
				t.Fatal("next handler was not called")
			}

			if next.gotContext != ctx {
				t.Error("context was not passed unchanged")
			}

			if next.gotRequest != request {
				t.Error("request was not passed unchanged")
			}

			if next.gotInput != "input" {
				t.Errorf(
					"input = %q, want %q",
					next.gotInput,
					"input",
				)
			}

			if result != tt.nextResult {
				t.Errorf(
					"result = %#v, want %#v",
					result,
					tt.nextResult,
				)
			}

			if output != tt.nextOutput {
				t.Errorf(
					"output = %q, want %q",
					output,
					tt.nextOutput,
				)
			}

			if !errors.Is(err, tt.nextErr) {
				t.Errorf(
					"error = %v, want %v",
					err,
					tt.nextErr,
				)
			}

			if len(logger.calls) != 1 {
				t.Fatalf(
					"log calls = %d, want 1",
					len(logger.calls),
				)
			}

			call := logger.calls[0]

			if call.level != tt.wantLevel {
				t.Errorf(
					"log level = %v, want %v",
					call.level,
					tt.wantLevel,
				)
			}

			if call.message != tt.wantMessage {
				t.Errorf(
					"log message = %q, want %q",
					call.message,
					tt.wantMessage,
				)
			}

			if len(call.fields) != tt.wantFields {
				t.Errorf(
					"log fields = %d, want %d",
					len(call.fields),
					tt.wantFields,
				)
			}
		})
	}
}
