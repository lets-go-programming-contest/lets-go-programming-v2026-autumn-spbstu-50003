package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefinedValue = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type workerFunc func(ctx context.Context) error

type Conveyer struct {
	size     int
	channels map[string]chan string
	workers  []workerFunc
	mu       sync.RWMutex
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		workers:  make([]workerFunc, 0),
	}
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	if ch, exists := c.channels[name]; exists {
		return ch
	}

	ch := make(chan string, c.size)
	c.channels[name] = ch

	return ch
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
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
		return fn(ctx, inChs, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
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
		return fn(ctx, inCh, outChs)
	})
}

func (c *Conveyer) closeAllChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		for _, ch := range c.channels {
			close(ch)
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

	var wg sync.WaitGroup
	wg.Add(len(workers))

	for _, worker := range workers {
		go func(w workerFunc) {
			defer wg.Done()

			if err := w(runCtx); err != nil {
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
		wg.Wait()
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

	c.closeAllChannels()
	<-doneCh

	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	ch, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	ch <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	val, ok := <-ch
	if !ok {
		return undefinedValue, nil
	}

	return val, nil
}
