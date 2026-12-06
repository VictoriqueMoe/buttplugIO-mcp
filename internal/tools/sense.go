package tools

import (
	"context"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	readInput struct {
		Toy     string `json:"toy" jsonschema:"the toy's slot number, model or nickname, as list_toys gives them"`
		Feature uint32 `json:"feature" jsonschema:"the sensor's feature number"`
		Sense   string `json:"sense,omitzero" jsonschema:"Battery, Rssi, Pressure or Button, needed only when the feature has more than one sensor"`
	}

	batteryInput struct {
		Toy string `json:"toy" jsonschema:"the toy's slot number, model or nickname, as list_toys gives them"`
	}

	watchInput struct {
		Toy     string  `json:"toy" jsonschema:"the toy's slot number, model or nickname, as list_toys gives them"`
		Feature uint32  `json:"feature" jsonschema:"the sensor's feature number"`
		Sense   string  `json:"sense,omitzero" jsonschema:"Battery, Rssi, Pressure or Button, needed only when the feature has more than one sensor"`
		Seconds float64 `json:"seconds" jsonschema:"how many seconds to collect readings for"`
	}

	Reading struct {
		Value int64 `json:"value"`
	}

	Charge struct {
		Percent int64 `json:"percent"`
	}

	Watched struct {
		Readings []Timed `json:"readings"`
	}

	Timed struct {
		Ms    int64 `json:"ms"`
		Value int64 `json:"value"`
	}
)

func (k toolkit) read(ctx context.Context, _ *mcp.CallToolRequest, in readInput) (*mcp.CallToolResult, Reading, error) {
	t, err := k.hub.Toy(ctx, in.Toy)
	if err != nil {
		return nil, Reading{}, err
	}

	sensor, err := hub.PickSensor(t, in.Feature, in.Sense)
	if err != nil {
		return nil, Reading{}, err
	}

	value, err := sensor.Read(ctx)
	if err != nil {
		return nil, Reading{}, err
	}

	return nil, Reading{Value: value}, nil
}

func (k toolkit) battery(ctx context.Context, _ *mcp.CallToolRequest, in batteryInput) (*mcp.CallToolResult, Charge, error) {
	t, err := k.hub.Toy(ctx, in.Toy)
	if err != nil {
		return nil, Charge{}, err
	}

	percent, err := t.Charge(ctx)
	if err != nil {
		return nil, Charge{}, err
	}

	return nil, Charge{Percent: percent}, nil
}

func (k toolkit) watch(ctx context.Context, _ *mcp.CallToolRequest, in watchInput) (*mcp.CallToolResult, Watched, error) {
	t, err := k.hub.Toy(ctx, in.Toy)
	if err != nil {
		return nil, Watched{}, err
	}

	sensor, err := hub.PickSensor(t, in.Feature, in.Sense)
	if err != nil {
		return nil, Watched{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, duration(in.Seconds))
	defer cancel()

	start := time.Now()
	watched := Watched{Readings: []Timed{}}
	for value, err := range sensor.Watch(ctx) {
		if err != nil {
			return nil, Watched{}, err
		}

		watched.Readings = append(watched.Readings, Timed{Ms: time.Since(start).Milliseconds(), Value: value})
	}

	return nil, watched, nil
}
