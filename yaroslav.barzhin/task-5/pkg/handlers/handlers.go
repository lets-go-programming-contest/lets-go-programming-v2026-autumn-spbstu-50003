package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	prefix        = "decorated: "
	noDecorator   = "no decorator"
	noMultiplexer = "no multiplexer"
)

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		data, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(data, noDecorator) {
			return errCannotDecorate
		}

		if !strings.HasPrefix(data, prefix) {
			data = prefix + data
		}

		if !send(ctx, output, data) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	index := 0

	for {
		data, ok := receive(ctx, input)
		if !ok || !send(ctx, outputs[index], data) {
			return nil
		}

		index = (index + 1) % len(outputs)
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup
	for _, input := range inputs {
		readers.Add(1)

		go func() {
			defer readers.Done()
			forward(ctx, input, output)
		}()
	}

	readers.Wait()

	return nil
}

func forward(ctx context.Context, input, output chan string) {
	for {
		data, ok := receive(ctx, input)
		if !ok {
			return
		}

		if !strings.Contains(data, noMultiplexer) && !send(ctx, output, data) {
			return
		}
	}
}

func receive(ctx context.Context, input <-chan string) (string, bool) {
	if ctx.Err() != nil {
		return "", false
	}

	select {
	case <-ctx.Done():
		return "", false
	case data, open := <-input:
		return data, open
	}
}

func send(ctx context.Context, output chan<- string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}
