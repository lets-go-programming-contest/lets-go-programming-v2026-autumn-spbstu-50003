package conveyer

import (
	"context"
	"errors"
	"sync"
)

const (
	undefinedResult = "undefined"
	errorBufferSize = 1
)

var (
	// ErrChanNotFound is returned when a channel identifier is not registered.
	ErrChanNotFound = errors.New("chan not found")
	// ErrAlreadyRunning is returned when Run is called more than once.
	ErrAlreadyRunning = errors.New("conveyer is already running")
	// ErrConveyerClosed is returned when sending data after shutdown has started.
	ErrConveyerClosed = errors.New("conveyer is closed")
)

type workerFunc func(ctx context.Context) error

// Conveyer coordinates concurrent string-processing stages connected by named channels.
type Conveyer struct {
	stateMu  sync.RWMutex
	closeMu  sync.RWMutex
	stopOnce sync.Once
	stopCh   chan struct{}
	chanSize int
	channels map[string]chan string
	tasks    []workerFunc
	running  bool
	closed   bool
}

// New creates a Conveyer whose internal channels have the given buffer capacity.
func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		stateMu:  sync.RWMutex{},
		closeMu:  sync.RWMutex{},
		stopOnce: sync.Once{},
		stopCh:   make(chan struct{}),
		chanSize: size,
		channels: make(map[string]chan string),
		tasks:    nil,
		running:  false,
		closed:   false,
	}
}

// Run launches all registered handlers in separate goroutines and blocks until
// ctx is canceled or any handler returns an error, then stops workers and closes all channels.
func (c *Conveyer) Run(ctx context.Context) error {
	tasks, err := c.start()
	if err != nil {
		return err
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, errorBufferSize)

	var workers sync.WaitGroup

	launchWorkers(runCtx, cancel, tasks, errCh, &workers)

	<-runCtx.Done()
	c.shutdown(&workers)

	select {
	case runErr := <-errCh:
		return runErr
	default:
		return nil
	}
}

// Send writes data to the channel identified by input.
func (c *Conveyer) Send(input, data string) error {
	channel, exists := c.lookupChannel(input)
	if !exists {
		return ErrChanNotFound
	}

	c.closeMu.RLock()
	defer c.closeMu.RUnlock()

	if c.closed {
		return ErrConveyerClosed
	}

	select {
	case <-c.stopCh:
		return ErrConveyerClosed
	case channel <- data:
		return nil
	}
}

// Recv reads the next value from the channel identified by output.
// If the channel is closed and drained, Recv returns "undefined" with a nil error.
func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.lookupChannel(output)
	if !exists {
		return "", ErrChanNotFound
	}

	value, ok := <-channel
	if !ok {
		return undefinedResult, nil
	}

	return value, nil
}

func (c *Conveyer) start() ([]workerFunc, error) {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()

	if c.running {
		return nil, ErrAlreadyRunning
	}

	c.running = true

	snapshot := make([]workerFunc, len(c.tasks))
	copy(snapshot, c.tasks)

	return snapshot, nil
}

func launchWorkers(
	ctx context.Context,
	cancel context.CancelFunc,
	tasks []workerFunc,
	errCh chan<- error,
	workers *sync.WaitGroup,
) {
	for _, task := range tasks {
		workers.Add(1)

		go func(runTask workerFunc) {
			defer workers.Done()

			if err := runTask(ctx); err != nil {
				select {
				case errCh <- err:
				default:
				}

				cancel()
			}
		}(task)
	}
}

func (c *Conveyer) shutdown(workers *sync.WaitGroup) {
	c.stopOnce.Do(func() {
		close(c.stopCh)
	})

	workers.Wait()

	c.closeMu.Lock()
	defer c.closeMu.Unlock()

	c.stateMu.Lock()
	defer c.stateMu.Unlock()

	if c.closed {
		return
	}

	c.closed = true

	for _, channel := range c.channels {
		close(channel)
	}
}
