package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratedTag        = "decorated: "
	skipDecoratorWord   = "no decorator"
	skipMultiplexerWord = "no multiplexer"
)

var ErrDecorationNotAllowed = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case text, isOpen := <-input:
			if !isOpen {
				return nil
			}

			if strings.Contains(text, skipDecoratorWord) {
				return ErrDecorationNotAllowed
			}

			if !strings.HasPrefix(text, decoratedTag) {
				text = decoratedTag + text
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- text:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	outIndex := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case text, isOpen := <-input:
			if !isOpen {
				return nil
			}

			chosenOut := outputs[outIndex%len(outputs)]
			outIndex++

			select {
			case <-ctx.Done():
				return nil
			case chosenOut <- text:
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readersGroup sync.WaitGroup

	for _, inStream := range inputs {
		readersGroup.Add(1)

		go func(src chan string) {
			defer readersGroup.Done()
			forwardStream(ctx, src, output)
		}(inStream)
	}

	readersGroup.Wait()

	return nil
}

func forwardStream(ctx context.Context, src <-chan string, dst chan<- string) {
	for {
		select {
		case <-ctx.Done():
			return
		case text, isOpen := <-src:
			if !isOpen {
				return
			}

			if strings.Contains(text, skipMultiplexerWord) {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case dst <- text:
			}
		}
	}
}
