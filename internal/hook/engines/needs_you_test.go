package engines

import (
	"testing"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/engine"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"

	"github.com/stretchr/testify/assert"
)

func TestNeedsYou_AnswersNotification(t *testing.T) {
	// given
	needsYou := NewNeedsYou(true, 0.5, time.Second)

	// then
	assert.Equal(t, "Notification", needsYou.Name())
	assert.True(t, needsYou.Enabled())
}

func TestNeedsYou_BuzzesTwice(t *testing.T) {
	// given
	needsYou := NewNeedsYou(true, 0.5, time.Second)

	// when
	beats := needsYou.React(engine.Event{HookEventName: "Notification", NotificationType: "permission_prompt"})

	// then
	assert.Equal(t, []hub.Beat{
		{Level: hub.Level{Strength: 0.5}, For: time.Second},
		{Level: hub.Off, For: time.Second},
		{Level: hub.Level{Strength: 0.5}, For: time.Second},
	}, beats)
}

func TestNeedsYou_IgnoresNotificationsThatDontNeedYou(t *testing.T) {
	// given
	needsYou := NewNeedsYou(true, 0.5, time.Second)

	// when
	beats := needsYou.React(engine.Event{HookEventName: "Notification", NotificationType: "auth_success"})

	// then
	assert.Empty(t, beats)
}

func TestNeedsYou_SaysWhenSwitchedOff(t *testing.T) {
	// given
	needsYou := NewNeedsYou(false, 0.5, time.Second)

	// then
	assert.False(t, needsYou.Enabled())
}
