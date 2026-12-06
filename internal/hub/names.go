package hub

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/VictoriqueMoe/buttplug-go/toy"
)

func Pick(toys []*toy.Toy, name string) (*toy.Toy, error) {
	var matches []*toy.Toy
	for _, candidate := range toys {
		if strconv.FormatUint(uint64(candidate.Slot), 10) == name || strings.EqualFold(candidate.Model, name) || strings.EqualFold(candidate.Nickname(), name) {
			matches = append(matches, candidate)
		}
	}

	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("%q: %w", name, ErrNoToy)
	case 1:
		return matches[0], nil
	}

	slots := make([]string, len(matches))
	for i, match := range matches {
		slots[i] = fmt.Sprintf("slot %d", match.Slot)
	}

	return nil, fmt.Errorf("%q matches %s: %w", name, strings.Join(slots, ", "), ErrSeveralToys)
}

func PickMotor(t *toy.Toy, feature uint32, motion string) (*toy.Motor, error) {
	var matches []*toy.Motor
	for _, motor := range t.Motors {
		if motor.Feature == feature && (motion == "" || string(motor.Motion) == motion) {
			matches = append(matches, motor)
		}
	}

	return only(t, feature, matches)
}

func PickAxis(t *toy.Toy, feature uint32) (*toy.Axis, error) {
	var matches []*toy.Axis
	for _, axis := range t.Axes {
		if axis.Feature == feature {
			matches = append(matches, axis)
		}
	}

	return only(t, feature, matches)
}

func PickSensor(t *toy.Toy, feature uint32, sense string) (*toy.Sensor, error) {
	var matches []*toy.Sensor
	for _, sensor := range t.Sensors {
		if sensor.Feature == feature && (sense == "" || string(sensor.Sense) == sense) {
			matches = append(matches, sensor)
		}
	}

	return only(t, feature, matches)
}

func only[T any](t *toy.Toy, feature uint32, matches []T) (T, error) {
	var none T

	switch len(matches) {
	case 0:
		return none, fmt.Errorf("%s, feature %d: %w", t.Model, feature, ErrNoPart)
	case 1:
		return matches[0], nil
	}

	return none, fmt.Errorf("%s, feature %d: %w", t.Model, feature, ErrSeveralParts)
}
