package tools

import (
	"context"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (k toolkit) react(_ context.Context, _ *mcp.CallToolRequest, in hook.Event) (*mcp.CallToolResult, any, error) {
	k.hook.Handle(in)

	return said("Reacting to %s.", in.HookEventName), nil, nil
}
