package engines

import (
	"slices"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/engine"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
)

type (
	NeedsYou struct {
		enabled  bool
		strength float64
		buzz     time.Duration
	}
)

var needing = []string{"permission_prompt", "idle_prompt", "elicitation_dialog", "elicitation_url_dialog", "agent_needs_input"}

func NewNeedsYou(enabled bool, strength float64, buzz time.Duration) *NeedsYou {
	return &NeedsYou{enabled: enabled, strength: strength, buzz: buzz}
}

func (n *NeedsYou) Name() string {
	return "Notification"
}

func (n *NeedsYou) Enabled() bool {
	return n.enabled
}

func (n *NeedsYou) React(event engine.Event) []hub.Beat {
	if !slices.Contains(needing, event.NotificationType) {
		return nil
	}

	return hub.Pulses(2, hub.Level{Strength: n.strength}, n.buzz)
}
