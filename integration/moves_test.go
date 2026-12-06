package integration

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/VictoriqueMoe/buttplug-go/intiface"
	"github.com/VictoriqueMoe/buttplug-go/toy"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/mock"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sent(t *testing.T, server *mock.Server, device, feature float64, count int) []float64 {
	t.Helper()

	var values []float64
	for len(values) < count {
		got := server.Wants(t, "OutputCmd")
		if got.Fields["DeviceIndex"] != device || got.Fields["FeatureIndex"] != feature {
			continue
		}

		for _, power := range got.Fields["Command"].(map[string]any) {
			values = append(values, power.(map[string]any)["Value"].(float64))
		}
	}

	return values
}

func quiet(t *testing.T, server *mock.Server, name string) {
	t.Helper()

	before := server.Count(name)
	time.Sleep(300 * time.Millisecond)
	assert.Equal(t, before, server.Count(name), "%s kept arriving", name)
}

func pulsing(rounds int) hub.Program {
	return hub.Program{
		Beats: []hub.Beat{
			{Level: hub.Level{Strength: 0.5}, For: 50 * time.Millisecond},
			{Level: hub.Level{Strength: 1}, For: 50 * time.Millisecond},
		},
		Repeat: rounds,
		After:  hub.Off,
	}
}

func dolce(t *testing.T, h *hub.Hub) *toy.Toy {
	t.Helper()

	found, err := h.Toy(t.Context(), "lovense dolce")
	require.NoError(t, err)

	return found
}

func TestHub_Set_HoldsALevel(t *testing.T) {
	// given
	h, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	err := h.Set(t.Context(), dolce(t, h), dolce(t, h).Motors, hub.Program{After: hub.Level{Strength: 0.5}})

	// then
	require.NoError(t, err)
	bodies := []string{server.Wants(t, "OutputCmd").Body, server.Wants(t, "OutputCmd").Body}
	assert.ElementsMatch(t, []string{
		`{"Command":{"Vibrate":{"Value":10}},"DeviceIndex":0,"FeatureIndex":0}`,
		`{"Command":{"Vibrate":{"Value":10}},"DeviceIndex":0,"FeatureIndex":1}`,
	}, bodies)
}

func TestHub_Set_StopsWhenTheBeatsEnd(t *testing.T) {
	// given
	h, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	err := h.Set(t.Context(), dolce(t, h), dolce(t, h).Motors[:1], hub.Program{Beats: []hub.Beat{{Level: hub.Level{Strength: 0.5}, For: 100 * time.Millisecond}}, After: hub.Off})

	// then
	require.NoError(t, err)
	assert.Equal(t, []float64{10, 0}, sent(t, server, 0, 0, 2))
}

func TestHub_Set_ANewerProgramCancelsThePendingStop(t *testing.T) {
	// given
	h, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})
	d := dolce(t, h)
	motors := d.Motors[:1]
	require.NoError(t, h.Set(t.Context(), d, motors, hub.Program{Beats: []hub.Beat{{Level: hub.Level{Strength: 0.5}, For: 100 * time.Millisecond}}, After: hub.Off}))

	// when
	err := h.Set(t.Context(), d, motors, hub.Program{After: hub.Level{Strength: 0.25}})

	// then
	require.NoError(t, err)
	assert.Equal(t, []float64{10, 5}, sent(t, server, 0, 0, 2))
	quiet(t, server, "OutputCmd")
}

func TestHub_Set_ReturnsTheFirstSendsError(t *testing.T) {
	// given
	h, _ := connect(t, mock.Refusing{Message: "OutputCmd", Toys: []string{mock.Dolce}})

	// when
	err := h.Set(t.Context(), dolce(t, h), dolce(t, h).Motors, hub.Program{After: hub.Level{Strength: 0.5}})

	// then
	_, refused := errors.AsType[intiface.Refusal](err)
	assert.True(t, refused, "got %v", err)
}

func TestHub_Set_EndsQuietlyWhenTheToyLeaves(t *testing.T) {
	// given
	h, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})
	require.NoError(t, h.Set(t.Context(), dolce(t, h), dolce(t, h).Motors[:1], pulsing(5)))
	sent(t, server, 0, 0, 1)

	// when
	server.Push(mock.Devices())

	// then
	time.Sleep(50 * time.Millisecond)
	quiet(t, server, "OutputCmd")
	_, err := h.Toy(t.Context(), "lovense dolce")
	assert.ErrorIs(t, err, hub.ErrNoToy)
}

func TestHub_Set_RefusesBadBeatsUpFront(t *testing.T) {
	tests := []struct {
		name string
		plan hub.Program
	}{
		{name: "too strong", plan: hub.Program{Beats: []hub.Beat{{Level: hub.Level{Strength: 2}, For: time.Second}}, After: hub.Off}},
		{name: "backwards on a motor that can't", plan: hub.Program{After: hub.Level{Strength: -0.5}}},
		{name: "a step past the highest", plan: hub.Program{After: hub.Level{Step: 21, Exact: true}}},
		{name: "no length", plan: hub.Program{Beats: []hub.Beat{{Level: hub.Level{Strength: 0.5}}}, After: hub.Off}},
		{name: "too long to time", plan: hub.Program{Beats: []hub.Beat{{Level: hub.Level{Strength: 0.5}, For: time.Hour}}, Repeat: math.MaxInt, After: hub.Off}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})

			// when
			err := h.Set(t.Context(), dolce(t, h), dolce(t, h).Motors, tc.plan)

			// then
			assert.Error(t, err)
			assert.Zero(t, server.Count("OutputCmd"))
		})
	}
}

func TestHub_Move_GlidesAnAxis(t *testing.T) {
	// given
	h, server := connect(t, mock.Standard{Toys: []string{mock.Stroker}})
	stroker, err := h.Toy(t.Context(), "test stroker")
	require.NoError(t, err)

	// when
	err = h.Move(t.Context(), stroker, stroker.Axes[0], hub.Goal{Position: 0.8}, 500*time.Millisecond)

	// then
	require.NoError(t, err)
	assert.Equal(t, `{"Command":{"HwPositionWithDuration":{"Duration":500,"Value":80}},"DeviceIndex":1,"FeatureIndex":0}`, server.Wants(t, "OutputCmd").Body)
}

func TestHub_Halt_ScopesTheStop(t *testing.T) {
	tests := []struct {
		name  string
		scope func(stroker *toy.Toy) hub.Scope
		want  string
	}{
		{
			name: "every toy",
			scope: func(*toy.Toy) hub.Scope {
				return hub.Scope{}
			},
			want: `{"Inputs":true,"Outputs":true}`,
		},
		{
			name: "one toy",
			scope: func(stroker *toy.Toy) hub.Scope {
				return hub.Scope{Toy: stroker}
			},
			want: `{"DeviceIndex":1,"Inputs":true,"Outputs":true}`,
		},
		{
			name: "one feature",
			scope: func(stroker *toy.Toy) hub.Scope {
				return hub.Scope{Toy: stroker, Feature: new(uint32(1))}
			},
			want: `{"DeviceIndex":1,"FeatureIndex":1,"Inputs":true,"Outputs":true}`,
		},
		{
			name: "only movement on one toy",
			scope: func(stroker *toy.Toy) hub.Scope {
				return hub.Scope{Toy: stroker, Kinds: []toy.Kind{toy.Movement}}
			},
			want: `{"DeviceIndex":1,"Inputs":false,"Outputs":true}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			h, server := connect(t, mock.Standard{Toys: []string{mock.Stroker}})
			stroker, err := h.Toy(t.Context(), "test stroker")
			require.NoError(t, err)

			// when
			err = h.Halt(t.Context(), tc.scope(stroker))

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, server.Wants(t, "StopCmd").Body)
		})
	}
}

func TestHub_Halt_EndsAPattern(t *testing.T) {
	// given
	h, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})
	require.NoError(t, h.Set(t.Context(), dolce(t, h), dolce(t, h).Motors[:1], pulsing(10)))

	// when
	err := h.Halt(t.Context(), hub.Scope{})

	// then
	require.NoError(t, err)
	server.Wants(t, "StopCmd")
	quiet(t, server, "OutputCmd")
}
