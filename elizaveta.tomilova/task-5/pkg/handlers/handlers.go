package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	prefix                = "decorated: "
	noDecorator           = "no decorator"
	noMultiplexer         = "no multiplexer"
	cannotDecorateMessage = "data can't be decorated"
)

var errCannotDecorate = errors.New(cannotDecorateMessage)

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
	var workers sync.WaitGroup

	for _, input := range inputs {
		workers.Add(1)

		go func() {
			defer workers.Done()

			forward(ctx, input, output)
		}()
	}

	workers.Wait()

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
	select {
	case <-ctx.Done():
		return "", false
	case data, ok := <-input:
		return data, ok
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
