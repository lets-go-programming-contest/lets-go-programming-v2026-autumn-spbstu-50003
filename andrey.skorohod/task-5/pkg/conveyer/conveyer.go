package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	errContextNil      = errors.New("context must not be nil")
	errAlreadyStarted  = errors.New("conveyer has already been started")
	errConveyerStopped = errors.New("conveyer stopped")
	errChannelNotFound = errors.New("chan not found")
)

type conveyer interface {
	RegisterDecorator(
		handler func(context.Context, chan string, chan string) error,
		input string,
		output string,
	)

	RegisterMultiplexer(
		handler func(context.Context, []chan string, chan string) error,
		inputs []string,
		output string,
	)

	RegisterSeparator(
		handler func(context.Context, chan string, []chan string) error,
		input string,
		outputs []string,
	)

	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type handlerFunc func(context.Context) error

type Conveyer struct {
	size       int
	mu         sync.RWMutex
	channels   map[string]chan string
	handlers   []handlerFunc
	runStarted bool
	sendMu     sync.RWMutex
	done       chan struct{}
}

var _ conveyer = (*Conveyer)(nil)

func New(size int) *Conveyer {
	if size < 0 {
		panic("channel buffer size cannot be negative")
	}

	return &Conveyer{
		size:       size,
		mu:         sync.RWMutex{},
		channels:   make(map[string]chan string),
		handlers:   make([]handlerFunc, 0),
		runStarted: false,
		sendMu:     sync.RWMutex{},
		done:       make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreateChannelLocked(name string) chan string {
	if channel, exists := c.channels[name]; exists {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.runStarted {
		panic("cannot register handlers after Run has started")
	}

	inputChannel := c.getOrCreateChannelLocked(input)
	outputChannel := c.getOrCreateChannelLocked(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.runStarted {
		panic("cannot register handlers after Run has started")
	}

	inputChannels := make([]chan string, len(inputs))

	for i, name := range inputs {
		inputChannels[i] = c.getOrCreateChannelLocked(name)
	}

	outputChannel := c.getOrCreateChannelLocked(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.runStarted {
		panic("cannot register handlers after Run has started")
	}

	inputChannel := c.getOrCreateChannelLocked(input)
	outputChannels := make([]chan string, len(outputs))

	for i, name := range outputs {
		outputChannels[i] = c.getOrCreateChannelLocked(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	if ctx == nil {
		return errContextNil
	}

	handlers, channels, err := c.prepareRun()
	if err != nil {
		return err
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errChannel := make(chan error, len(handlers))

	var waitGroup sync.WaitGroup

	startHandlers(runCtx, handlers, errChannel, &waitGroup)

	runError := waitForStop(ctx, errChannel)

	cancel()
	close(c.done)

	waitGroup.Wait()
	c.closeChannels(channels)

	return runError
}

func (c *Conveyer) prepareRun() ([]handlerFunc, []chan string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.runStarted {
		return nil, nil, errAlreadyStarted
	}

	c.runStarted = true

	handlers := append([]handlerFunc(nil), c.handlers...)
	channels := make([]chan string, 0, len(c.channels))

	for _, channel := range c.channels {
		channels = append(channels, channel)
	}

	return handlers, channels, nil
}

func startHandlers(
	ctx context.Context,
	handlers []handlerFunc,
	errChannel chan<- error,
	waitGroup *sync.WaitGroup,
) {
	for _, handler := range handlers {
		waitGroup.Add(1)

		go func(currentHandler handlerFunc) {
			defer waitGroup.Done()

			if err := currentHandler(ctx); err != nil {
				errChannel <- err
			}
		}(handler)
	}
}

func waitForStop(ctx context.Context, errChannel <-chan error) error {
	select {
	case <-ctx.Done():
		return nil

	case err := <-errChannel:
		return err
	}
}

func (c *Conveyer) closeChannels(channels []chan string) {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	for _, channel := range channels {
		close(channel)
	}
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()

	channel, exists := c.channels[input]

	c.mu.RUnlock()

	if !exists {
		return fmt.Errorf("%w: %s", errChannelNotFound, input)
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.done:
		return errConveyerStopped

	default:
	}

	select {
	case <-c.done:
		return errConveyerStopped

	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()

	channel, exists := c.channels[output]

	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", errChannelNotFound, output)
	}

	value, received := <-channel

	if !received {
		return "undefined", nil
	}

	return value, nil
}
