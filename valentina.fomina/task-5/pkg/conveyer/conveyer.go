package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const Undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type conveyer interface {
	RegisterDecorator(
		fn func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		fn func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		fn func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type ConveyerImpl struct {
	size      int
	mu        sync.RWMutex
	channels  map[string]chan string
	workers   []func(ctx context.Context) error
	closeOnce sync.Once
}

func New(size int) *ConveyerImpl {
	return &ConveyerImpl{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *ConveyerImpl) getOrCreateChan(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ch, exists := c.channels[name]; exists {
		return ch
	}

	ch := make(chan string, c.size)
	c.channels[name] = ch

	return ch
}

func (c *ConveyerImpl) closeAllChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		for _, ch := range c.channels {
			close(ch)
		}
	})
}

func (c *ConveyerImpl) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *ConveyerImpl) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inChs := make([]chan string, len(inputs))
	for i, name := range inputs {
		inChs[i] = c.getOrCreateChan(name)
	}

	outCh := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return fn(ctx, inChs, outCh)
	})
}

func (c *ConveyerImpl) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inCh := c.getOrCreateChan(input)
	outChs := make([]chan string, len(outputs))

	for i, name := range outputs {
		outChs[i] = c.getOrCreateChan(name)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.workers = append(c.workers, func(ctx context.Context) error {
		return fn(ctx, inCh, outChs)
	})
}

func (c *ConveyerImpl) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	workers := make([]func(ctx context.Context) error, len(c.workers))
	copy(workers, c.workers)
	c.mu.RUnlock()

	var wg sync.WaitGroup
	errCh := make(chan error, len(workers))

	for _, worker := range workers {
		wg.Add(1)

		go func(w func(ctx context.Context) error) {
			defer wg.Done()

			if err := w(ctx); err != nil {
				select {
				case errCh <- err:
				default:
				}

				cancel()
			}
		}(worker)
	}

	done := make(chan struct{})

	go func() {
		wg.Wait()
		close(done)
	}()

	var runErr error

	select {
	case <-ctx.Done():
		select {
		case err := <-errCh:
			runErr = err
		default:
			runErr = ctx.Err()
		}
	case err := <-errCh:
		runErr = err
	case <-done:
	}

	cancel()
	c.closeAllChannels()
	<-done

	if errors.Is(runErr, context.Canceled) {
		return nil
	}

	return runErr
}

func (c *ConveyerImpl) Send(input string, data string) error {
	c.mu.RLock()
	ch, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	ch <- data

	return nil
}

func (c *ConveyerImpl) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	val, ok := <-ch
	if !ok {
		return Undefined, nil
	}

	return val, nil
}
