package conveyer

import (
	"context"
	"errors"
	"sync"
)

const UndefinedValue = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type taskRunner func(ctx context.Context) error

type Conveyer struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	tasks    []taskRunner
	closed   bool
}

func New(size int) *Conveyer {
	normalizedSize := size
	if normalizedSize < 0 {
		normalizedSize = 0
	}

	return &Conveyer{
		mu:       sync.RWMutex{},
		size:     normalizedSize,
		channels: make(map[string]chan string),
		tasks:    make([]taskRunner, 0),
		closed:   false,
	}
}

func (c *Conveyer) getOrCreateChan(channelID string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if existing, exists := c.channels[channelID]; exists {
		return existing
	}

	created := make(chan string, c.size)
	c.channels[channelID] = created

	return created
}

func (c *Conveyer) RegisterDecorator(
	handlerFn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inChan := c.getOrCreateChan(input)
	outChan := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handlerFn(ctx, inChan, outChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inChans := make([]chan string, len(inputs))
	for idx, channelID := range inputs {
		inChans[idx] = c.getOrCreateChan(channelID)
	}

	outChan := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handlerFn(ctx, inChans, outChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inChan := c.getOrCreateChan(input)
	outChans := make([]chan string, len(outputs))

	for idx, channelID := range outputs {
		outChans[idx] = c.getOrCreateChan(channelID)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handlerFn(ctx, inChan, outChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	tasksCopy := make([]taskRunner, len(c.tasks))
	copy(tasksCopy, c.tasks)
	c.mu.RUnlock()

	errChan := make(chan error, len(tasksCopy))

	var waitGroup sync.WaitGroup

	for _, runner := range tasksCopy {
		waitGroup.Add(1)

		go func(currentTask taskRunner) {
			defer waitGroup.Done()

			if err := currentTask(runCtx); err != nil {
				select {
				case errChan <- err:
				default:
				}
			}
		}(runner)
	}

	doneChan := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(doneChan)
	}()

	var runErr error

	select {
	case <-ctx.Done():
		cancel()

		runErr = ctx.Err()
	case err := <-errChan:
		runErr = err

		cancel()
	case <-doneChan:
	}

	<-doneChan
	c.closeAllChannels()

	return runErr
}

func (c *Conveyer) closeAllChannels() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return
	}

	c.closed = true

	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	targetChan, exists := c.channels[input]
	isClosed := c.closed
	c.mu.RUnlock()

	if !exists || isClosed {
		return ErrChanNotFound
	}

	targetChan <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	sourceChan, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	val, ok := <-sourceChan
	if !ok {
		return UndefinedValue, nil
	}

	return val, nil
}
