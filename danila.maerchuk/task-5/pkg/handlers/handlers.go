package handlers

import (
	"context"
	"errors"
	"fmt"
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
			return fmt.Errorf("decorator context error: %w", ctx.Err())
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
				return fmt.Errorf("decorator output context error: %w", ctx.Err())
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
				return fmt.Errorf("separator context error: %w", ctx.Err())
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
			return fmt.Errorf("separator context error: %w", ctx.Err())
		case val, ok := <-input:
			if !ok {
				return nil
			}

			target := outputs[idx%len(outputs)]
			idx++

			select {
			case <-ctx.Done():
				return fmt.Errorf("separator output context error: %w", ctx.Err())
			case target <- val:
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		<-ctx.Done()

		return fmt.Errorf("multiplexer context error: %w", ctx.Err())
	}

	var waitGroup sync.WaitGroup

	errChan := make(chan error, len(inputs))

	for _, inputChan := range inputs {
		waitGroup.Add(1)

		go forwardInput(ctx, inputChan, output, errChan, &waitGroup)
	}

	doneChan := make(chan struct{})

	go func() {
		waitGroup.Wait()
		close(doneChan)
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("multiplexer context error: %w", ctx.Err())
	case err := <-errChan:
		return err
	case <-doneChan:
		return nil
	}
}

func forwardInput(
	ctx context.Context,
	inputChan chan string,
	outputChan chan string,
	errChan chan<- error,
	waitGroup *sync.WaitGroup,
) {
	defer waitGroup.Done()

	for {
		select {
		case <-ctx.Done():
			errChan <- fmt.Errorf("multiplexer reader context error: %w", ctx.Err())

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
				errChan <- fmt.Errorf("multiplexer writer context error: %w", ctx.Err())

				return
			case outputChan <- val:
			}
		}
	}
}
