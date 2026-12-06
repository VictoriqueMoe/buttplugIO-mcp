package hub

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var (
	start = time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	full  = Beat{Level: Level{Strength: 1}, For: 100 * time.Millisecond}
	half  = Beat{Level: Level{Strength: 0.5}, For: 200 * time.Millisecond}
)

func TestProgram_At_HoldsWithNoBeats(t *testing.T) {
	// given
	program := Program{Start: start, After: Level{Strength: 0.3}}

	// when
	level, next := program.At(start.Add(time.Hour))

	// then
	assert.Equal(t, Level{Strength: 0.3}, level)
	assert.True(t, next.IsZero())
}

func TestProgram_At_WalksTheBeats(t *testing.T) {
	tests := []struct {
		name  string
		after time.Duration
		level Level
		next  time.Time
	}{
		{name: "the first beat", after: 0, level: full.Level, next: start.Add(100 * time.Millisecond)},
		{name: "the second beat", after: 150 * time.Millisecond, level: half.Level, next: start.Add(300 * time.Millisecond)},
		{name: "after the beats", after: 300 * time.Millisecond, level: Off, next: time.Time{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			program := Program{Start: start, Beats: []Beat{full, half}, After: Off}

			// when
			level, next := program.At(start.Add(tc.after))

			// then
			assert.Equal(t, tc.level, level)
			assert.Equal(t, tc.next, next)
		})
	}
}

func TestProgram_At_SkipsBeatsAlreadyPassed(t *testing.T) {
	// given
	program := Program{Start: start, Beats: []Beat{full, half}, After: Off}

	// when
	level, _ := program.At(start.Add(250 * time.Millisecond))

	// then
	assert.Equal(t, half.Level, level)
}

func TestProgram_At_RepeatsTheBeats(t *testing.T) {
	tests := []struct {
		name  string
		after time.Duration
		level Level
		next  time.Time
	}{
		{name: "the second round's first beat", after: 300 * time.Millisecond, level: full.Level, next: start.Add(400 * time.Millisecond)},
		{name: "the last round's second beat", after: 850 * time.Millisecond, level: half.Level, next: start.Add(900 * time.Millisecond)},
		{name: "after every round", after: 900 * time.Millisecond, level: Off, next: time.Time{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			program := Program{Start: start, Beats: []Beat{full, half}, Repeat: 3, After: Off}

			// when
			level, next := program.At(start.Add(tc.after))

			// then
			assert.Equal(t, tc.level, level)
			assert.Equal(t, tc.next, next)
		})
	}
}

func TestProgram_Done_CountsEveryRound(t *testing.T) {
	// given
	program := Program{Start: start, Beats: []Beat{full, half}, Repeat: 3, After: Off}

	// then
	assert.False(t, program.Done(start.Add(899*time.Millisecond)))
	assert.True(t, program.Done(start.Add(900*time.Millisecond)))
}

func TestPulses_RestBetweenEachPulse(t *testing.T) {
	// when
	beats := Pulses(2, Level{Strength: 0.5}, time.Second)

	// then
	assert.Equal(t, []Beat{
		{Level: Level{Strength: 0.5}, For: time.Second},
		{Level: Off, For: time.Second},
		{Level: Level{Strength: 0.5}, For: time.Second},
	}, beats)
}

func TestProgram_Done(t *testing.T) {
	// given
	program := Program{Start: start, Beats: []Beat{full, half}, After: Off}

	// then
	assert.False(t, program.Done(start.Add(299*time.Millisecond)))
	assert.True(t, program.Done(start.Add(300*time.Millisecond)))
}
