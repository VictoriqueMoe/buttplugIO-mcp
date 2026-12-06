package tools

import (
	"context"

	"github.com/VictoriqueMoe/buttplug-go/toy"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	Listing struct {
		Toys []ToyInfo `json:"toys"`
	}

	ToyInfo struct {
		Slot        uint32       `json:"slot"`
		Model       string       `json:"model"`
		Nickname    string       `json:"nickname"`
		PaceMs      int64        `json:"pace_ms"`
		Motors      []MotorInfo  `json:"motors"`
		Axes        []AxisInfo   `json:"axes"`
		Sensors     []SensorInfo `json:"sensors"`
		Unsupported []string     `json:"unsupported"`
	}

	MotorInfo struct {
		Feature uint32 `json:"feature"`
		Motion  string `json:"motion"`
		Label   string `json:"label"`
		Lowest  int32  `json:"lowest"`
		Highest int32  `json:"highest"`
	}

	AxisInfo struct {
		Feature   uint32 `json:"feature"`
		Label     string `json:"label"`
		Lowest    int32  `json:"lowest"`
		Highest   int32  `json:"highest"`
		FastestMs int64  `json:"fastest_ms"`
		SlowestMs int64  `json:"slowest_ms"`
	}

	SensorInfo struct {
		Feature  uint32 `json:"feature"`
		Sense    string `json:"sense"`
		Label    string `json:"label"`
		Readable bool   `json:"readable"`
		Live     bool   `json:"live"`
		Lowest   int32  `json:"lowest"`
		Highest  int32  `json:"highest"`
	}

	nothing struct{}
)

func (k toolkit) list(ctx context.Context, _ *mcp.CallToolRequest, _ nothing) (*mcp.CallToolResult, Listing, error) {
	toys, err := k.hub.Toys(ctx)
	if err != nil {
		return nil, Listing{}, err
	}

	return nil, catalogue(toys), nil
}

func catalogue(toys []*toy.Toy) Listing {
	listing := Listing{Toys: make([]ToyInfo, 0, len(toys))}
	for _, found := range toys {
		listing.Toys = append(listing.Toys, describe(found))
	}

	return listing
}

func describe(t *toy.Toy) ToyInfo {
	info := ToyInfo{
		Slot:        t.Slot,
		Model:       t.Model,
		Nickname:    t.Nickname(),
		PaceMs:      t.Pace().Milliseconds(),
		Motors:      make([]MotorInfo, 0, len(t.Motors)),
		Axes:        make([]AxisInfo, 0, len(t.Axes)),
		Sensors:     make([]SensorInfo, 0, len(t.Sensors)),
		Unsupported: append([]string{}, t.Unsupported...),
	}

	for _, motor := range t.Motors {
		info.Motors = append(info.Motors, MotorInfo{
			Feature: motor.Feature,
			Motion:  string(motor.Motion),
			Label:   motor.Label,
			Lowest:  motor.Lowest,
			Highest: motor.Highest,
		})
	}

	for _, axis := range t.Axes {
		info.Axes = append(info.Axes, AxisInfo{
			Feature:   axis.Feature,
			Label:     axis.Label,
			Lowest:    axis.Lowest,
			Highest:   axis.Highest,
			FastestMs: axis.Fastest.Milliseconds(),
			SlowestMs: axis.Slowest.Milliseconds(),
		})
	}

	for _, sensor := range t.Sensors {
		info.Sensors = append(info.Sensors, SensorInfo{
			Feature:  sensor.Feature,
			Sense:    string(sensor.Sense),
			Label:    sensor.Label,
			Readable: sensor.Readable,
			Live:     sensor.Live,
			Lowest:   sensor.Lowest,
			Highest:  sensor.Highest,
		})
	}

	return info
}
