package hook

import (
	"slices"

	"github.com/VictoriqueMoe/buttplug-go/toy"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
)

var moving = []toy.Motion{toy.Vibration, toy.Rotation, toy.Thrusting, toy.Squeezing}

func movers(toys []*toy.Toy) []hub.Parts {
	var parts []hub.Parts
	for _, found := range toys {
		var motors []*toy.Motor
		for _, motor := range found.Motors {
			if slices.Contains(moving, motor.Motion) {
				motors = append(motors, motor)
			}
		}

		if len(motors) > 0 || len(found.Axes) > 0 {
			parts = append(parts, hub.Parts{Toy: found, Motors: motors, Axes: found.Axes})
		}
	}

	return parts
}
