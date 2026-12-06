package integration

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/app"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/mock"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/tools"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serve(t *testing.T, with mock.Intiface) (*mcp.ClientSession, *mock.Server, string) {
	t.Helper()

	h, server := connect(t, with)
	host := httptest.NewServer(app.Handler(h, hook.New(h, hook.Settings{Strength: 0.5, Buzz: 50 * time.Millisecond, Climb: 0.1, Projects: t.TempDir()})))
	t.Cleanup(host.Close)

	return client(t, host.URL), server, host.URL
}

func client(t *testing.T, url string) *mcp.ClientSession {
	t.Helper()

	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: url + "/mcp"}, nil)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = session.Close()
	})

	return session
}

func call(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()

	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(t, err)

	return result
}

func text(result *mcp.CallToolResult) string {
	var parts []string
	for _, content := range result.Content {
		if written, ok := content.(*mcp.TextContent); ok {
			parts = append(parts, written.Text)
		}
	}

	return strings.Join(parts, "\n")
}

func TestListToys_DescribesEveryPart(t *testing.T) {
	// given
	session, _, _ := serve(t, mock.Standard{Toys: []string{mock.Everything}})

	// when
	result := call(t, session, "list_toys", map[string]any{})

	// then
	require.False(t, result.IsError, text(result))
	var listing tools.Listing
	require.NoError(t, json.Unmarshal([]byte(text(result)), &listing))
	require.Len(t, listing.Toys, 1)
	everything := listing.Toys[0]
	assert.Equal(t, "Everything Toy", everything.Nickname)
	var motions []string
	for _, motor := range everything.Motors {
		motions = append(motions, motor.Motion)
	}
	assert.Equal(t, []string{"Rotate", "Oscillate", "Constrict", "Spray", "Temperature", "Led"}, motions)
	assert.Equal(t, tools.MotorInfo{Feature: 0, Motion: "Rotate", Label: "Spin", Lowest: -20, Highest: 20}, everything.Motors[0])
	assert.Equal(t, []tools.SensorInfo{
		{Feature: 6, Sense: "Rssi", Label: "Signal", Readable: true, Lowest: -100, Highest: 0},
		{Feature: 7, Sense: "Button", Label: "Button", Live: true, Lowest: 0, Highest: 1},
	}, everything.Sensors)
}

func TestDrive_ReachesIntiface(t *testing.T) {
	// given
	session, server, _ := serve(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	result := call(t, session, "drive", map[string]any{"toy": "lovense dolce", "motion": "Vibrate", "strength": 0.5})

	// then
	require.False(t, result.IsError, text(result))
	bodies := []string{server.Wants(t, "OutputCmd").Body, server.Wants(t, "OutputCmd").Body}
	assert.ElementsMatch(t, []string{
		`{"Command":{"Vibrate":{"Value":10}},"DeviceIndex":0,"FeatureIndex":0}`,
		`{"Command":{"Vibrate":{"Value":10}},"DeviceIndex":0,"FeatureIndex":1}`,
	}, bodies)
}

func TestDrive_StopsAfterTheSeconds(t *testing.T) {
	// given
	session, server, _ := serve(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	result := call(t, session, "drive", map[string]any{"toy": "lovense dolce", "motion": "Vibrate", "strength": 0.5, "feature": 0, "seconds": 0.1})

	// then
	require.False(t, result.IsError, text(result))
	assert.Equal(t, []float64{10, 0}, sent(t, server, 0, 0, 2))
}

func TestDrive_ReportsLibraryErrors(t *testing.T) {
	// given
	session, _, _ := serve(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	result := call(t, session, "drive", map[string]any{"toy": "lovense dolce", "motion": "Rotate", "strength": 0.5})

	// then
	assert.True(t, result.IsError)
	assert.Contains(t, text(result), "the toy has no motor for that motion")
}

func TestStep_SetsTheMotorsOwnStep(t *testing.T) {
	// given
	session, server, _ := serve(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	result := call(t, session, "step", map[string]any{"toy": "lovense dolce", "feature": 0, "step": 7})

	// then
	require.False(t, result.IsError, text(result))
	assert.Equal(t, `{"Command":{"Vibrate":{"Value":7}},"DeviceIndex":0,"FeatureIndex":0}`, server.Wants(t, "OutputCmd").Body)
}

func TestGlide_MovesAnAxis(t *testing.T) {
	// given
	session, server, _ := serve(t, mock.Standard{Toys: []string{mock.Stroker}})

	// when
	result := call(t, session, "glide", map[string]any{"toy": "test stroker", "feature": 0, "position": 0.8, "milliseconds": 500})

	// then
	require.False(t, result.IsError, text(result))
	assert.Equal(t, `{"Command":{"HwPositionWithDuration":{"Duration":500,"Value":80}},"DeviceIndex":1,"FeatureIndex":0}`, server.Wants(t, "OutputCmd").Body)
}

func TestPattern_PlaysEveryBeat(t *testing.T) {
	// given
	session, server, _ := serve(t, mock.Standard{Toys: []string{mock.Dolce}})
	beats := []map[string]any{{"strength": 1, "milliseconds": 50}, {"strength": 0.5, "milliseconds": 50}}

	// when
	result := call(t, session, "pattern", map[string]any{"toy": "lovense dolce", "motion": "Vibrate", "feature": 0, "beats": beats, "repeat": 2})

	// then
	require.False(t, result.IsError, text(result))
	assert.Equal(t, []float64{20, 10, 20, 10, 0}, sent(t, server, 0, 0, 5))
}

func TestPattern_RefusesBadBeatsUpFront(t *testing.T) {
	tests := []struct {
		name   string
		beats  []map[string]any
		repeat int
	}{
		{name: "too strong", beats: []map[string]any{{"strength": 2, "milliseconds": 50}}, repeat: 1},
		{name: "no length", beats: []map[string]any{{"strength": 0.5, "milliseconds": 0}}, repeat: 1},
		{name: "no rounds", beats: []map[string]any{{"strength": 0.5, "milliseconds": 50}}, repeat: 0},
		{name: "no beats", beats: []map[string]any{}, repeat: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			session, server, _ := serve(t, mock.Standard{Toys: []string{mock.Dolce}})

			// when
			result := call(t, session, "pattern", map[string]any{"toy": "lovense dolce", "motion": "Vibrate", "beats": tc.beats, "repeat": tc.repeat})

			// then
			assert.True(t, result.IsError)
			assert.Zero(t, server.Count("OutputCmd"))
		})
	}
}

func TestHalt_StopsEverything(t *testing.T) {
	// given
	session, server, _ := serve(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	result := call(t, session, "halt", map[string]any{})

	// then
	require.False(t, result.IsError, text(result))
	assert.Equal(t, `{"Inputs":true,"Outputs":true}`, server.Wants(t, "StopCmd").Body)
}

func TestHalt_StopsOnlyMovementOnOneToy(t *testing.T) {
	// given
	session, server, _ := serve(t, mock.Standard{Toys: []string{mock.Dolce}})

	// when
	result := call(t, session, "halt", map[string]any{"toy": "lovense dolce", "kind": "movement"})

	// then
	require.False(t, result.IsError, text(result))
	assert.Equal(t, `{"DeviceIndex":0,"Inputs":false,"Outputs":true}`, server.Wants(t, "StopCmd").Body)
}

func TestFindToys_ReturnsWhatConnected(t *testing.T) {
	// given
	session, _, _ := serve(t, mock.Finding{Found: []string{mock.Dolce}})

	// when
	result := call(t, session, "find_toys", map[string]any{"seconds": 0.2})

	// then
	require.False(t, result.IsError, text(result))
	var listing tools.Listing
	require.NoError(t, json.Unmarshal([]byte(text(result)), &listing))
	require.Len(t, listing.Toys, 1)
	assert.Equal(t, "Lovense Dolce", listing.Toys[0].Model)
}

func TestFindToys_WaitsForANamedToy(t *testing.T) {
	// given
	session, _, _ := serve(t, mock.Finding{Found: []string{mock.Dolce}})

	// when
	result := call(t, session, "find_toys", map[string]any{"seconds": 1, "name": "lovense dolce"})

	// then
	require.False(t, result.IsError, text(result))
	assert.Contains(t, text(result), "Lovense Dolce")
}

func TestMcp_RefusesARequestForAnotherHost(t *testing.T) {
	// given
	_, server, url := serve(t, mock.Standard{Toys: []string{mock.Dolce}})
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"react","arguments":{"hook_event_name":"Stop"}}}`))
	require.NoError(t, err)
	request.Host = "rebound.example:6969"
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")

	// when
	response, err := http.DefaultClient.Do(request)

	// then
	require.NoError(t, err)
	defer response.Body.Close()
	assert.Equal(t, http.StatusForbidden, response.StatusCode)
	time.Sleep(200 * time.Millisecond)
	assert.Zero(t, server.Count("OutputCmd"))
}

func TestMcp_RefusesCrossSiteRequests(t *testing.T) {
	// given
	_, _, url := serve(t, mock.Standard{})
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url+"/mcp", strings.NewReader(`{}`))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Sec-Fetch-Site", "cross-site")

	// when
	response, err := http.DefaultClient.Do(request)

	// then
	require.NoError(t, err)
	defer response.Body.Close()
	assert.Equal(t, http.StatusForbidden, response.StatusCode)
}
