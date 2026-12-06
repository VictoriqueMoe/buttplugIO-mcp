package integration

import (
	"bufio"
	"io"
	"testing"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/app"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/mock"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const listToys = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_toys","arguments":{}}}`

func seat(t *testing.T, intiface, address string) *app.Seat {
	t.Helper()

	s := &app.Seat{Address: address, Build: func() (*hub.Hub, *hook.Manager) {
		h := hub.New(intiface, "test app")
		return h, hook.New(h, hook.Settings{Strength: 0.5, Buzz: 50 * time.Millisecond, Climb: 0.1, Projects: t.TempDir()})
	}}
	t.Cleanup(func() {
		_ = s.Leave()
	})

	return s
}

func relaying(t *testing.T, s *app.Seat) (io.Writer, *bufio.Reader) {
	t.Helper()

	stdin, typed := io.Pipe()
	printed, stdout := io.Pipe()
	go func() {
		_ = s.Relay(t.Context(), stdin, stdout)
		_ = stdout.Close()
	}()
	t.Cleanup(func() {
		_ = typed.Close()
	})

	return typed, bufio.NewReader(printed)
}

func ask(t *testing.T, w io.Writer, line string) {
	t.Helper()

	_, err := io.WriteString(w, line+"\n")
	require.NoError(t, err)
}

func answer(t *testing.T, r *bufio.Reader) string {
	t.Helper()

	got := make(chan string, 1)
	go func() {
		line, _ := r.ReadString('\n')
		got <- line
	}()

	select {
	case line := <-got:
		return line
	case <-time.After(3 * time.Second):
		t.Fatal("no answer came back")
		return ""
	}
}

func TestSeat_AnswersFromTheLeader(t *testing.T) {
	// given
	server := mock.Start(t, mock.Standard{Toys: []string{mock.Dolce}})
	address := nowhere(t)
	leader := seat(t, server.URL, address)
	took, err := leader.Take()
	require.NoError(t, err)
	require.True(t, took)
	follower := seat(t, server.URL, address)
	stdin, stdout := relaying(t, follower)

	// when
	ask(t, stdin, listToys)

	// then
	line := answer(t, stdout)
	assert.Contains(t, line, `"id":1`)
	assert.Contains(t, line, "Lovense Dolce")
}

func TestSeat_TakeSaysWhenTheSeatIsTaken(t *testing.T) {
	// given
	server := mock.Start(t, mock.Standard{})
	address := nowhere(t)
	leader := seat(t, server.URL, address)
	_, err := leader.Take()
	require.NoError(t, err)

	// when
	took, err := seat(t, server.URL, address).Take()

	// then
	require.NoError(t, err)
	assert.False(t, took)
}

func TestSeat_TakesOverWhenTheLeaderLeaves(t *testing.T) {
	// given
	server := mock.Start(t, mock.Standard{Toys: []string{mock.Dolce}})
	address := nowhere(t)
	leader := seat(t, server.URL, address)
	_, err := leader.Take()
	require.NoError(t, err)
	follower := seat(t, server.URL, address)
	stdin, stdout := relaying(t, follower)
	ask(t, stdin, listToys)
	answer(t, stdout)

	// when
	require.NoError(t, leader.Leave())
	ask(t, stdin, listToys)

	// then
	line := answer(t, stdout)
	assert.Contains(t, line, "Lovense Dolce")
}

func TestSeat_AnswersRequestsSideBySide(t *testing.T) {
	// given
	server := mock.Start(t, mock.Standard{Toys: []string{mock.Dolce}})
	only := seat(t, server.URL, nowhere(t))
	_, err := only.Take()
	require.NoError(t, err)
	stdin, stdout := relaying(t, only)

	// when
	ask(t, stdin, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"find_toys","arguments":{"seconds":1}}}`)
	ask(t, stdin, listToys)

	// then
	assert.Contains(t, answer(t, stdout), `"id":1`)
	assert.Contains(t, answer(t, stdout), `"id":7`)
}

func TestSeat_PassesNotificationsWithoutAnswering(t *testing.T) {
	// given
	server := mock.Start(t, mock.Standard{Toys: []string{mock.Dolce}})
	only := seat(t, server.URL, nowhere(t))
	_, err := only.Take()
	require.NoError(t, err)
	stdin, stdout := relaying(t, only)

	// when
	ask(t, stdin, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	ask(t, stdin, listToys)

	// then
	assert.Contains(t, answer(t, stdout), `"id":1`)
}
