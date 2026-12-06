package hook

import (
	"testing"

	"github.com/VictoriqueMoe/buttplug-go/toy"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"

	"github.com/stretchr/testify/assert"
)

func TestMovers_PicksMotorsThatMove(t *testing.T) {
	// given
	var motors []*toy.Motor
	for _, motion := range []toy.Motion{toy.Vibration, toy.Rotation, toy.Thrusting, toy.Squeezing, toy.Spraying, toy.Warming, toy.Lighting, toy.Position} {
		motors = append(motors, &toy.Motor{Motion: motion})
	}
	everything := &toy.Toy{Model: "Everything", Motors: motors, Axes: []*toy.Axis{{Label: "Stroke"}}}

	// when
	parts := movers([]*toy.Toy{everything})

	// then
	assert.Equal(t, []hub.Parts{{Toy: everything, Motors: motors[:4], Axes: everything.Axes}}, parts)
}

func TestMovers_SkipsToysWithNothingToMove(t *testing.T) {
	// given
	lamp := &toy.Toy{Model: "Lamp", Motors: []*toy.Motor{{Motion: toy.Lighting}}}

	// when
	parts := movers([]*toy.Toy{lamp})

	// then
	assert.Empty(t, parts)
}
