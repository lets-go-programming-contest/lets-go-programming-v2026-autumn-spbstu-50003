package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const Undefined = "undefined"

const registrationAfterRun = "cannot register a handler after Run"

type Conveyer struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool

	sendMu   sync.RWMutex
	stopping chan struct{}
}

func New(size int) *Conveyer {

	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		stopping: make(chan struct{}),
	}
}

func (c *Conveyer) channel(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
}

func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.started {
		panic(registrationAfterRun)
	}
	in := c.channel(input)
	out := c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {

		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.started {
		panic(registrationAfterRun)
	}
	in := make([]chan string, len(inputs))
	for i, name := range inputs {
		in[i] = c.channel(name)
	}
	out := c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {

		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.started {
		panic(registrationAfterRun)
	}
	in := c.channel(input)
	out := make([]chan string, len(outputs))
	for i, name := range outputs {
		out[i] = c.channel(name)
	}
	c.handlers = append(c.handlers, func(ctx context.Context) error {

		return fn(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errors.New("conveyer already started")
	}
	c.started = true
	c.mu.Unlock()

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	var workers sync.WaitGroup
	for _, handler := range c.handlers {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if err := handler(ctx); err != nil {
				cancel(err)
			}
		}()
	}

	<-ctx.Done()
	close(c.stopping)
	workers.Wait()

	c.sendMu.Lock()
	for _, ch := range c.channels {
		close(ch)
	}
	c.sendMu.Unlock()

	return context.Cause(ctx)
}

func (c *Conveyer) lookup(name string) (chan string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	ch, ok := c.channels[name]
	if !ok {

		return nil, fmt.Errorf("chan not found: %q", name)
	}

	return ch, nil
}

func (c *Conveyer) Send(input, data string) error {
	ch, err := c.lookup(input)
	if err != nil {

		return err
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()
	select {
	case <-c.stopping:

		return errors.New("conveyer stopped")
	default:
	}

	select {
	case <-c.stopping:

		return errors.New("conveyer stopped")
	case ch <- data:

		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, err := c.lookup(output)
	if err != nil {

		return "", err
	}
	data, ok := <-ch
	if !ok {

		return Undefined, nil
	}

	return data, nil
}
