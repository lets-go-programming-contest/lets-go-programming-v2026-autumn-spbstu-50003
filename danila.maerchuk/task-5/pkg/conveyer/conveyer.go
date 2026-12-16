package conveyer

import (
	"context"
	"errors"
	"sync"
)

const UndefinedValue = "undefined"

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

type taskRunner func(ctx context.Context) error

type Conveyer struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	tasks    []taskRunner
	closed   bool
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		tasks:    make([]taskRunner, 0),
	}
}

func (c *Conveyer) getOrCreateChan(id string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ch, exists := c.channels[id]; exists {
		return ch
	}
	ch := make(chan string, c.size)
	c.channels[id] = ch
	return ch
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inChs := make([]chan string, len(inputs))
	for i, id := range inputs {
		inChs[i] = c.getOrCreateChan(id)
	}
	outCh := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return fn(ctx, inChs, outCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inCh := c.getOrCreateChan(input)
	outChs := make([]chan string, len(outputs))
	for i, id := range outputs {
		outChs[i] = c.getOrCreateChan(id)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return fn(ctx, inCh, outChs)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	tasks := make([]taskRunner, len(c.tasks))
	copy(tasks, c.tasks)
	c.mu.RUnlock()

	errCh := make(chan error, len(tasks))
	var wg sync.WaitGroup

	for _, task := range tasks {
		wg.Add(1)
		go func(fn taskRunner) {
			defer wg.Done()
			if err := fn(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(task)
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
		runErr = ctx.Err()
	case err := <-errCh:
		runErr = err
		cancel()
	case <-doneCh:
	}

	<-doneCh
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
	for _, ch := range c.channels {
		close(ch)
	}
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	ch, exists := c.channels[input]
	closed := c.closed
	c.mu.RUnlock()

	if !exists {
		return ErrChanNotFound
	}
	if closed {
		return ErrChanNotFound
	}

	ch <- data
	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	val, ok := <-ch
	if !ok {
		return UndefinedValue, nil
	}
	return val, nil
}
