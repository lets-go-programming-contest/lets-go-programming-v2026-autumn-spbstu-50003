package conveyer

import (
	"context"
	"errors"
	"sync"

	"golang.org/x/sync/errgroup"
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
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		tasks:    make([]taskRunner, 0),
	}
}

func (c *Conveyer) getOrCreateChan(channelID string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ch, ok := c.channels[channelID]; ok {
		return ch
	}

	ch := make(chan string, c.size)
	c.channels[channelID] = ch

	return ch
}

func (c *Conveyer) RegisterDecorator(
	handlerFn func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	inputChan := c.getOrCreateChan(input)
	outputChan := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handlerFn(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFn func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inputChans := make([]chan string, len(inputs))

	for i, name := range inputs {
		inputChans[i] = c.getOrCreateChan(name)
	}

	outputChan := c.getOrCreateChan(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handlerFn(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFn func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	inputChan := c.getOrCreateChan(input)

	outputChans := make([]chan string, len(outputs))

	for i, name := range outputs {
		outputChans[i] = c.getOrCreateChan(name)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handlerFn(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()

	tasksCopy := make([]taskRunner, len(c.tasks))
	copy(tasksCopy, c.tasks)

	c.mu.RUnlock()

	group, groupCtx := errgroup.WithContext(runCtx)

	for _, task := range tasksCopy {
		currentTask := task

		group.Go(func() error {
			return currentTask(groupCtx)
		})
	}

	err := group.Wait()

	c.closeAllChannels()

	return err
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

	ch, ok := c.channels[input]
	closed := c.closed

	c.mu.RUnlock()

	if !ok || closed {
		return ErrChanNotFound
	}

	select {
	case ch <- data:
		return nil
	default:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()

	ch, ok := c.channels[output]

	c.mu.RUnlock()

	if !ok {
		return "", ErrChanNotFound
	}

	value, ok := <-ch

	if !ok {
		return UndefinedValue, nil
	}

	return value, nil
}
