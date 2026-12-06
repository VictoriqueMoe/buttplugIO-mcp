package hub

import (
	"context"
	"log/slog"
	"time"

	"github.com/VictoriqueMoe/buttplug-go/toy"
)

type (
	Parts struct {
		Toy    *toy.Toy
		Motors []*toy.Motor
		Axes   []*toy.Axis
	}
)

func (h *Hub) React(parts []Parts, beats []Beat) {
	h.mu.Lock()
	if h.stop != nil {
		h.stop()
	}
	ctx, stop := context.WithCancel(h.life)
	h.stop = stop
	h.mu.Unlock()

	overlay := Program{Start: time.Now(), Beats: beats}
	for _, part := range parts {
		for _, motor := range part.Motors {
			target := h.lane(part.Toy, motor)
			select {
			case target.orders <- order{overlay: &overlay}:
			case <-target.over:
			case <-ctx.Done():
				return
			}
		}

		for _, axis := range part.Axes {
			go h.stroke(ctx, part.Toy, axis, beats)
		}
	}
}

func (h *Hub) stroke(ctx context.Context, t *toy.Toy, axis *toy.Axis, beats []Beat) {
	each := axis.Fastest
	for _, beat := range beats {
		if beat.Level == Off {
			if !pause(ctx, beat.For) {
				return
			}
			continue
		}

		each = min(max(beat.For/2, axis.Fastest), axis.Slowest)
		for _, step := range []int32{axis.Highest, axis.Lowest} {
			if err := axis.Step(ctx, step, each); err != nil {
				if ctx.Err() == nil {
					slog.Error("stroke an axis", "toy", t.Model, "feature", axis.Feature, "error", err)
				}
				return
			}

			if !pause(ctx, each) {
				return
			}
		}
	}

	h.mu.Lock()
	kept, ok := h.axes[axis]
	h.mu.Unlock()
	if !ok {
		return
	}

	var err error
	if kept.goal.Exact {
		err = axis.Step(ctx, kept.goal.Step, each)
	} else {
		err = axis.Glide(ctx, kept.goal.Position, each)
	}
	if err != nil && ctx.Err() == nil {
		slog.Error("put an axis back", "toy", t.Model, "feature", axis.Feature, "error", err)
	}
}

func pause(ctx context.Context, length time.Duration) bool {
	select {
	case <-time.After(length):
		return true
	case <-ctx.Done():
		return false
	}
}
