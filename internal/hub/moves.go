package hub

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/VictoriqueMoe/buttplug-go/intiface"
	"github.com/VictoriqueMoe/buttplug-go/toy"
)

type (
	Goal struct {
		Position float64
		Step     int32
		Exact    bool
	}

	Scope struct {
		Toy     *toy.Toy
		Feature *uint32
		Kinds   []toy.Kind
	}

	held struct {
		toy  *toy.Toy
		goal Goal
	}
)

func (h *Hub) Set(ctx context.Context, t *toy.Toy, motors []*toy.Motor, plan Program) error {
	for _, motor := range motors {
		for _, beat := range plan.Beats {
			if beat.For <= 0 {
				return fmt.Errorf("%s, %v: %w", t.Model, beat.For, ErrBeat)
			}
			if err := check(motor, beat.Level); err != nil {
				return fmt.Errorf("%s: %w", t.Model, err)
			}
		}

		if err := check(motor, plan.After); err != nil {
			return fmt.Errorf("%s: %w", t.Model, err)
		}
	}

	if round := plan.round(); round > 0 && int64(plan.rounds()) > math.MaxInt64/int64(round) {
		return fmt.Errorf("%s, %d rounds of %v: %w", t.Model, plan.rounds(), round, ErrTooLong)
	}

	plan.Start = time.Now()

	return h.command(ctx, t, motors, order{plan: &plan})
}

func (h *Hub) Move(ctx context.Context, t *toy.Toy, axis *toy.Axis, goal Goal, over time.Duration) error {
	var err error
	if goal.Exact {
		err = axis.Step(ctx, goal.Step, over)
	} else {
		err = axis.Glide(ctx, goal.Position, over)
	}
	if err != nil {
		return err
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for kept, entry := range h.axes {
		if closed(entry.toy.Gone) {
			delete(h.axes, kept)
		}
	}
	h.axes[axis] = held{toy: t, goal: goal}

	return nil
}

func (h *Hub) Halt(ctx context.Context, scope Scope) error {
	session, err := h.Session(ctx)
	if err != nil {
		return err
	}

	var calmed error
	if len(scope.Kinds) == 0 || slices.Contains(scope.Kinds, toy.Movement) {
		calmed = h.calm(ctx, scope)
	}

	return errors.Join(halt(ctx, session, scope), calmed)
}

func halt(ctx context.Context, session *intiface.Session, scope Scope) error {
	switch {
	case scope.Toy == nil:
		return session.Halt(ctx, scope.Kinds...)
	case scope.Feature == nil:
		return scope.Toy.Halt(ctx, scope.Kinds...)
	}

	kinds := scope.Kinds
	if len(kinds) == 0 {
		kinds = []toy.Kind{toy.Movement, toy.Sensing}
	}

	feature := *scope.Feature
	for _, motor := range scope.Toy.Motors {
		if motor.Feature == feature {
			return motor.Halt(ctx, kinds...)
		}
	}
	for _, axis := range scope.Toy.Axes {
		if axis.Feature == feature {
			return axis.Halt(ctx, kinds...)
		}
	}
	for _, sensor := range scope.Toy.Sensors {
		if sensor.Feature == feature {
			return sensor.Halt(ctx, kinds...)
		}
	}

	return fmt.Errorf("%s, feature %d: %w", scope.Toy.Model, feature, ErrNoPart)
}

func (h *Hub) calm(ctx context.Context, scope Scope) error {
	inside := func(t *toy.Toy, feature uint32) bool {
		return (scope.Toy == nil || scope.Toy == t) && (scope.Feature == nil || *scope.Feature == feature)
	}

	h.mu.Lock()
	if h.stop != nil {
		h.stop()
		h.stop = nil
	}

	var lanes []*lane
	for _, current := range h.lanes {
		if inside(current.toy, current.motor.Feature) {
			lanes = append(lanes, current)
		}
	}
	for axis, entry := range h.axes {
		if inside(entry.toy, axis.Feature) {
			delete(h.axes, axis)
		}
	}
	h.mu.Unlock()

	var kept []error
	for _, err := range h.deliver(ctx, lanes, order{plan: &Program{After: Off}, calm: true, quiet: true}) {
		if err != nil && !errors.Is(err, toy.ErrGone) {
			kept = append(kept, err)
		}
	}

	return errors.Join(kept...)
}

func (h *Hub) command(ctx context.Context, t *toy.Toy, motors []*toy.Motor, o order) error {
	lanes := make([]*lane, len(motors))
	for i, motor := range motors {
		lanes[i] = h.lane(t, motor)
	}

	return errors.Join(h.deliver(ctx, lanes, o)...)
}

func (h *Hub) deliver(ctx context.Context, lanes []*lane, o order) []error {
	errs := make([]error, len(lanes))
	replies := make([]chan error, len(lanes))
	for i, target := range lanes {
		replies[i] = make(chan error, 1)
		given := o
		given.done = replies[i]
		errs[i] = target.give(ctx, given)
	}

	for i, target := range lanes {
		if errs[i] == nil {
			errs[i] = target.await(ctx, replies[i])
		}
	}

	return errs
}

func check(motor *toy.Motor, level Level) error {
	if level.Exact {
		if level.Step != 0 && (level.Step < motor.Lowest || level.Step > motor.Highest) {
			return fmt.Errorf("step %d: %w", level.Step, toy.ErrStrength)
		}

		return nil
	}

	if math.IsNaN(level.Strength) || math.Abs(level.Strength) > 1 || level.Strength < 0 && motor.Lowest >= 0 {
		return fmt.Errorf("%v: %w", level.Strength, toy.ErrStrength)
	}

	return nil
}

func closed(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}
