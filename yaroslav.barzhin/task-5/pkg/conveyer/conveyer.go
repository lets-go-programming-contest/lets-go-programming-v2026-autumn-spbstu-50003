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
	errAlreadyRun   = errors.New("conveyer can only run once")
)

type Conveyer struct {
	mu       sync.Mutex
	channels map[string]chan string
	handlers []func(context.Context) error
	size     int
	started  bool
	stopped  chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.Mutex{},
		channels: make(map[string]chan string),
		handlers: nil,
		size:     size,
		started:  false,
		stopped:  make(chan struct{}),
		senders:  sync.WaitGroup{},
	}
}

func (c *Conveyer) channel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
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
	c.register(func() func(context.Context) error {
		in, out := c.channel(input), c.channel(output)

		return func(ctx context.Context) error { return handler(ctx, in, out) }
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.register(func() func(context.Context) error {
		in, out := c.channelList(inputs), c.channel(output)

		return func(ctx context.Context) error { return handler(ctx, in, out) }
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.register(func() func(context.Context) error {
		in, out := c.channel(input), c.channelList(outputs)

		return func(ctx context.Context) error { return handler(ctx, in, out) }
	})
}

func (c *Conveyer) register(bind func() func(context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.started {
		c.handlers = append(c.handlers, bind())
	}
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

	var firstError sync.Once

	var runErr error

	for _, handler := range c.handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := handler(ctx); err != nil {
				firstError.Do(func() {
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

	// wait for every sender before closing the shared channels
	c.senders.Wait()
	workers.Wait()

	for _, channel := range c.channels {
		close(channel)
	}

	return runErr
}

func (c *Conveyer) Send(input, data string) error {
	channel, err := c.beginSend(input)
	if err != nil {
		return err
	}
	defer c.senders.Done()

	select {
	case <-c.stopped:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) beginSend(name string) (chan string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, ok := c.channels[name]
	if !ok {
		return nil, errChanNotFound
	}

	select {
	case <-c.stopped:
		return nil, errStopped
	default:
		c.senders.Add(1)

		return channel, nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, exists := c.channels[output]
	c.mu.Unlock()

	if !exists {
		return "", errChanNotFound
	}

	data, open := <-channel
	if !open {
		return undefined, nil
	}

	return data, nil
}
