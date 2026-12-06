package hub

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/VictoriqueMoe/buttplug-go/toy"
)

type (
	lane struct {
		toy    *toy.Toy
		motor  *toy.Motor
		orders chan order
		over   chan struct{}
	}

	order struct {
		plan    *Program
		overlay *Program
		calm    bool
		quiet   bool
		done    chan error
	}
)

func (h *Hub) lane(t *toy.Toy, motor *toy.Motor) *lane {
	h.mu.Lock()
	defer h.mu.Unlock()

	if existing, ok := h.lanes[motor]; ok {
		return existing
	}

	created := &lane{toy: t, motor: motor, orders: make(chan order, 1), over: make(chan struct{})}
	h.lanes[motor] = created
	go created.run(h.life, func() {
		h.mu.Lock()
		defer h.mu.Unlock()

		if h.lanes[motor] == created {
			delete(h.lanes, motor)
		}
	})

	return created
}

func (l *lane) give(ctx context.Context, o order) error {
	select {
	case l.orders <- o:
		return nil
	case <-l.over:
		return fmt.Errorf("%s: %w", l.toy.Model, toy.ErrGone)
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

func (l *lane) await(ctx context.Context, reply <-chan error) error {
	select {
	case err := <-reply:
		return err
	case <-l.over:
		return fmt.Errorf("%s: %w", l.toy.Model, toy.ErrGone)
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

func (l *lane) run(life context.Context, leave func()) {
	defer close(l.over)
	defer leave()

	plan := Program{After: Off}
	var (
		overlay *Program
		sent    *Level
		wake    <-chan time.Time
	)

	for {
		var reply chan error

		select {
		case <-life.Done():
			return
		case <-l.toy.Gone:
			return
		case <-wake:
		case o := <-l.orders:
			reply = o.done
			if o.plan != nil {
				plan = *o.plan
			}
			if o.overlay != nil {
				overlay = o.overlay
			}
			if o.calm {
				overlay = nil
			}
			if o.quiet {
				sent = new(Off)
			}
		}

		now := time.Now()
		if overlay != nil && overlay.Done(now) {
			overlay = nil
		}

		level, next := plan.At(now)
		if overlay != nil {
			level, next = overlay.At(now)
		}

		wake = nil
		if !next.IsZero() {
			wake = time.After(next.Sub(now))
		}

		var err error
		if sent == nil || *sent != level {
			err = l.send(life, level)
			sent = new(level)
			if err != nil {
				sent = nil
			}
		}

		if reply != nil {
			reply <- err
		}

		if life.Err() != nil {
			return
		}

		if reply == nil && err != nil {
			slog.Error("move a motor", "toy", l.toy.Model, "feature", l.motor.Feature, "error", err)
		}
	}
}

func (l *lane) send(ctx context.Context, level Level) error {
	select {
	case <-l.toy.Gone:
		return fmt.Errorf("%s: %w", l.toy.Model, toy.ErrGone)
	default:
	}

	if level.Exact {
		return l.motor.Step(ctx, level.Step)
	}

	return l.motor.Drive(ctx, level.Strength)
}
