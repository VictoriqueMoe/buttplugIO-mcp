package hook

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
)

type (
	Settings struct {
		Strength float64
		Buzz     time.Duration
		Climb    float64
		Projects string
	}

	Hook struct {
		hub      *hub.Hub
		settings Settings
		mu       sync.Mutex
		tallies  map[string]*tally
	}
)

var needsYou = []string{"permission_prompt", "idle_prompt", "elicitation_dialog", "elicitation_url_dialog", "agent_needs_input"}

func New(h *hub.Hub, s Settings) *Hook {
	return &Hook{hub: h, settings: s, tallies: make(map[string]*tally)}
}

func (k *Hook) Handle(event Event) {
	go k.react(context.Background(), event)
}

func (k *Hook) react(ctx context.Context, event Event) {
	var beats []hub.Beat

	switch {
	case event.HookEventName == "Stop":
		beats = buzzes(1, k.finished(event), k.settings.Buzz)
	case event.HookEventName == "Notification" && slices.Contains(needsYou, event.NotificationType):
		beats = buzzes(2, k.settings.Strength, k.settings.Buzz)
	default:
		return
	}

	toys, err := k.hub.Toys(ctx)
	if err != nil {
		slog.Error("react to Claude Code", "event", event.HookEventName, "error", err)
		return
	}

	k.hub.React(movers(toys), beats)
}

func (k *Hook) finished(event Event) float64 {
	said, err := Matches(k.settings.Projects, event.TranscriptPath)
	if err != nil {
		slog.Error("count what Claude said", "transcript", event.TranscriptPath, "error", err)
	}

	k.mu.Lock()
	defer k.mu.Unlock()

	counts, ok := k.tallies[event.SessionID]
	if !ok {
		counts = newTally(k.settings.Strength)
		k.tallies[event.SessionID] = counts
	}

	found := counts.add(event.LastAssistantMessage, said)
	if found == 0 {
		return k.settings.Strength
	}

	return counts.raise(found, k.settings.Climb)
}

func buzzes(times int, strength float64, length time.Duration) []hub.Beat {
	var beats []hub.Beat
	for i := range times {
		if i > 0 {
			beats = append(beats, hub.Beat{Level: hub.Off, For: length})
		}
		beats = append(beats, hub.Beat{Level: hub.Level{Strength: strength}, For: length})
	}

	return beats
}
