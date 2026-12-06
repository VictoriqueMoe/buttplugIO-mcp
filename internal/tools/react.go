package tools

import (
	"context"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/engine"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (k toolkit) react(_ context.Context, _ *mcp.CallToolRequest, in engine.Event) (*mcp.CallToolResult, any, error) {
	k.hooks.Handle(in)

	return said("Reacting to %s.", in.HookEventName), nil, nil
}
