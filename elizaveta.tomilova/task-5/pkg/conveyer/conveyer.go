package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	errChannelNotFound = errors.New("chan not found")
	errStopped         = errors.New("conveyer stopped")
	errAlreadyStarted  = errors.New("conveyer already started")
)

type stage func(context.Context) error

type conveyer struct {
	mu       sync.Mutex
	sends    sync.WaitGroup
	channels map[string]chan string
	stages   []stage
	done     chan struct{}
	size     int
	started  bool
}

func New(size int) *conveyer {
	return &conveyer{
		mu:       sync.Mutex{},
		sends:    sync.WaitGroup{},
		stages:   nil,
		started:  false,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
		size:     size,
	}
}

func (c *conveyer) getOrCreateChannel(name string) chan string {
	channel, found := c.channels[name]
	if !found {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.getOrCreateChannel(name)
	}

	return channels
}

func (c *conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.register(func() stage {
		in, out := c.getOrCreateChannel(input), c.getOrCreateChannel(output)

		return func(ctx context.Context) error { return handler(ctx, in, out) }
	})
}

func (c *conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.register(func() stage {
		in, out := c.channelList(inputs), c.getOrCreateChannel(output)

		return func(ctx context.Context) error { return handler(ctx, in, out) }
	})
}

func (c *conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.register(func() stage {
		in, out := c.getOrCreateChannel(input), c.channelList(outputs)

		return func(ctx context.Context) error { return handler(ctx, in, out) }
	})
}

func (c *conveyer) register(bind func() stage) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.started {
		c.stages = append(c.stages, bind())
	}
}

func (c *conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errAlreadyStarted
	}

	c.started = true
	c.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)

	var workers sync.WaitGroup

	defer c.stop(cancel, &workers)

	failures := make(chan error, 1)

	for _, runStage := range c.stages {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := runStage(ctx); err != nil {
				select {
				case failures <- err:
				default:
				}
			}
		}()
	}

	select {
	case err := <-failures:
		return err
	case <-ctx.Done():
		return nil
	}
}

func (c *conveyer) stop(cancel context.CancelFunc, workers *sync.WaitGroup) {
	cancel()

	c.mu.Lock()
	close(c.done)
	c.mu.Unlock()

	workers.Wait()
	c.sends.Wait()

	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *conveyer) Send(input, data string) error {
	c.mu.Lock()
	channel, found := c.channels[input]

	if !found {
		c.mu.Unlock()

		return errChannelNotFound
	}

	select {
	case <-c.done:
		c.mu.Unlock()

		return errStopped
	default:
		c.sends.Add(1)
		c.mu.Unlock()
	}

	defer c.sends.Done()

	select {
	case <-c.done:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, found := c.channels[output]
	c.mu.Unlock()

	if !found {
		return "", errChannelNotFound
	}

	data, open := <-channel
	if !open {
		return undefined, nil
	}

	return data, nil
}
