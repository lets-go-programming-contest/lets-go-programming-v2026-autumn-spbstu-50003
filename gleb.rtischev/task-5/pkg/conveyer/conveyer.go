package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	errChannelMissing = errors.New("chan not found")
	errAlreadyStarted = errors.New("conveyer already started")
	errStopped        = errors.New("conveyer stopped")
)

type Conveyer struct {
	mu       sync.Mutex
	sends    sync.WaitGroup
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	stopped  chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.Mutex{},
		sends:    sync.WaitGroup{},
		size:     max(size, 0),
		channels: make(map[string]chan string),
		handlers: nil,
		started:  false,
		stopped:  make(chan struct{}),
	}
}

func (c *Conveyer) Send(input, data string) error {
	c.mu.Lock()

	channel := c.channels[input]
	if channel == nil {
		c.mu.Unlock()

		return errChannelMissing
	}

	select {
	case <-c.stopped:
		c.mu.Unlock()

		return errStopped
	default:
		c.sends.Add(1)
		c.mu.Unlock()
	}

	defer c.sends.Done()

	select {
	case <-c.stopped:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel := c.channels[output]
	c.mu.Unlock()

	if channel == nil {
		return "", errChannelMissing
	}

	data, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return data, nil
}
