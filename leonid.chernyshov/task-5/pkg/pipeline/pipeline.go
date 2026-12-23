package pipeline

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const emptyValue = "undefined"

var (
	errAlreadyRunning = errors.New("pipeline already running")
	errStopped        = errors.New("pipeline stopped")
	errChannelMissing = errors.New("channel not found")
)

type Pipeline struct {
	mu       sync.Mutex
	sendMu   sync.RWMutex
	running  bool
	bufSize  int
	channels map[string]chan string
	workers  []func(context.Context) error
	stopCh   chan struct{}
}

func New(bufSize int) *Pipeline {
	return &Pipeline{
		bufSize:  bufSize,
		channels: make(map[string]chan string),
		stopCh:   make(chan struct{}),
	}
}

func (p *Pipeline) Send(name, data string) error {
	ch := p.lookup(name)
	if ch == nil {
		return fmt.Errorf("%w: %q", errChannelMissing, name)
	}

	p.sendMu.RLock()
	defer p.sendMu.RUnlock()

	select {
	case <-p.stopCh:
		return errStopped
	default:
	}

	select {
	case <-p.stopCh:
		return errStopped
	case ch <- data:
		return nil
	}
}

func (p *Pipeline) Recv(name string) (string, error) {
	ch := p.lookup(name)
	if ch == nil {
		return "", fmt.Errorf("%w: %q", errChannelMissing, name)
	}

	data, ok := <-ch
	if !ok {
		return emptyValue, nil
	}

	return data, nil
}

func (p *Pipeline) lookup(name string) chan string {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.channels[name]
}
