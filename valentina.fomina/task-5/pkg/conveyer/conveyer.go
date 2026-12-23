package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const Undefined = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrConveyerClosed = errors.New("conveyer is closed")
)

type ConveyerImpl struct {
	size      int
	mu        sync.RWMutex
	channels  map[string]chan string
	workers   []func(ctx context.Context) error
	closeOnce sync.Once
	closed    chan struct{}
}

func New(size int) *ConveyerImpl {
	return &ConveyerImpl{
		size:      size,
		mu:        sync.RWMutex{},
		channels:  make(map[string]chan string),
		workers:   nil,
		closeOnce: sync.Once{},
		closed:    make(chan struct{}),
	}
}

func (c *ConveyerImpl) getOrCreateChan(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if channel, exists := c.channels[name]; exists {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *ConveyerImpl) closeAllChannels() {
	c.closeOnce.Do(func() {
		close(c.closed)

		c.mu.Lock()
		defer c.mu.Unlock()

		for _, channel := range c.channels {
			close(channel)
		}
	})
}

func (c *ConveyerImpl) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inChan := c.getOrCreateChan(input)
	outChan := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inChan, outChan)
	})
}

func (c *ConveyerImpl) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inChans := make([]chan string, len(inputs))
	for index, name := range inputs {
		inChans[index] = c.getOrCreateChan(name)
	}

	outChan := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inChans, outChan)
	})
}

func (c *ConveyerImpl) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inChan := c.getOrCreateChan(input)

	outChans := make([]chan string, len(outputs))
	for index, name := range outputs {
		outChans[index] = c.getOrCreateChan(name)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inChan, outChans)
	})
}

func (c *ConveyerImpl) Run(parentCtx context.Context) error {
	ctx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	c.mu.RLock()
	workers := make([]func(ctx context.Context) error, len(c.workers))
	copy(workers, c.workers)
	c.mu.RUnlock()

	var waitGroup sync.WaitGroup

	errChan := make(chan error, len(workers))

	for _, worker := range workers {
		waitGroup.Add(1)

		go func(workerFn func(ctx context.Context) error) {
			defer waitGroup.Done()

			if err := workerFn(ctx); err != nil {
				select {
				case errChan <- err:
				default:
				}

				cancel()
			}
		}(worker)
	}

	done := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(done)
	}()

	var workerErr error

	select {
	case <-parentCtx.Done():
	case err := <-errChan:
		workerErr = err
	case <-done:
	}

	cancel()
	<-done
	c.closeAllChannels()

	if workerErr != nil {
		return workerErr
	}

	select {
	case err := <-errChan:
		return err
	default:
		return nil
	}
}

func (c *ConveyerImpl) Send(input string, data string) error {
	c.mu.RLock()
	channel, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	select {
	case <-c.closed:
		return ErrConveyerClosed
	case channel <- data:
		return nil
	}
}

func (c *ConveyerImpl) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	val, ok := <-channel
	if !ok {
		return Undefined, nil
	}

	return val, nil
}
