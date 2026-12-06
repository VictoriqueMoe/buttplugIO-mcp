package engine

import "github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"

type (
	Engine interface {
		Name() string
		Enabled() bool
		React(event Event) []hub.Beat
	}

	Event struct {
		HookEventName        string `json:"hook_event_name" jsonschema:"the Claude Code hook event, Stop or Notification"`
		SessionID            string `json:"session_id,omitzero" jsonschema:"the Claude Code session"`
		TranscriptPath       string `json:"transcript_path,omitzero" jsonschema:"the session's transcript file"`
		LastAssistantMessage string `json:"last_assistant_message,omitzero" jsonschema:"Claude's final message of the turn"`
		NotificationType     string `json:"notification_type,omitzero" jsonschema:"the kind of notification"`
	}
)
