package hook

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTally_CountsEachEntryOnce(t *testing.T) {
	// given
	counts := newTally(0.5)
	first := Said{UUID: "u1", Text: "You're absolutely right."}
	second := Said{UUID: "u2", Text: "Absolutely right again."}

	// when
	before := counts.add("", []Said{first})
	after := counts.add("", []Said{first, second})

	// then
	assert.Equal(t, 1, before)
	assert.Equal(t, 1, after)
}

func TestTally_FinalMessageIsNotCountedTwice(t *testing.T) {
	// given
	counts := newTally(0.5)

	// when
	straightAway := counts.add("you're absolutely right", nil)
	later := counts.add("", []Said{{UUID: "u3", Text: "you're absolutely right"}})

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
	echoed := counts.add("", []Said{{UUID: "u1", Text: words}, {UUID: "u2", Text: words}})
	third := counts.add("", []Said{{UUID: "u3", Text: words}})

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
