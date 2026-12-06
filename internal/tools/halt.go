package tools

import (
	"context"
	"fmt"

	"github.com/VictoriqueMoe/buttplug-go/toy"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	haltInput struct {
		Toy     string  `json:"toy,omitzero" jsonschema:"the toy's slot number, model or nickname; leave out to stop every toy"`
		Feature *uint32 `json:"feature,omitzero" jsonschema:"one feature number of that toy; leave out to stop the whole toy"`
		Kind    string  `json:"kind,omitzero" jsonschema:"movement or sensing; leave out to stop both"`
	}
)

func (k toolkit) halt(ctx context.Context, _ *mcp.CallToolRequest, in haltInput) (*mcp.CallToolResult, any, error) {
	scope := hub.Scope{Feature: in.Feature}

	switch in.Kind {
	case "":
	case "movement":
		scope.Kinds = []toy.Kind{toy.Movement}
	case "sensing":
		scope.Kinds = []toy.Kind{toy.Sensing}
	default:
		return nil, nil, fmt.Errorf("%q: %w", in.Kind, ErrKind)
	}

	if in.Toy == "" && in.Feature != nil {
		return nil, nil, ErrFeatureWithoutToy
	}

	if in.Toy != "" {
		t, err := k.hub.Toy(ctx, in.Toy)
		if err != nil {
			return nil, nil, err
		}
		scope.Toy = t
	}

	if err := k.hub.Halt(ctx, scope); err != nil {
		return nil, nil, err
	}

	return said("Stopped."), nil, nil
}
