package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

// Conveyer — реализация интерфейса conveyer из задания.
type Conveyer struct {
	mu       sync.Mutex
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	stopped  bool
}

// New создаёт конвейер. size — ёмкость каждого создаваемого канала.
func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

// getOrCreate возвращает канал по имени, создавая его при необходимости.
// Вызывать только под lock.
func (c *Conveyer) getOrCreate(name string) chan string {
	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}
	return ch
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	in, out := c.getOrCreate(input), c.getOrCreate(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string, output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ins := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		ins = append(ins, c.getOrCreate(name))
	}
	out := c.getOrCreate(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string, outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	in := c.getOrCreate(input)
	outs := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outs = append(outs, c.getOrCreate(name))
	}
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}

// Run запускает все обработчики в горутинах и блокируется до остановки
// конвейера: по отмене контекста, по ошибке обработчика или когда все
// обработчики завершились сами (закрылись их входные каналы).
func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(c.handlers))
	var wg sync.WaitGroup

	for _, h := range c.handlers {
		wg.Add(1)
		go func(h func(ctx context.Context) error) {
			defer wg.Done()
			errCh <- h(ctx)
		}(h)
	}

	allDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(allDone)
	}()

	var runErr error
	select {
	case <-ctx.Done(): // штатная остановка по контексту
	case err := <-errCh: // обработчик вернул ошибку — останавливаем всё
		runErr = err
		cancel()
	case <-allDone: // все обработчики завершились сами
	}

	// Сначала дожидаемся выхода всех обработчиков — только потом закрываем
	// каналы, иначе работающий обработчик мог бы отправить в закрытый канал.
	cancel()
	wg.Wait()

	c.mu.Lock()
	for _, ch := range c.channels {
		close(ch)
	}
	c.stopped = true
	c.mu.Unlock()

	return runErr
}

// Send отправляет данные в канал input. Если канала нет или конвейер
// уже остановлен — ErrChanNotFound.
func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()
	ch, ok := c.channels[input]
	stopped := c.stopped
	c.mu.Unlock()

	if !ok || stopped {
		return ErrChanNotFound
	}
	ch <- data
	return nil
}

// Recv получает данные из канала output. Если канала нет — ErrChanNotFound.
// Если канал закрыт и пуст — Undefined.
func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	ch, ok := c.channels[output]
	c.mu.Unlock()

	if !ok {
		return "", ErrChanNotFound
	}
	v, open := <-ch
	if !open {
		return Undefined, nil
	}
	return v, nil
}
