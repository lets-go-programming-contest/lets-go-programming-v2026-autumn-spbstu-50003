package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var (
	errCannotDecorate = errors.New("can't be decorated")
	errNoOutputs      = errors.New("separator has no output channels")
)

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	const prefix = "decorated: "

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return errCannotDecorate
			}

			if !strings.HasPrefix(data, prefix) {
				data = prefix + data
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- data:
			}
		}
	}

	return nil
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	next := 0

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[next] <- data:
			}

			next++

			if next == len(outputs) {
				next = 0
			}
		}
	}

	return nil
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	for _, input := range inputs {
		workers.Add(1)

		go func(inputChannel chan string) {
			defer workers.Done()

			for ctx.Err() == nil {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-inputChannel:
					if !ok {
						return
					}

					if strings.Contains(data, "no multiplexer") {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- data:
					}
				}
			}
		}(input)
	}

	workers.Wait()

	return nil
}
