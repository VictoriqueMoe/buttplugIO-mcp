package hub

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/VictoriqueMoe/buttplug-go/intiface"
	"github.com/VictoriqueMoe/buttplug-go/toy"
)

type (
	Hub struct {
		url      string
		app      string
		life     context.Context
		end      context.CancelFunc
		dialling chan struct{}
		mu       sync.Mutex
		current  *intiface.Session
		lanes    map[*toy.Motor]*lane
		axes     map[*toy.Axis]held
		stop     context.CancelFunc
	}
)

func New(url, app string) *Hub {
	life, end := context.WithCancel(context.Background())

	return &Hub{
		url:      url,
		app:      app,
		life:     life,
		end:      end,
		dialling: make(chan struct{}, 1),
		lanes:    make(map[*toy.Motor]*lane),
		axes:     make(map[*toy.Axis]held),
	}
}

func (h *Hub) Session(ctx context.Context) (*intiface.Session, error) {
	if current := h.live(); current != nil {
		return current, nil
	}

	select {
	case h.dialling <- struct{}{}:
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	case <-h.life.Done():
		return nil, ErrClosed
	}
	defer func() {
		<-h.dialling
	}()

	if current := h.live(); current != nil {
		return current, nil
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(h.life, cancel)()

	session, err := intiface.Dial(ctx, h.url, h.app)
	if err != nil {
		return nil, err
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if h.life.Err() != nil {
		_ = session.Close()
		return nil, ErrClosed
	}
	h.current = session

	return session, nil
}

func (h *Hub) live() *intiface.Session {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.current == nil || closed(h.current.Ended) {
		return nil
	}

	return h.current
}

func (h *Hub) Toys(ctx context.Context) ([]*toy.Toy, error) {
	session, err := h.Session(ctx)
	if err != nil {
		return nil, err
	}

	return session.Toys(), nil
}

func (h *Hub) Toy(ctx context.Context, name string) (*toy.Toy, error) {
	toys, err := h.Toys(ctx)
	if err != nil {
		return nil, err
	}

	return Pick(toys, name)
}

func (h *Hub) Await(ctx context.Context, name string) (*toy.Toy, error) {
	session, err := h.Session(ctx)
	if err != nil {
		return nil, err
	}

	found, err := Pick(session.Toys(), name)
	if !errors.Is(err, ErrNoToy) {
		return found, err
	}

	for arrival, err := range session.Discover(ctx) {
		if err != nil {
			return nil, err
		}

		match, err := Pick([]*toy.Toy{arrival}, name)
		if err == nil {
			return match, nil
		}
	}

	return nil, fmt.Errorf("%q did not connect: %w", name, ErrNoToy)
}

func (h *Hub) Close() error {
	h.end()

	h.mu.Lock()
	defer h.mu.Unlock()

	if h.current == nil {
		return nil
	}

	return h.current.Close()
}
