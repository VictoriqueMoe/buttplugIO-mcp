package engines

import (
	"log/slog"
	"sync"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/engine"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/transcript"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
)

type (
	Finished struct {
		enabled  bool
		strength float64
		buzz     time.Duration
		climb    float64
		projects string
		mu       sync.Mutex
		tallies  map[string]*tally
	}

	tally struct {
		level   float64
		counted map[string]bool
		owed    map[string]int
	}
)

func NewFinished(enabled bool, strength float64, buzz time.Duration, climb float64, projects string) *Finished {
	return &Finished{
		enabled:  enabled,
		strength: strength,
		buzz:     buzz,
		climb:    climb,
		projects: projects,
		tallies:  make(map[string]*tally),
	}
}

func (f *Finished) Name() string {
	return "Stop"
}

func (f *Finished) Enabled() bool {
	return f.enabled
}

func (f *Finished) React(event engine.Event) []hub.Beat {
	said, err := transcript.Matches(f.projects, event.TranscriptPath)
	if err != nil {
		slog.Error("count what Claude said", "transcript", event.TranscriptPath, "error", err)
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	counts, ok := f.tallies[event.SessionID]
	if !ok {
		counts = newTally(f.strength)
		f.tallies[event.SessionID] = counts
	}

	strength := f.strength
	if found := counts.add(event.LastAssistantMessage, said); found > 0 {
		strength = counts.raise(found, f.climb)
	}

	return hub.Pulses(1, hub.Level{Strength: strength}, f.buzz)
}

func newTally(start float64) *tally {
	return &tally{level: start, counted: make(map[string]bool), owed: make(map[string]int)}
}

func (t *tally) add(final string, said []transcript.Said) int {
	found := 0

	if transcript.Mentions(final) {
		t.owed[final]++
		found++
	}

	for _, spoken := range said {
		if t.counted[spoken.UUID] {
			continue
		}
		t.counted[spoken.UUID] = true

		if t.owed[spoken.Text] > 0 {
			t.owed[spoken.Text]--
			continue
		}
		found++
	}

	return found
}

func (t *tally) raise(found int, climb float64) float64 {
	t.level = min(1, t.level+float64(found)*climb)

	return t.level
}
