package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratedPrefix     = "decorated: "
	markerNoDecorator   = "no decorator"
	markerNoMultiplexer = "no multiplexer"
)

var ErrDecorationForbidden = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		value, alive := takeNext(ctx, input)
		if !alive {
			return nil
		}

		if strings.Contains(value, markerNoDecorator) {
			return ErrDecorationForbidden
		}

		if !strings.HasPrefix(value, decoratedPrefix) {
			value = decoratedPrefix + value
		}

		if !putNext(ctx, output, value) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	for turn := 0; ; turn++ {
		value, alive := takeNext(ctx, input)
		if !alive {
			return nil
		}

		target := outputs[turn%len(outputs)]

		if !putNext(ctx, target, value) {
			return nil
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup

	readers.Add(len(inputs))

	for _, source := range inputs {
		go func(source chan string) {
			defer readers.Done()

			relayFiltered(ctx, source, output)
		}(source)
	}

	readers.Wait()

	return nil
}

func relayFiltered(ctx context.Context, source chan string, target chan string) {
	for {
		value, alive := takeNext(ctx, source)
		if !alive {
			return
		}

		if strings.Contains(value, markerNoMultiplexer) {
			continue
		}

		if !putNext(ctx, target, value) {
			return
		}
	}
}

func takeNext(ctx context.Context, source <-chan string) (string, bool) {
	if ctx.Err() != nil {
		return "", false
	}

	select {
	case <-ctx.Done():
		return "", false
	case value, open := <-source:
		return value, open
	}
}

func putNext(ctx context.Context, target chan<- string, value string) bool {
	select {
	case <-ctx.Done():
		return false
	case target <- value:
		return true
	}
}
