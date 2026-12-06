package hook

import (
	"testing"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/engine"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"

	"github.com/stretchr/testify/assert"
)

var (
	stop  = engine.Event{HookEventName: "Stop", SessionID: "s1"}
	pulse = []hub.Beat{{Level: hub.Level{Strength: 0.5}, For: time.Second}}
)

func TestManager_Beats_ComeFromTheEngineForTheEvent(t *testing.T) {
	// given
	notification := newMockEngine(t)
	notification.On("Name").Return("Notification")
	finished := newMockEngine(t)
	finished.On("Name").Return("Stop")
	finished.On("Enabled").Return(true)
	finished.On("React", stop).Return(pulse)
	manager := NewManager(nil, notification, finished)

	// when
	beats := manager.beats(stop)

	// then
	assert.Equal(t, pulse, beats)
}

func TestManager_Beats_SkipASwitchedOffEngine(t *testing.T) {
	// given
	finished := newMockEngine(t)
	finished.On("Name").Return("Stop")
	finished.On("Enabled").Return(false)
	manager := NewManager(nil, finished)

	// when
	beats := manager.beats(stop)

	// then
	assert.Empty(t, beats)
	finished.AssertNotCalled(t, "React", stop)
}

func TestManager_Beats_IgnoreAnEventNoEngineAnswers(t *testing.T) {
	// given
	finished := newMockEngine(t)
	finished.On("Name").Return("Stop")
	manager := NewManager(nil, finished)

	// when
	beats := manager.beats(engine.Event{HookEventName: "SessionStart"})

	// then
	assert.Empty(t, beats)
}
