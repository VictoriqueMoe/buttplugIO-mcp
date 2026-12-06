package hook

import (
	"context"
	"log/slog"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/engine"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
)

type (
	Manager struct {
		hub     *hub.Hub
		engines []engine.Engine
	}
)

func NewManager(h *hub.Hub, candidates ...engine.Engine) *Manager {
	return &Manager{hub: h, engines: candidates}
}

func (m *Manager) Handle(event engine.Event) {
	go m.react(context.Background(), event)
}

func (m *Manager) react(ctx context.Context, event engine.Event) {
	beats := m.beats(event)
	if len(beats) == 0 {
		return
	}

	toys, err := m.hub.Toys(ctx)
	if err != nil {
		slog.Error("react to Claude Code", "event", event.HookEventName, "error", err)
		return
	}

	m.hub.React(movers(toys), beats)
}

func (m *Manager) beats(event engine.Event) []hub.Beat {
	for _, candidate := range m.engines {
		if candidate.Name() != event.HookEventName {
			continue
		}
		if !candidate.Enabled() {
			return nil
		}

		return candidate.React(event)
	}

	return nil
}
