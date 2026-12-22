package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	errChanNotFound = errors.New("chan not found")
	errStopped      = errors.New("conveyer stopped")
	errAlreadyRun   = errors.New("conveyer already started")
)

type Conveyer struct {
	mu       sync.Mutex
	senders  sync.WaitGroup
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	stopped  chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.Mutex{},
		senders:  sync.WaitGroup{},
		handlers: nil,
		started:  false,
		size:     size,
		channels: make(map[string]chan string),
		stopped:  make(chan struct{}),
	}
}

func (c *Conveyer) channel(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in, out := c.channelList(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in, out := c.channel(input), c.channelList(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errAlreadyRun
	}

	c.started = true
	c.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var workers sync.WaitGroup

	var firstErr sync.Once

	var runErr error

	for _, handler := range c.handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := handler(ctx); err != nil {
				firstErr.Do(func() {
					runErr = err

					cancel()
				})
			}
		}()
	}

	<-ctx.Done()
	c.mu.Lock()
	close(c.stopped)
	c.mu.Unlock()

	c.senders.Wait()
	workers.Wait()

	for _, channel := range c.channels {
		close(channel)
	}

	return runErr
}

func (c *Conveyer) Send(input, data string) error {
	c.mu.Lock()

	channel, ok := c.channels[input]
	if !ok {
		c.mu.Unlock()

		return errChanNotFound
	}

	select {
	case <-c.stopped:
		c.mu.Unlock()

		return errStopped
	default:
		c.senders.Add(1)
	}
	c.mu.Unlock()

	defer c.senders.Done()

	select {
	case <-c.stopped:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, ok := c.channels[output]
	c.mu.Unlock()

	if !ok {
		return "", errChanNotFound
	}

	data, open := <-channel
	if !open {
		return undefined, nil
	}

	return data, nil
}
