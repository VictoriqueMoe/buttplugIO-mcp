package integration

import (
	"encoding/json/v2"
	"testing"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/mock"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/tools"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRead_TakesAReading(t *testing.T) {
	// given
	session, _, _ := serve(t, mock.Standard{Toys: []string{mock.Everything}})

	// when
	result := call(t, session, "read", map[string]any{"toy": "everything toy", "feature": 6})

	// then
	require.False(t, result.IsError, text(result))
	var reading tools.Reading
	require.NoError(t, json.Unmarshal([]byte(text(result)), &reading))
	assert.Equal(t, int64(42), reading.Value)
}

func TestRead_RefusesALiveOnlySensor(t *testing.T) {
	// given
	session, _, _ := serve(t, mock.Standard{Toys: []string{mock.Everything}})

	// when
	result := call(t, session, "read", map[string]any{"toy": "everything toy", "feature": 7})

	// then
	assert.True(t, result.IsError)
	assert.Contains(t, text(result), "cannot be read on request")
}

func TestBattery_ReadsTheCharge(t *testing.T) {
	// given
	session, _, _ := serve(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	result := call(t, session, "battery", map[string]any{"toy": "lovense dolce"})

	// then
	require.False(t, result.IsError, text(result))
	var charge tools.Charge
	require.NoError(t, json.Unmarshal([]byte(text(result)), &charge))
	assert.Equal(t, int64(42), charge.Percent)
}

func TestBattery_ReportsAToyWithout(t *testing.T) {
	// given
	session, _, _ := serve(t, mock.Standard{Toys: []string{mock.Stroker}})

	// when
	result := call(t, session, "battery", map[string]any{"toy": "test stroker"})

	// then
	assert.True(t, result.IsError)
	assert.Contains(t, text(result), "does not report its battery")
}

func TestWatch_CollectsReadings(t *testing.T) {
	// given
	session, _, _ := serve(t, mock.Streaming{Readings: []int{1, 2, 3}, Standard: mock.Standard{Toys: []string{mock.Stroker}}})

	// when
	result := call(t, session, "watch", map[string]any{"toy": "test stroker", "feature": 1, "seconds": 0.2})

	// then
	require.False(t, result.IsError, text(result))
	var watched tools.Watched
	require.NoError(t, json.Unmarshal([]byte(text(result)), &watched))
	var values []int64
	for i, reading := range watched.Readings {
		values = append(values, reading.Value)
		if i > 0 {
			assert.GreaterOrEqual(t, reading.Ms, watched.Readings[i-1].Ms)
		}
	}
	assert.Equal(t, []int64{1, 2, 3}, values)
}
