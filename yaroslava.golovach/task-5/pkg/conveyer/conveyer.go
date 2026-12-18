package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefinedValue = "undefined"

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrConveyerStopped = errors.New("conveyer stopped")
	ErrAlreadyRunning  = errors.New("conveyer is already running")
)

type task func(ctx context.Context) error

type Conveyer struct {
	bufferSize int
	mutex      sync.Mutex
	pipes      map[string]chan string
	tasks      []task
	running    bool
	stopped    chan struct{}
	inFlight   sync.WaitGroup
}

func New(size int) *Conveyer {
	return &Conveyer{
		bufferSize: size,
		mutex:      sync.Mutex{},
		pipes:      make(map[string]chan string),
		tasks:      make([]task, 0),
		running:    false,
		stopped:    make(chan struct{}),
		inFlight:   sync.WaitGroup{},
	}
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.running {
		return
	}

	source := c.pipeLocked(input)
	target := c.pipeLocked(output)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, source, target)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.running {
		return
	}

	sources := c.pipesLocked(inputs)
	target := c.pipeLocked(output)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, sources, target)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.running {
		return
	}

	source := c.pipeLocked(input)
	targets := c.pipesLocked(outputs)

	c.tasks = append(c.tasks, func(ctx context.Context) error {
		return handler(ctx, source, targets)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	tasks, err := c.start()
	if err != nil {
		return err
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		workers  sync.WaitGroup
		failOnce sync.Once
		failure  error
	)

	for _, current := range tasks {
		workers.Add(1)

		go func(current task) {
			defer workers.Done()

			if taskErr := current(runCtx); taskErr != nil {
				failOnce.Do(func() {
					failure = taskErr

					cancel()
				})
			}
		}(current)
	}

	<-runCtx.Done()

	c.halt()
	workers.Wait()
	c.closePipes()

	return failure
}

func (c *Conveyer) Send(input string, data string) error {
	pipe, err := c.reserve(input)
	if err != nil {
		return err
	}

	defer c.inFlight.Done()

	select {
	case pipe <- data:
		return nil
	case <-c.stopped:
		return ErrConveyerStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	pipe, err := c.lookup(output)
	if err != nil {
		return "", err
	}

	value, open := <-pipe
	if !open {
		return undefinedValue, nil
	}

	return value, nil
}

func (c *Conveyer) start() ([]task, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.running {
		return nil, ErrAlreadyRunning
	}

	c.running = true

	snapshot := make([]task, len(c.tasks))
	copy(snapshot, c.tasks)

	return snapshot, nil
}

func (c *Conveyer) halt() {
	c.mutex.Lock()
	close(c.stopped)
	c.mutex.Unlock()

	c.inFlight.Wait()
}

func (c *Conveyer) closePipes() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, pipe := range c.pipes {
		close(pipe)
	}
}

func (c *Conveyer) lookup(name string) (chan string, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	pipe, found := c.pipes[name]
	if !found {
		return nil, ErrChanNotFound
	}

	return pipe, nil
}

func (c *Conveyer) reserve(name string) (chan string, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	pipe, found := c.pipes[name]
	if !found {
		return nil, ErrChanNotFound
	}

	select {
	case <-c.stopped:
		return nil, ErrConveyerStopped
	default:
		c.inFlight.Add(1)

		return pipe, nil
	}
}

func (c *Conveyer) pipeLocked(name string) chan string {
	pipe, found := c.pipes[name]
	if !found {
		pipe = make(chan string, c.bufferSize)
		c.pipes[name] = pipe
	}

	return pipe
}

func (c *Conveyer) pipesLocked(names []string) []chan string {
	result := make([]chan string, 0, len(names))

	for _, name := range names {
		result = append(result, c.pipeLocked(name))
	}

	return result
}
