package hook

import (
	"testing"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook/engine"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"

	"github.com/stretchr/testify/mock"
)

type (
	mockEngine struct {
		mock.Mock
	}
)

func newMockEngine(t *testing.T) *mockEngine {
	created := &mockEngine{}
	created.Test(t)
	t.Cleanup(func() {
		created.AssertExpectations(t)
	})

	return created
}

func (m *mockEngine) Name() string {
	return m.Called().String(0)
}

func (m *mockEngine) Enabled() bool {
	return m.Called().Bool(0)
}

func (m *mockEngine) React(event engine.Event) []hub.Beat {
	beats, _ := m.Called(event).Get(0).([]hub.Beat)

	return beats
}
