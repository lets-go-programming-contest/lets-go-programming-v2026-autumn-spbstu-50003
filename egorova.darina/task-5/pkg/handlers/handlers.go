package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratedPrefix   = "decorated: "
	noDecoratorMark   = "no decorator"
	noMultiplexerMark = "no multiplexer"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, noDecoratorMark) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(data, decoratedPrefix) {
				data = decoratedPrefix + data
			}

			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case outputs[index%len(outputs)] <- data:
				index++
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	merged := mergeChannels(ctx, inputs)

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-merged:
			if !ok {
				return nil
			}

			if strings.Contains(data, noMultiplexerMark) {
				continue
			}

			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func mergeChannels(ctx context.Context, inputs []chan string) <-chan string {
	merged := make(chan string)
	waitGroup := sync.WaitGroup{}

	waitGroup.Add(len(inputs))

	for _, input := range inputs {
		go forwardChannel(ctx, input, merged, &waitGroup)
	}

	go func() {
		waitGroup.Wait()

		close(merged)
	}()

	return merged
}

func forwardChannel(ctx context.Context, input chan string, merged chan string, waitGroup *sync.WaitGroup) {
	defer waitGroup.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-input:
			if !ok {
				return
			}

			select {
			case merged <- data:
			case <-ctx.Done():
				return
			}
		}
	}
}
