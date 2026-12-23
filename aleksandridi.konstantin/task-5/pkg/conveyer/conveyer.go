package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const Undefined = "undefined"

const registrationAfterRun = "cannot register a handler after Run"

var (
	errAlreadyStarted  = errors.New("conveyer already started")
	errStopped         = errors.New("conveyer stopped")
	errChannelNotFound = errors.New("chan not found")
)

type Conveyer struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool

	sendMu   sync.RWMutex
	stopping chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.RWMutex{},
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		started:  false,
		sendMu:   sync.RWMutex{},
		stopping: make(chan struct{}),
	}
}

func (c *Conveyer) channel(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		panic(registrationAfterRun)
	}

	inputChannel := c.channel(input)
	outputChannel := c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		panic(registrationAfterRun)
	}

	inputChannels := make([]chan string, len(inputs))
	for i, name := range inputs {
		inputChannels[i] = c.channel(name)
	}

	outputChannel := c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		panic(registrationAfterRun)
	}

	inputChannel := c.channel(input)
	outputChannels := make([]chan string, len(outputs))

	for i, name := range outputs {
		outputChannels[i] = c.channel(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()

		return errAlreadyStarted
	}

	c.started = true
	c.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		workers    sync.WaitGroup
		firstError sync.Once
		handlerErr error
	)

	for _, handler := range c.handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := handler(ctx); err != nil {
				firstError.Do(func() {
					handlerErr = err

					cancel()
				})
			}
		}()
	}

	<-ctx.Done()
	close(c.stopping)
	workers.Wait()

	c.sendMu.Lock()

	for _, ch := range c.channels {
		close(ch)
	}

	c.sendMu.Unlock()

	return handlerErr
}

func (c *Conveyer) lookup(name string) (chan string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, ok := c.channels[name]
	if !ok {
		return nil, fmt.Errorf("%w: %q", errChannelNotFound, name)
	}

	return channel, nil
}

func (c *Conveyer) Send(input, data string) error {
	channel, err := c.lookup(input)
	if err != nil {
		return err
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.stopping:
		return errStopped
	default:
	}

	select {
	case <-c.stopping:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, err := c.lookup(output)
	if err != nil {
		return "", err
	}

	data, ok := <-channel
	if !ok {
		return Undefined, nil
	}

	return data, nil
}
