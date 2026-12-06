package hub

import (
	"testing"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/mock"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHub_Halt_SendsTheStopEvenWhenAPlayerHasEnded(t *testing.T) {
	// given
	server := mock.Start(t, mock.Standard{Toys: []string{mock.Dolce}})
	h := New(server.URL, "test app")
	t.Cleanup(func() {
		_ = h.Close()
	})
	dolce, err := h.Toy(t.Context(), "lovense dolce")
	require.NoError(t, err)
	ended := make(chan struct{})
	close(ended)
	h.lanes[dolce.Motors[0]] = &lane{toy: dolce, motor: dolce.Motors[0], orders: make(chan order), over: ended}

	// when
	err = h.Halt(t.Context(), Scope{})

	// then
	assert.NoError(t, err)
	assert.Equal(t, `{"Inputs":true,"Outputs":true}`, server.Wants(t, "StopCmd").Body)
}
