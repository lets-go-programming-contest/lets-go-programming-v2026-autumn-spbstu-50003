package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefinedValue = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrConveyerClosed = errors.New("conveyer is closed")
)

type workerFunc func(ctx context.Context) error

type Conveyer struct {
	size      int
	channels  map[string]chan string
	workers   []workerFunc
	mu        sync.RWMutex
	closeOnce sync.Once
	closed    bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:      size,
		channels:  make(map[string]chan string),
		workers:   make([]workerFunc, 0),
		mu:        sync.RWMutex{},
		closeOnce: sync.Once{},
		closed:    false,
	}
}


func (c *Conveyer) getOrCreateChan(name string) chan string {
	if channel, exists := c.channels[name]; exists {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inChs := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChs = append(inChs, c.getOrCreateChan(name))
	}

	outCh := c.getOrCreateChan(output)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inChs, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChan(input)

	outChs := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outChs = append(outChs, c.getOrCreateChan(name))
	}

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inCh, outChs)
	})
}

func (c *Conveyer) closeAllChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		c.closed = true

		for _, channel := range c.channels {
			close(channel)
		}
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.RLock()
	workers := make([]workerFunc, len(c.workers))
	copy(workers, c.workers)
	c.mu.RUnlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(workers))

	var waitGroup sync.WaitGroup

	waitGroup.Add(len(workers))

	for _, worker := range workers {
		go func(workFn workerFunc) {
			defer waitGroup.Done()

			if err := workFn(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}

				cancel()
			}
		}(worker)
	}

	doneCh := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(doneCh)
	}()

	var runErr error

	select {
	case <-ctx.Done():
		cancel()
	case err := <-errCh:
		runErr = err

		cancel()
	case <-doneCh:
	}

	<-doneCh
	c.closeAllChannels()

	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return ErrConveyerClosed
	}

	channel, exists := c.channels[input]
	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	val, ok := <-channel
	if !ok {
		return undefinedValue, nil
	}

	return val, nil
}
