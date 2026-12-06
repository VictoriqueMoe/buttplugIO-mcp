package tools

import (
	"context"
	"fmt"
	"time"

	"github.com/VictoriqueMoe/buttplug-go/toy"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	driveInput struct {
		Toy      string  `json:"toy" jsonschema:"the toy's slot number, model or nickname, as list_toys gives them"`
		Motion   string  `json:"motion" jsonschema:"Vibrate, Rotate, Oscillate, Constrict, Spray, Temperature, Led or Position"`
		Strength float64 `json:"strength" jsonschema:"from 0 to 1; below 0 runs backwards or cools, only on motors whose lowest step is below 0"`
		Feature  *uint32 `json:"feature,omitzero" jsonschema:"one motor's feature number; leave out to drive every motor with this motion"`
		Seconds  float64 `json:"seconds,omitzero" jsonschema:"stop after this many seconds; leave out to keep going until told otherwise"`
	}

	stepInput struct {
		Toy     string  `json:"toy" jsonschema:"the toy's slot number, model or nickname, as list_toys gives them"`
		Feature uint32  `json:"feature" jsonschema:"the motor's feature number"`
		Motion  string  `json:"motion,omitzero" jsonschema:"the motor's motion, needed only when the feature has more than one motor"`
		Step    int32   `json:"step" jsonschema:"one of the motor's own steps, from its lowest to its highest; 0 turns it off"`
		Seconds float64 `json:"seconds,omitzero" jsonschema:"stop after this many seconds; leave out to keep going until told otherwise"`
	}

	glideInput struct {
		Toy          string  `json:"toy" jsonschema:"the toy's slot number, model or nickname, as list_toys gives them"`
		Feature      uint32  `json:"feature" jsonschema:"the axis's feature number"`
		Position     float64 `json:"position,omitzero" jsonschema:"where to go, from 0 to 1"`
		Step         *int32  `json:"step,omitzero" jsonschema:"one of the axis's own steps, used instead of position"`
		Milliseconds int64   `json:"milliseconds" jsonschema:"how long the move takes"`
	}

	patternInput struct {
		Toy     string      `json:"toy" jsonschema:"the toy's slot number, model or nickname, as list_toys gives them"`
		Motion  string      `json:"motion" jsonschema:"Vibrate, Rotate, Oscillate, Constrict, Spray, Temperature, Led or Position"`
		Feature *uint32     `json:"feature,omitzero" jsonschema:"one motor's feature number; leave out to play on every motor with this motion"`
		Beats   []beatInput `json:"beats" jsonschema:"the beats, played in order"`
		Repeat  int         `json:"repeat" jsonschema:"how many times to play the beats, at least 1"`
	}

	beatInput struct {
		Strength     float64 `json:"strength" jsonschema:"from 0 to 1, as in drive"`
		Milliseconds int64   `json:"milliseconds" jsonschema:"how long the beat lasts"`
	}
)

func (k toolkit) drive(ctx context.Context, _ *mcp.CallToolRequest, in driveInput) (*mcp.CallToolResult, any, error) {
	if in.Seconds < 0 {
		return nil, nil, fmt.Errorf("%v: %w", in.Seconds, ErrSeconds)
	}

	t, err := k.hub.Toy(ctx, in.Toy)
	if err != nil {
		return nil, nil, err
	}

	motors, err := motorsFor(t, in.Motion, in.Feature)
	if err != nil {
		return nil, nil, err
	}

	if err := k.hub.Set(ctx, t, motors, hold(hub.Level{Strength: in.Strength}, in.Seconds)); err != nil {
		return nil, nil, err
	}

	return said("%s: %s at %v", t.Model, in.Motion, in.Strength), nil, nil
}

func (k toolkit) step(ctx context.Context, _ *mcp.CallToolRequest, in stepInput) (*mcp.CallToolResult, any, error) {
	if in.Seconds < 0 {
		return nil, nil, fmt.Errorf("%v: %w", in.Seconds, ErrSeconds)
	}

	t, err := k.hub.Toy(ctx, in.Toy)
	if err != nil {
		return nil, nil, err
	}

	motor, err := hub.PickMotor(t, in.Feature, in.Motion)
	if err != nil {
		return nil, nil, err
	}

	if err := k.hub.Set(ctx, t, []*toy.Motor{motor}, hold(hub.Level{Step: in.Step, Exact: true}, in.Seconds)); err != nil {
		return nil, nil, err
	}

	return said("%s, feature %d: step %d", t.Model, in.Feature, in.Step), nil, nil
}

func (k toolkit) glide(ctx context.Context, _ *mcp.CallToolRequest, in glideInput) (*mcp.CallToolResult, any, error) {
	t, err := k.hub.Toy(ctx, in.Toy)
	if err != nil {
		return nil, nil, err
	}

	axis, err := hub.PickAxis(t, in.Feature)
	if err != nil {
		return nil, nil, err
	}

	goal := hub.Goal{Position: in.Position}
	if in.Step != nil {
		goal = hub.Goal{Step: *in.Step, Exact: true}
	}

	if err := k.hub.Move(ctx, t, axis, goal, time.Duration(in.Milliseconds)*time.Millisecond); err != nil {
		return nil, nil, err
	}

	return said("%s, feature %d: moving over %dms", t.Model, in.Feature, in.Milliseconds), nil, nil
}

func (k toolkit) pattern(ctx context.Context, _ *mcp.CallToolRequest, in patternInput) (*mcp.CallToolResult, any, error) {
	if len(in.Beats) == 0 {
		return nil, nil, ErrNoBeats
	}
	if in.Repeat < 1 {
		return nil, nil, fmt.Errorf("%d: %w", in.Repeat, ErrRounds)
	}

	t, err := k.hub.Toy(ctx, in.Toy)
	if err != nil {
		return nil, nil, err
	}

	motors, err := motorsFor(t, in.Motion, in.Feature)
	if err != nil {
		return nil, nil, err
	}

	beats := make([]hub.Beat, len(in.Beats))
	for i, beat := range in.Beats {
		beats[i] = hub.Beat{Level: hub.Level{Strength: beat.Strength}, For: time.Duration(beat.Milliseconds) * time.Millisecond}
	}

	if err := k.hub.Set(ctx, t, motors, hub.Program{Beats: beats, Repeat: in.Repeat, After: hub.Off}); err != nil {
		return nil, nil, err
	}

	return said("%s: playing %d beats %d times", t.Model, len(beats), in.Repeat), nil, nil
}

func motorsFor(t *toy.Toy, motion string, feature *uint32) ([]*toy.Motor, error) {
	if feature != nil {
		motor, err := hub.PickMotor(t, *feature, motion)
		if err != nil {
			return nil, err
		}

		return []*toy.Motor{motor}, nil
	}

	var motors []*toy.Motor
	for _, motor := range t.Motors {
		if string(motor.Motion) == motion {
			motors = append(motors, motor)
		}
	}

	if len(motors) == 0 {
		return nil, fmt.Errorf("%s, %s: %w", t.Model, motion, toy.ErrNoMotor)
	}

	return motors, nil
}

func hold(level hub.Level, seconds float64) hub.Program {
	if seconds > 0 {
		return hub.Program{Beats: []hub.Beat{{Level: level, For: duration(seconds)}}, After: hub.Off}
	}

	return hub.Program{After: level}
}
