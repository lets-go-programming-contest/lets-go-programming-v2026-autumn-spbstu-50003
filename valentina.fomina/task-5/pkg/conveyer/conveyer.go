package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type conveyerImpl struct {
	size      int
	mu        sync.RWMutex
	channels  map[string]chan string
	handlers  []func(ctx context.Context) error
	closeOnce sync.Once
}

func New(size int) *conveyerImpl {
	return &conveyerImpl{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *conveyerImpl) getOrCreateChan(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ch, ok := c.channels[name]; ok {
		return ch
	}

	ch := make(chan string, c.size)
	c.channels[name] = ch
	return ch
}

func (c *conveyerImpl) getChan(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	ch, ok := c.channels[name]
	return ch, ok
}

func (c *conveyerImpl) closeAllChannels() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		for _, ch := range c.channels {
			close(ch)
		}
	})
}

func (c *conveyerImpl) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inCh := c.getOrCreateChan(input)
	outCh := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
}

func (c *conveyerImpl) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inChans := make([]chan string, len(inputs))
	for i, name := range inputs {
		inChans[i] = c.getOrCreateChan(name)
	}
	outCh := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inChans, outCh)
	})
}

func (c *conveyerImpl) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inCh := c.getOrCreateChan(input)
	outChans := make([]chan string, len(outputs))
	for i, name := range outputs {
		outChans[i] = c.getOrCreateChan(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inCh, outChans)
	})
}

func (c *conveyerImpl) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	errCh := make(chan error, len(c.handlers))

	for _, handler := range c.handlers {
		wg.Add(1)
		go func(h func(context.Context) error) {
			defer wg.Done()
			if err := h(ctx); err != nil {
				select {
				case errCh <- err:
				default:
				}
				cancel()
			}
		}(handler)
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
			runErr = nil
		}
	case <-done:
		select {
		case err := <-errCh:
			runErr = err
		default:
		}
	}

	c.closeAllChannels()
	wg.Wait()

	return runErr
}

func (c *conveyerImpl) Send(input string, data string) error {
	ch, ok := c.getChan(input)
	if !ok {
		return ErrChanNotFound
	}

	ch <- data
	return nil
}

func (c *conveyerImpl) Recv(output string) (string, error) {
	ch, ok := c.getChan(output)
	if !ok {
		return "", ErrChanNotFound
	}

	val, open := <-ch
	if !open {
		return undefined, nil
	}

	return val, nil
}

