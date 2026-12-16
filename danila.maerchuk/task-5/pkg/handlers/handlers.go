package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratedPrefix      = "decorated: "
	noDecoratorSubstring = "no decorator"
	noMuxSubstring       = "no multiplexer"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case val, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(val, noDecoratorSubstring) {
				return ErrCantBeDecorated
			}

			outVal := val
			if !strings.HasPrefix(outVal, decoratedPrefix) {
				outVal = decoratedPrefix + outVal
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- outVal:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		for {
			select {
			case <-ctx.Done():
				return nil
			case _, ok := <-input:
				if !ok {
					return nil
				}
			}
		}
	}

	idx := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case val, ok := <-input:
			if !ok {
				return nil
			}

			target := outputs[idx%len(outputs)]
			idx++

			select {
			case <-ctx.Done():
				return nil
			case target <- val:
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		<-ctx.Done()

		return nil
	}

	var waitGroup sync.WaitGroup

	for _, inputChan := range inputs {
		waitGroup.Add(1)

		go forwardInput(ctx, inputChan, output, &waitGroup)
	}

	doneChan := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(doneChan)
	}()

	select {
	case <-ctx.Done():
		return nil
	case <-doneChan:
		return nil
	}
}

func forwardInput(
	ctx context.Context,
	inputChan chan string,
	outputChan chan string,
	waitGroup *sync.WaitGroup,
) {
	defer waitGroup.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case val, ok := <-inputChan:
			if !ok {
				return
			}

			if strings.Contains(val, noMuxSubstring) {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case outputChan <- val:
			}
		}
	}
}
