package engines

import (
	"testing"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/engine"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/transcript"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func finishedWith(final string) engine.Event {
	return engine.Event{HookEventName: "Stop", SessionID: "s1", LastAssistantMessage: final}
}

func TestFinished_AnswersStop(t *testing.T) {
	// given
	finished := NewFinished(true, 0.5, time.Second, 0.1, t.TempDir())

	// then
	assert.Equal(t, "Stop", finished.Name())
	assert.True(t, finished.Enabled())
}

func TestFinished_BuzzesOnceAtTheStrength(t *testing.T) {
	// given
	finished := NewFinished(true, 0.5, time.Second, 0.1, t.TempDir())

	// when
	beats := finished.React(finishedWith("All done."))

	// then
	assert.Equal(t, []hub.Beat{{Level: hub.Level{Strength: 0.5}, For: time.Second}}, beats)
}

func TestFinished_ClimbsEachTimeClaudeSaysAbsolutelyRight(t *testing.T) {
	// given
	finished := NewFinished(true, 0.5, time.Second, 0.1, t.TempDir())

	// when
	first := finished.React(finishedWith("You're absolutely right."))
	second := finished.React(finishedWith("You're absolutely right again."))
	plain := finished.React(finishedWith("All done."))

	// then
	require.Len(t, first, 1)
	require.Len(t, second, 1)
	assert.InDelta(t, 0.6, first[0].Level.Strength, 1e-9)
	assert.InDelta(t, 0.7, second[0].Level.Strength, 1e-9)
	assert.Equal(t, 0.5, plain[0].Level.Strength)
}

func TestFinished_KeepsEachSessionsClimbApart(t *testing.T) {
	// given
	finished := NewFinished(true, 0.5, time.Second, 0.1, t.TempDir())
	finished.React(finishedWith("You're absolutely right."))

	// when
	other := finished.React(engine.Event{HookEventName: "Stop", SessionID: "s2", LastAssistantMessage: "You're absolutely right."})

	// then
	assert.InDelta(t, 0.6, other[0].Level.Strength, 1e-9)
}

func TestTally_CountsEachEntryOnce(t *testing.T) {
	// given
	counts := newTally(0.5)
	first := transcript.Said{UUID: "u1", Text: "You're absolutely right."}
	second := transcript.Said{UUID: "u2", Text: "Absolutely right again."}

	// when
	before := counts.add("", []transcript.Said{first})
	after := counts.add("", []transcript.Said{first, second})

	// then
	assert.Equal(t, 1, before)
	assert.Equal(t, 1, after)
}

func TestTally_FinalMessageIsNotCountedTwice(t *testing.T) {
	// given
	counts := newTally(0.5)

	// when
	straightAway := counts.add("you're absolutely right", nil)
	later := counts.add("", []transcript.Said{{UUID: "u3", Text: "you're absolutely right"}})

	// then
	assert.Equal(t, 1, straightAway)
	assert.Equal(t, 0, later)
}

func TestTally_CountsTheSameFinalMessageInEveryTurn(t *testing.T) {
	// given
	counts := newTally(0.5)
	words := "You're absolutely right."

	// when
	first := counts.add(words, nil)
	second := counts.add(words, nil)
	echoed := counts.add("", []transcript.Said{{UUID: "u1", Text: words}, {UUID: "u2", Text: words}})
	third := counts.add("", []transcript.Said{{UUID: "u3", Text: words}})

	// then
	assert.Equal(t, 1, first)
	assert.Equal(t, 1, second)
	assert.Equal(t, 0, echoed)
	assert.Equal(t, 1, third)
}

func TestTally_IgnoresAFinalMessageWithoutThePhrase(t *testing.T) {
	// given
	counts := newTally(0.5)

	// when
	found := counts.add("All done.", nil)

	// then
	assert.Equal(t, 0, found)
}

func TestTally_LevelClimbsAndStopsAtOne(t *testing.T) {
	// given
	counts := newTally(0.5)

	// when
	once := counts.raise(1, 0.3)
	twice := counts.raise(1, 0.3)

	// then
	assert.InDelta(t, 0.8, once, 1e-9)
	assert.Equal(t, 1.0, twice)
}

func TestFinished_SaysWhenSwitchedOff(t *testing.T) {
	// given
	finished := NewFinished(false, 0.5, time.Second, 0.1, t.TempDir())

	// then
	assert.False(t, finished.Enabled())
}
