package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

const Undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type Conveyer struct {
	mutex    sync.Mutex
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	stopped  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		mutex:    sync.Mutex{},
		size:     size,
		channels: make(map[string]chan string),
		handlers: []func(ctx context.Context) error{},
		stopped:  false,
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	existing, exists := c.channels[name]

	if exists {
		return existing
	}

	created := make(chan string, c.size)
	c.channels[name] = created

	return created
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChannel := c.getOrCreate(input)
	outputChannel := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChannels := make([]chan string, 0, len(inputs))

	for _, inputName := range inputs {
		inputChannels = append(inputChannels, c.getOrCreate(inputName))
	}

	outputChannel := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChannel := c.getOrCreate(input)
	outputChannels := make([]chan string, 0, len(outputs))

	for _, outputName := range outputs {
		outputChannels = append(outputChannels, c.getOrCreate(outputName))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	runContext, cancel := context.WithCancel(ctx)
	defer cancel()

	waitGroup, runContext := errgroup.WithContext(runContext)

	for _, handler := range c.handlers {
		waitGroup.Go(func() error {
			return handler(runContext)
		})
	}

	runError := waitGroup.Wait()

	c.mutex.Lock()

	for _, channel := range c.channels {
		close(channel)
	}

	c.stopped = true

	c.mutex.Unlock()

	if runError != nil {
		return fmt.Errorf("conveyer run failed: %w", runError)
	}

	return nil
}

func (c *Conveyer) Send(input string, data string) error {
	c.mutex.Lock()

	channel, exists := c.channels[input]
	stopped := c.stopped

	c.mutex.Unlock()

	if !exists || stopped {
		return ErrChanNotFound
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mutex.Lock()

	channel, exists := c.channels[output]

	c.mutex.Unlock()

	if !exists {
		return "", ErrChanNotFound
	}

	value, open := <-channel

	if !open {
		return Undefined, nil
	}

	return value, nil
}
