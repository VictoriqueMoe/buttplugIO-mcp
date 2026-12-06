package integration

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/mock"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func connect(t *testing.T, with mock.Intiface) (*hub.Hub, *mock.Server) {
	t.Helper()

	server := mock.Start(t, with)
	h := hub.New(server.URL, "test app")
	t.Cleanup(func() {
		_ = h.Close()
	})

	return h, server
}

func nowhere(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	return address
}

func silent(t *testing.T) (string, <-chan struct{}) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = listener.Close()
	})

	accepted := make(chan struct{})
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		t.Cleanup(func() {
			_ = conn.Close()
		})
		close(accepted)
	}()

	return listener.Addr().String(), accepted
}

func TestHub_Close_AbortsADialThatNeverAnswers(t *testing.T) {
	// given
	address, accepted := silent(t)
	h := hub.New("ws://"+address, "test app")
	dialled := make(chan struct{})
	go func() {
		_, _ = h.Toys(context.Background())
		close(dialled)
	}()
	mock.Wait(t, accepted, "the dial")

	// when
	closed := make(chan struct{})
	go func() {
		_ = h.Close()
		close(closed)
	}()

	// then
	mock.Wait(t, closed, "the close")
	mock.Wait(t, dialled, "the dial giving up")
}

func TestHub_Session_LetsOthersGiveUpWhileADialHangs(t *testing.T) {
	// given
	address, accepted := silent(t)
	h := hub.New("ws://"+address, "test app")
	t.Cleanup(func() {
		_ = h.Close()
	})
	go func() {
		_, _ = h.Toys(context.Background())
	}()
	mock.Wait(t, accepted, "the dial")
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	// when
	gaveUp := make(chan struct{})
	var err error
	go func() {
		_, err = h.Toys(ctx)
		close(gaveUp)
	}()

	// then
	mock.Wait(t, gaveUp, "the second caller giving up")
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestHub_Toy_FindsANickname(t *testing.T) {
	// given
	h, _ := connect(t, mock.Standard{Toys: []string{mock.Dolce, mock.Everything}})

	// when
	found, err := h.Toy(t.Context(), "everything toy")

	// then
	require.NoError(t, err)
	assert.Equal(t, "Test Everything", found.Model)
}

func TestHub_Session_ReportsWhenIntifaceIsDown(t *testing.T) {
	// given
	h := hub.New("ws://"+nowhere(t), "test app")
	t.Cleanup(func() {
		_ = h.Close()
	})

	// when
	_, err := h.Toys(t.Context())

	// then
	assert.Error(t, err)
}

func TestHub_Session_RedialsAfterADrop(t *testing.T) {
	// given
	h, server := connect(t, mock.Standard{Toys: []string{mock.Dolce}})
	first, err := h.Session(t.Context())
	require.NoError(t, err)
	server.Drop()
	mock.Wait(t, first.Ended, "the session ending")

	// when
	toys, err := h.Toys(t.Context())

	// then
	require.NoError(t, err)
	assert.Len(t, toys, 1)
	assert.Equal(t, 2, server.Count("RequestServerInfo"))
}

func TestHub_Await_WaitsForANamedToy(t *testing.T) {
	// given
	h, _ := connect(t, mock.Finding{Found: []string{mock.Dolce}})

	// when
	found, err := h.Await(t.Context(), "lovense dolce")

	// then
	require.NoError(t, err)
	assert.Equal(t, uint32(0), found.Slot)
}
