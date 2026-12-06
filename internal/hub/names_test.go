package hub

import (
	"testing"

	"github.com/VictoriqueMoe/buttplug-go/toy"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lineUp() []*toy.Toy {
	return []*toy.Toy{
		{Slot: 0, Model: "Lovense Lush"},
		{Slot: 1, Model: "Lovense Lush"},
		{Slot: 2, Model: "Test Stroker"},
	}
}

func TestPick_BySlot(t *testing.T) {
	// given
	toys := lineUp()

	// when
	got, err := Pick(toys, "2")

	// then
	require.NoError(t, err)
	assert.Same(t, toys[2], got)
}

func TestPick_ByModelIgnoringCase(t *testing.T) {
	// given
	toys := lineUp()

	// when
	got, err := Pick(toys, "test STROKER")

	// then
	require.NoError(t, err)
	assert.Same(t, toys[2], got)
}

func TestPick_RefusesANameMatchingSeveral(t *testing.T) {
	// when
	_, err := Pick(lineUp(), "lovense lush")

	// then
	require.ErrorIs(t, err, ErrSeveralToys)
	assert.Contains(t, err.Error(), "slot 0")
	assert.Contains(t, err.Error(), "slot 1")
}

func TestPick_RefusesAnUnknownName(t *testing.T) {
	// when
	_, err := Pick(lineUp(), "nope")

	// then
	assert.ErrorIs(t, err, ErrNoToy)
}

func TestPickMotor_NeedsTheMotionWhenAFeatureHasSeveral(t *testing.T) {
	// given
	spinner := &toy.Toy{Model: "Spinner", Motors: []*toy.Motor{{Motion: toy.Vibration}, {Motion: toy.Rotation}}}

	// when
	_, unclear := PickMotor(spinner, 0, "")
	motor, err := PickMotor(spinner, 0, "Rotate")

	// then
	assert.ErrorIs(t, unclear, ErrSeveralParts)
	require.NoError(t, err)
	assert.Same(t, spinner.Motors[1], motor)
}
