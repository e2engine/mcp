package handlers

import (
	"context"
	stderrors "errors"
	"time"
	"uuid"

	coreerrors "github.com/e2engine/core/pkg/errors"
	"github.com/e2engine/core/pkg/log"
	telemetryclient "github.com/e2engine/telemetry-go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type TelemetryClient interface {
	IsDisabled() bool
	SendEvents(ctx context.Context, events []telemetryclient.Event) error
}

type telemetryHandler[In, Out any] struct {
	client    TelemetryClient
	logger    log.Logger
	sessionID uuid.UUID
	operation telemetryclient.Operation
	version   string
	next      Handler[In, Out]
}

func WithTelemetry[In, Out any](
	client TelemetryClient,
	logger log.Logger,
	sessionID uuid.UUID,
	operation telemetryclient.Operation,
	version string,
	handler Handler[In, Out],
) Handler[In, Out] {
	return &telemetryHandler[In, Out]{
		client:    client,
		logger:    logger,
		sessionID: sessionID,
		operation: operation,
		version:   version,
		next:      handler,
	}
}

func (h *telemetryHandler[In, Out]) Handle(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input In,
) (*mcp.CallToolResult, Out, error) {
	startedAt := time.Now()

	result, output, err := h.next.Handle(ctx, request, input)

	if h.client == nil || h.client.IsDisabled() {
		return result, output, err
	}

	outcome, errorCategory, errorCode := getTelemetryResult(err)
	event := telemetryclient.NewEvent(
		h.sessionID,
		telemetryclient.EventSourceMCP,
		h.operation,
		outcome,
		time.Since(startedAt),
		errorCategory,
		errorCode,
		h.version,
	)

	if telemetryErr := h.client.SendEvents(
		ctx,
		[]telemetryclient.Event{event},
	); telemetryErr != nil {
		h.logger.Debug(
			"failed to send telemetry event",
			log.Err("err", telemetryErr),
		)
	}

	return result, output, err
}

func getTelemetryResult(err error) (
	outcome telemetryclient.OperationOutcome,
	category telemetryclient.OperationErrorCategory,
	code telemetryclient.OperationErrorCode,
) {
	if err == nil {
		return telemetryclient.OperationOutcomeSuccess, "", ""
	}

	switch {
	case stderrors.Is(err, context.DeadlineExceeded):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryTimeout,
			telemetryclient.OperationErrorCodeTimeout
	case stderrors.Is(err, coreerrors.ErrInvalidSpec),
		stderrors.Is(err, coreerrors.ErrInvalidRequestParameters),
		stderrors.Is(err, coreerrors.ErrCannotParseSpec),
		stderrors.Is(err, coreerrors.ErrInaccessiblePath):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryValidation,
			telemetryclient.OperationErrorCodeInvalidPayload
	case stderrors.Is(err, coreerrors.ErrInvalidCursor):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryValidation,
			telemetryclient.OperationErrorCodeInvalidPageTraversal
	case stderrors.Is(err, coreerrors.ErrEntityPrefixAmbiguous),
		stderrors.Is(err, coreerrors.ErrExceededTestsLimit):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryValidation,
			telemetryclient.OperationErrorCodeTooManyResults
	case stderrors.Is(err, coreerrors.ErrEntityNotFound):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryNotFound,
			telemetryclient.OperationErrorCodeResourceNotFound
	case stderrors.Is(err, coreerrors.ErrEntityAlreadyExists):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryConflict,
			telemetryclient.OperationErrorCodeResourceAlreadyExists
	case stderrors.Is(err, coreerrors.ErrEntityConflict):
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryConflict,
			telemetryclient.OperationErrorCodeResourceConflict
	default:
		return telemetryclient.OperationOutcomeError,
			telemetryclient.OperationErrorCategoryUnknown,
			telemetryclient.OperationErrorCodeUnknownError
	}
}
