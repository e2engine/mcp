package handlers

import (
	"context"
	"time"

	corekeys "github.com/e2engine/core/pkg/keys"
	"github.com/e2engine/core/pkg/log"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/e2engine/mcp/pkg/keys"
)

type loggingHandler[In, Out any] struct {
	logger log.Logger
	name   string
	next   Handler[In, Out]
}

func WithLogging[In, Out any](
	logger log.Logger,
	name string,
	handler Handler[In, Out],
) Handler[In, Out] {
	return &loggingHandler[In, Out]{
		logger: logger,
		name:   name,
		next:   handler,
	}
}

func (h *loggingHandler[In, Out]) Handle(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input In,
) (*mcp.CallToolResult, Out, error) {
	startedAt := time.Now()

	result, output, err := h.next.Handle(ctx, request, input)

	elapsed := time.Since(startedAt)

	if err != nil {
		h.logger.Error(
			"tool call failed",
			log.String(keys.Tool, h.name),
			log.String(keys.Elapsed, elapsed.String()),
			log.Err(corekeys.Cause, err),
		)
	} else {
		h.logger.Info(
			"tool call succeeded",
			log.String(keys.Tool, h.name),
			log.String(keys.Elapsed, elapsed.String()),
		)
	}

	return result, output, err
}
