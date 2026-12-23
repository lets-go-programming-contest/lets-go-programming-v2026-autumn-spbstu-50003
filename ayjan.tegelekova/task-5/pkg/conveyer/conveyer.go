// Package conveyer реализует конвейер: именованные каналы,
// соединённые обработчиками, каждый из которых работает в своей горутине.
package conveyer

import (
	"context"
	"errors"
	"sync"
)

// Undefined — значение Recv для закрытого канала без данных.
const Undefined = "undefined"

// ErrChanNotFound — обращение к несуществующему каналу.
var ErrChanNotFound = errors.New("chan not found")

// ErrConveyerClosed — отправка в остановленный конвейер.
var ErrConveyerClosed = errors.New("conveyer is closed")

// ErrAlreadyStarted — повторный запуск Run.
var ErrAlreadyStarted = errors.New("conveyer is already started")

// worker — обёртка над зарегистрированным обработчиком.
type worker func(ctx context.Context) error

// Conveyer хранит именованные каналы и список обработчиков.
type Conveyer struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	workers  []worker
	started  bool

	stopOnce sync.Once
	stop     chan struct{}
}

// New создаёт конвейер; все его каналы будут иметь буфер размера size.
func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		mu:       sync.RWMutex{},
		size:     size,
		channels: make(map[string]chan string),
		workers:  nil,
		started:  false,
		stopOnce: sync.Once{},
		stop:     make(chan struct{}),
	}
}

// RegisterDecorator регистрирует обработчик «один вход — один выход».
func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input, output chan string) error,
	input, output string,
) {
	if handler == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputChannel := ensureChannel(c.channels, input, c.size)
	outputChannel := ensureChannel(c.channels, output, c.size)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

// RegisterMultiplexer регистрирует обработчик «много входов — один выход».
func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	if handler == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputChannels := ensureChannels(c.channels, inputs, c.size)
	outputChannel := ensureChannel(c.channels, output, c.size)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

// RegisterSeparator регистрирует обработчик «один вход — много выходов».
func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	if handler == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputChannel := ensureChannel(c.channels, input, c.size)
	outputChannels := ensureChannels(c.channels, outputs, c.size)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

// Run запускает все обработчики в отдельных горутинах и блокируется,
// пока не отменят контекст или один из обработчиков не вернёт ошибку.
// Затем останавливает всех и закрывает все каналы.
func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return ErrAlreadyStarted
	}

	c.started = true

	workerList := make([]worker, len(c.workers))
	copy(workerList, c.workers)
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	failed := make(chan error, 1)

	var waitGroup sync.WaitGroup

	for _, workerFn := range workerList {
		waitGroup.Add(1)

		go func(task worker) {
			defer waitGroup.Done()

			if err := task(runCtx); err != nil {
				select {
				case failed <- err:
				default:
				}

				cancel()
			}
		}(workerFn)
	}

	var runErr error

	select {
	case <-ctx.Done():
	case runErr = <-failed:
	}

	waitGroup.Wait()
	c.stopOnce.Do(func() { close(c.stop) })
	c.closeChannels()

	return runErr
}

// Send отправляет data в канал input.
func (c *Conveyer) Send(input, data string) error {
	c.mu.RLock()
	channel, ok := c.channels[input]
	c.mu.RUnlock()

	if !ok {
		return ErrChanNotFound
	}

	select {
	case <-c.stop:
		return ErrConveyerClosed
	case channel <- data:
		return nil
	}
}

// Recv читает значение из канала output. Если канал закрыт
// и данных в нём больше нет — возвращает Undefined без ошибки.
func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, ok := c.channels[output]
	c.mu.RUnlock()

	if !ok {
		return "", ErrChanNotFound
	}

	value, open := <-channel
	if !open {
		return Undefined, nil
	}

	return value, nil
}

func (c *Conveyer) closeChannels() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}
