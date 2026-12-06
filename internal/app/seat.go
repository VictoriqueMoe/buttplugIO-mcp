package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
)

type (
	Seat struct {
		Address string
		Build   func() (*hub.Hub, *hook.Manager)
		mu      sync.Mutex
		server  *http.Server
		hub     *hub.Hub
	}

	envelope struct {
		ID jsontext.Value `json:"id,omitzero"`
	}

	failure struct {
		JSONRPC string         `json:"jsonrpc"`
		ID      jsontext.Value `json:"id"`
		Error   problem        `json:"error"`
	}

	problem struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}

	tail struct {
		w    io.Writer
		last byte
	}
)

const internalError = -32603

func (s *Seat) Take() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.server != nil {
		return true, nil
	}

	listener, err := net.Listen("tcp", s.Address)
	if err != nil {
		if conn, taken := net.Dial("tcp", s.Address); taken == nil {
			_ = conn.Close()
			return false, nil
		}

		return false, fmt.Errorf("take %s: %w", s.Address, err)
	}

	h, k := s.Build()
	server := &http.Server{Handler: Handler(h, k)}
	go func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("serve the other Claude windows", "error", err)
		}
	}()
	go func() {
		if _, err := h.Session(context.Background()); err != nil {
			slog.Error("reach Intiface, trying again on the next request", "error", err)
		}
	}()
	s.server, s.hub = server, h

	return true, nil
}

func (s *Seat) Leave() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.server == nil {
		return nil
	}

	err := errors.Join(s.server.Close(), s.hub.Close())
	s.server, s.hub = nil, nil

	return err
}

func (s *Seat) Relay(ctx context.Context, in io.Reader, out io.Writer) error {
	reader := bufio.NewReader(in)

	var (
		writing sync.Mutex
		pending sync.WaitGroup
	)
	defer pending.Wait()

	for {
		line, err := reader.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			pending.Go(func() {
				s.pass(ctx, line, out, &writing)
			})
		}

		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read from Claude: %w", err)
		}
	}
}

func (s *Seat) pass(ctx context.Context, request []byte, out io.Writer, writing *sync.Mutex) {
	response, err := s.post(ctx, request)
	if failed, ok := errors.AsType[*net.OpError](err); ok && failed.Op == "dial" {
		if _, err = s.Take(); err == nil {
			response, err = s.post(ctx, request)
		}
	}
	if err != nil {
		answerWith(request, err, out, writing)
		return
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusAccepted {
		return
	}
	if response.StatusCode != http.StatusOK {
		answerWith(request, fmt.Errorf("the leading window answered %s", response.Status), out, writing)
		return
	}

	writing.Lock()
	defer writing.Unlock()

	written := &tail{w: out}
	if _, err := io.Copy(written, response.Body); err != nil {
		slog.Error("pass an answer to Claude", "error", err)
		return
	}
	if written.last != '\n' {
		_, _ = out.Write([]byte("\n"))
	}
}

func (s *Seat) post(ctx context.Context, request []byte) (*http.Response, error) {
	sending, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+s.Address+"/mcp", bytes.NewReader(request))
	if err != nil {
		return nil, err
	}
	sending.Header.Set("Content-Type", "application/json")
	sending.Header.Set("Accept", "application/json, text/event-stream")

	return http.DefaultClient.Do(sending)
}

func answerWith(request []byte, cause error, out io.Writer, writing *sync.Mutex) {
	var asked envelope
	if err := json.Unmarshal(request, &asked); err != nil || len(asked.ID) == 0 {
		slog.Error("pass a message on", "error", cause)
		return
	}

	reply, err := json.Marshal(failure{JSONRPC: "2.0", ID: asked.ID, Error: problem{Code: internalError, Message: cause.Error()}})
	if err != nil {
		slog.Error("answer Claude", "error", err)
		return
	}

	writing.Lock()
	defer writing.Unlock()

	_, _ = out.Write(append(reply, '\n'))
}

func (t *tail) Write(p []byte) (int, error) {
	if len(p) > 0 {
		t.last = p[len(p)-1]
	}

	return t.w.Write(p)
}
