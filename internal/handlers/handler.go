package handlers

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Handler[In, Out any] interface {
	Handle(
		ctx context.Context,
		request *mcp.CallToolRequest,
		input In,
	) (result *mcp.CallToolResult, output Out, _ error)
}
