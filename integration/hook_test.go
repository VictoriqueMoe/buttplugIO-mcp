package integration

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/app"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/mock"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	hooked struct {
		hub      *hub.Hub
		server   *mock.Server
		session  *mcp.ClientSession
		projects string
	}
)

func hookUp(t *testing.T, toys ...string) hooked {
	t.Helper()

	return hookWith(t, true, true, toys...)
}

func hookWith(t *testing.T, finished, needsYou bool, toys ...string) hooked {
	t.Helper()

	if len(toys) == 0 {
		toys = []string{mock.Dolce}
	}
	h, server := connect(t, mock.Standard{Toys: toys})
	projects := t.TempDir()
	k := hook.New(h, hook.Settings{Finished: finished, NeedsYou: needsYou, Strength: 0.5, Buzz: 50 * time.Millisecond, Climb: 0.1, Projects: projects})
	host := httptest.NewServer(app.Handler(h, k))
	t.Cleanup(host.Close)

	return hooked{hub: h, server: server, session: client(t, host.URL), projects: projects}
}

func (k hooked) send(t *testing.T, event map[string]any) {
	t.Helper()

	result := call(t, k.session, "react", event)
	require.False(t, result.IsError, text(result))
}

func (k hooked) transcript(t *testing.T, lines ...string) string {
	t.Helper()

	path := filepath.Join(k.projects, "project", "session.jsonl")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600))

	return path
}

func stopped(path, final string) map[string]any {
	return map[string]any{"hook_event_name": "Stop", "session_id": "s1", "transcript_path": path, "last_assistant_message": final}
}

func noticed(kind string) map[string]any {
	return map[string]any{"hook_event_name": "Notification", "session_id": "s1", "notification_type": kind}
}

func history(server *mock.Server, feature float64) []float64 {
	var values []float64
	for _, got := range server.Seen("OutputCmd") {
		if got.Fields["FeatureIndex"] != feature {
			continue
		}

		for _, power := range got.Fields["Command"].(map[string]any) {
			values = append(values, power.(map[string]any)["Value"].(float64))
		}
	}

	return values
}

func TestHook_StopBuzzesOnce(t *testing.T) {
	// given
	k := hookUp(t)

	// when
	k.send(t, stopped("", "All done."))

	// then
	assert.Equal(t, []float64{10, 0}, sent(t, k.server, 0, 0, 2))
}

func TestHook_StaysStillWhenSwitchedOff(t *testing.T) {
	// given
	k := hookWith(t, false, false)

	// when
	k.send(t, stopped("", "You're absolutely right."))
	k.send(t, noticed("permission_prompt"))

	// then
	time.Sleep(300 * time.Millisecond)
	assert.Zero(t, k.server.Count("OutputCmd"))
}

func TestHook_EachHookSwitchesOffAlone(t *testing.T) {
	// given
	k := hookWith(t, false, true)

	// when
	k.send(t, stopped("", "All done."))
	k.send(t, noticed("permission_prompt"))

	// then
	assert.Equal(t, []float64{10, 0, 10, 0}, sent(t, k.server, 0, 0, 4))
	time.Sleep(300 * time.Millisecond)
	assert.Equal(t, []float64{10, 0, 10, 0}, history(k.server, 0))
}

func TestHook_NeedsYouBuzzesTwice(t *testing.T) {
	// given
	k := hookUp(t)

	// when
	k.send(t, noticed("permission_prompt"))

	// then
	assert.Equal(t, []float64{10, 0, 10, 0}, sent(t, k.server, 0, 0, 4))
}

func TestHook_IgnoresOtherNotifications(t *testing.T) {
	// given
	k := hookUp(t)

	// when
	k.send(t, noticed("auth_success"))
	k.send(t, stopped("", "All done."))

	// then
	assert.Equal(t, []float64{10, 0}, sent(t, k.server, 0, 0, 2))
	time.Sleep(300 * time.Millisecond)
	assert.Equal(t, []float64{10, 0}, history(k.server, 0))
}

func TestHook_AbsolutelyRightClimbs(t *testing.T) {
	// given
	k := hookUp(t)
	path := k.transcript(t, `{"type":"assistant","uuid":"u1","isSidechain":false,"message":{"content":[{"type":"text","text":"You're absolutely right!"}]}}`)

	// when
	k.send(t, stopped(path, "Fixed it."))
	first := sent(t, k.server, 0, 0, 2)
	k.send(t, stopped(path, "Fixed it again."))
	second := sent(t, k.server, 0, 0, 2)

	// then
	assert.Equal(t, []float64{12, 0}, first)
	assert.Equal(t, []float64{10, 0}, second)
}

func TestHook_CountsTheFinalMessageAtOnce(t *testing.T) {
	// given
	k := hookUp(t)

	// when
	k.send(t, stopped(filepath.Join(k.projects, "missing.jsonl"), "You're absolutely right."))

	// then
	assert.Equal(t, []float64{12, 0}, sent(t, k.server, 0, 0, 2))
}

func TestHook_RestoresWhatClaudeSet(t *testing.T) {
	// given
	k := hookUp(t)
	d := dolce(t, k.hub)
	require.NoError(t, k.hub.Set(t.Context(), d, d.Motors[:1], hub.Program{After: hub.Level{Strength: 0.25}}))

	// when
	k.send(t, stopped("", "All done."))

	// then
	assert.Equal(t, []float64{5, 10, 5}, sent(t, k.server, 0, 0, 3))
	time.Sleep(300 * time.Millisecond)
	assert.Equal(t, []float64{5, 10, 5}, history(k.server, 0))
}

func TestHook_TimersKeepCountingThroughABuzz(t *testing.T) {
	// given
	k := hookUp(t)
	d := dolce(t, k.hub)
	require.NoError(t, k.hub.Set(t.Context(), d, d.Motors[:1], hub.Program{Beats: []hub.Beat{{Level: hub.Level{Strength: 0.25}, For: 300 * time.Millisecond}}, After: hub.Off}))
	began := time.Now()

	// when
	k.send(t, stopped("", "All done."))

	// then
	assert.Equal(t, []float64{5, 10, 5, 0}, sent(t, k.server, 0, 0, 4))
	assert.WithinRange(t, time.Now(), began.Add(250*time.Millisecond), began.Add(450*time.Millisecond))
}

func TestHook_ANewerReactionReplacesTheOlder(t *testing.T) {
	// given
	k := hookUp(t)

	// when
	k.send(t, noticed("permission_prompt"))
	k.send(t, stopped("", "All done."))

	// then
	time.Sleep(400 * time.Millisecond)
	values := history(k.server, 0)
	require.NotEmpty(t, values)
	assert.Equal(t, 0.0, values[len(values)-1])
	buzzes := 0
	for _, value := range values {
		if value == 10 {
			buzzes++
		}
	}
	assert.LessOrEqual(t, buzzes, 2)
}

func TestHook_StrokesAStrokerOncePerBuzz(t *testing.T) {
	// given
	k := hookUp(t, mock.Stroker)

	// when
	k.send(t, stopped("", "All done."))

	// then
	assert.Equal(t, `{"Command":{"HwPositionWithDuration":{"Duration":25,"Value":100}},"DeviceIndex":1,"FeatureIndex":0}`, k.server.Wants(t, "OutputCmd").Body)
	assert.Equal(t, `{"Command":{"HwPositionWithDuration":{"Duration":25,"Value":0}},"DeviceIndex":1,"FeatureIndex":0}`, k.server.Wants(t, "OutputCmd").Body)
}
