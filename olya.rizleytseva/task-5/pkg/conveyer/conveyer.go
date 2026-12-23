package conveyer

import (
	"context"
	"errors"
	"sync"
)

const emptyChanReply = "undefined"

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrAlreadyRunning  = errors.New("conveyer is already running")
	ErrConveyerStopped = errors.New("conveyer is stopped")
)

type stageJob func(ctx context.Context) error

type Conveyer struct {
	capacity      int
	lock          sync.RWMutex
	chans         map[string]chan string
	jobs          []stageJob
	started       bool
	doneCh        chan struct{}
	stopOnce      sync.Once
	activeSenders sync.WaitGroup
}

func New(size int) *Conveyer {
	return &Conveyer{
		capacity:      size,
		lock:          sync.RWMutex{},
		chans:         make(map[string]chan string),
		jobs:          make([]stageJob, 0),
		started:       false,
		doneCh:        make(chan struct{}),
		stopOnce:      sync.Once{},
		activeSenders: sync.WaitGroup{},
	}
}

func (c *Conveyer) ensureChan(chanID string) chan string {
	stream, exists := c.chans[chanID]
	if !exists {
		stream = make(chan string, c.capacity)
		c.chans[chanID] = stream
	}

	return stream
}

func (c *Conveyer) ensureChanList(chanIDs []string) []chan string {
	streams := make([]chan string, len(chanIDs))
	for index, chanID := range chanIDs {
		streams[index] = c.ensureChan(chanID)
	}

	return streams
}

func (c *Conveyer) RegisterDecorator(
	handlerFn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.lock.Lock()
	defer c.lock.Unlock()

	if c.started {
		return
	}

	src := c.ensureChan(input)
	dst := c.ensureChan(output)

	c.jobs = append(c.jobs, func(ctx context.Context) error {
		return handlerFn(ctx, src, dst)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.lock.Lock()
	defer c.lock.Unlock()

	if c.started {
		return
	}

	srcs := c.ensureChanList(inputs)
	dst := c.ensureChan(output)

	c.jobs = append(c.jobs, func(ctx context.Context) error {
		return handlerFn(ctx, srcs, dst)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.lock.Lock()
	defer c.lock.Unlock()

	if c.started {
		return
	}

	src := c.ensureChan(input)
	dsts := c.ensureChanList(outputs)

	c.jobs = append(c.jobs, func(ctx context.Context) error {
		return handlerFn(ctx, src, dsts)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.lock.Lock()
	if c.started {
		c.lock.Unlock()

		return ErrAlreadyRunning
	}

	c.started = true
	jobsCopy := make([]stageJob, len(c.jobs))
	copy(jobsCopy, c.jobs)
	c.lock.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		workersGroup sync.WaitGroup
		errOnce      sync.Once
		firstErr     error
	)

	for _, job := range jobsCopy {
		workersGroup.Add(1)

		go func(currentJob stageJob) {
			defer workersGroup.Done()

			if err := currentJob(runCtx); err != nil {
				errOnce.Do(func() {
					firstErr = err

					cancel()
				})
			}
		}(job)
	}

	<-runCtx.Done()
	c.stopConveyer()
	workersGroup.Wait()

	return firstErr
}

func (c *Conveyer) stopConveyer() {
	c.stopOnce.Do(func() {
		c.lock.Lock()
		close(c.doneCh)
		c.lock.Unlock()

		c.activeSenders.Wait()

		c.lock.Lock()
		for _, stream := range c.chans {
			close(stream)
		}
		c.lock.Unlock()
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.lock.RLock()

	stream, exists := c.chans[input]
	if !exists {
		c.lock.RUnlock()

		return ErrChanNotFound
	}

	select {
	case <-c.doneCh:
		c.lock.RUnlock()

		return ErrConveyerStopped
	default:
		c.activeSenders.Add(1)
	}
	c.lock.RUnlock()

	defer c.activeSenders.Done()

	select {
	case stream <- data:
		return nil
	case <-c.doneCh:
		return ErrConveyerStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.lock.RLock()
	stream, exists := c.chans[output]
	c.lock.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	item, isOpen := <-stream
	if !isOpen {
		return emptyChanReply, nil
	}

	return item, nil
}
