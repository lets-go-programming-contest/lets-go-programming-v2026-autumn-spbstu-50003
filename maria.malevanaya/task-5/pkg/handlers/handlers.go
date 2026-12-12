package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decorationPrefix   = "decorated: "
	skipDecoratorToken = "no decorator"
	skipMuxToken       = "no multiplexer"
)

var ErrDecorationForbidden = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		val, ok := readChan(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(val, skipDecoratorToken) {
			return ErrDecorationForbidden
		}

		if !strings.HasPrefix(val, decorationPrefix) {
			val = decorationPrefix + val
		}

		if !writeChan(ctx, output, val) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	next := 0

	for {
		val, ok := readChan(ctx, input)
		if !ok {
			return nil
		}

		target := outputs[next%len(outputs)]
		next++

		if !writeChan(ctx, target, val) {
			return nil
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workerGroup sync.WaitGroup

	for _, inputCh := range inputs {
		workerGroup.Add(1)

		merge := mergeChan
		go func(ch chan string) {
			defer workerGroup.Done()
			merge(ctx, ch, output)
		}(inputCh)
	}

	workerGroup.Wait()

	return nil
}

func mergeChan(ctx context.Context, input, output chan string) {
	for {
		val, ok := readChan(ctx, input)
		if !ok {
			return
		}

		if strings.Contains(val, skipMuxToken) {
			continue
		}

		if !writeChan(ctx, output, val) {
			return
		}
	}
}

func readChan(ctx context.Context, input <-chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case val, ok := <-input:
		return val, ok
	}
}

func writeChan(ctx context.Context, output chan<- string, val string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- val:
		return true
	}
}
