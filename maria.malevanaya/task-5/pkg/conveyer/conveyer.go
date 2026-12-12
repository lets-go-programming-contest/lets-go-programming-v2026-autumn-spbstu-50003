package conveyer

import (
	"context"
	"errors"
	"sync"
)

const (
	UndefinedValue = "undefined"
)

var (
	ErrChannelNotFound = errors.New("chan not found")
	ErrStopped         = errors.New("conveyer stopped")
	ErrAlreadyStarted  = errors.New("conveyer already started")
)

type worker func(ctx context.Context) error

type Conveyer struct {
	mu       sync.RWMutex
	wg       sync.WaitGroup
	sendWg   sync.WaitGroup
	channels map[string]chan string
	workers  []worker
	stopCh   chan struct{}
	bufSize  int
	started  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		channels: make(map[string]chan string),
		stopCh:   make(chan struct{}),
		bufSize:  size,
		mu:       sync.RWMutex{},
		wg:       sync.WaitGroup{},
		sendWg:   sync.WaitGroup{},
		workers:  nil,
		started:  false,
	}
}

func (c *Conveyer) getOrCreateChannelLocked(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.bufSize)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inCh := c.getOrCreateChannelLocked(input)
	outCh := c.getOrCreateChannelLocked(output)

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

	if c.started {
		return
	}

	inChs := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChs = append(inChs, c.getOrCreateChannelLocked(name))
	}

	outCh := c.getOrCreateChannelLocked(output)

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

	if c.started {
		return
	}

	inCh := c.getOrCreateChannelLocked(input)

	outChs := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outChs = append(outChs, c.getOrCreateChannelLocked(name))
	}

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inCh, outChs)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()

		return ErrAlreadyStarted
	}

	c.started = true
	c.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer c.shutdown(cancel)

	errCh := make(chan error, 1)

	for _, worker := range c.workers {
		c.wg.Add(1)

		runWorker := worker
		go func() {
			defer c.wg.Done()

			if err := runWorker(ctx); err != nil {
				select {
				case errCh <- err:
				default:
				}

				cancel()
			}
		}()
	}

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return nil
	}
}

func (c *Conveyer) shutdown(cancel context.CancelFunc) {
	cancel()
	c.wg.Wait()

	c.mu.Lock()
	close(c.stopCh)
	c.mu.Unlock()

	c.sendWg.Wait()

	c.mu.Lock()
	for _, channel := range c.channels {
		close(channel)
	}
	c.mu.Unlock()
}

func (c *Conveyer) Send(input, data string) error {
	c.mu.RLock()

	channel, exists := c.channels[input]
	if !exists {
		c.mu.RUnlock()

		return ErrChannelNotFound
	}

	select {
	case <-c.stopCh:
		c.mu.RUnlock()

		return ErrStopped
	default:
	}

	c.mu.RUnlock()

	c.sendWg.Add(1)
	defer c.sendWg.Done()

	select {
	case <-c.stopCh:
		return ErrStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()

	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChannelNotFound
	}

	val, ok := <-channel
	if !ok {
		return UndefinedValue, nil
	}

	return val, nil
}
