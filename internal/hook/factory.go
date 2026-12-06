package hook

import (
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/engine"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/engines"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
)

type (
	Settings struct {
		Finished bool
		NeedsYou bool
		Strength float64
		Buzz     time.Duration
		Climb    float64
		Projects string
	}
)

func New(h *hub.Hub, s Settings) *Manager {
	return NewManager(h, newEngines(s)...)
}

func newEngines(s Settings) []engine.Engine {
	return []engine.Engine{
		engines.NewFinished(s.Finished, s.Strength, s.Buzz, s.Climb, s.Projects),
		engines.NewNeedsYou(s.NeedsYou, s.Strength, s.Buzz),
	}
}
