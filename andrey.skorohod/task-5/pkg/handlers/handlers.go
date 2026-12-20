package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const (
	decoratorPrefix = "decorated: "
	noDecorator     = "no decorator"
	noMultiplexer   = "no multiplexer"
)

var (
	errCannotBeDecorated = errors.New("can't be decorated")
	errNoSeparatorOutput = errors.New("separator requires at least one output channel")
)

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil

		case value, received := <-input:
			if !received {
				return nil
			}

			if strings.Contains(value, noDecorator) {
				return fmt.Errorf("%w: %s", errCannotBeDecorated, value)
			}

			if !strings.HasPrefix(value, decoratorPrefix) {
				value = decoratorPrefix + value
			}

			select {
			case <-ctx.Done():
				return nil

			case output <- value:
			}
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return errNoSeparatorOutput
	}

	next := 0

	for {
		select {
		case <-ctx.Done():
			return nil

		case value, received := <-input:
			if !received {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil

			case outputs[next] <- value:
				next = (next + 1) % len(outputs)
			}
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	merged := make(chan string)
	readersDone := make(chan struct{})

	var waitGroup sync.WaitGroup

	startReaders(ctx, inputs, merged, &waitGroup)

	go func() {
		waitGroup.Wait()
		close(merged)
		close(readersDone)
	}()

	defer func() {
		<-readersDone
	}()

	forwardMergedValues(ctx, merged, output)

	return nil
}

func startReaders(
	ctx context.Context,
	inputs []chan string,
	merged chan string,
	waitGroup *sync.WaitGroup,
) {
	for _, inputChannel := range inputs {
		waitGroup.Add(1)

		go readInputChannel(ctx, inputChannel, merged, waitGroup)
	}
}

func readInputChannel(
	ctx context.Context,
	input chan string,
	merged chan string,
	waitGroup *sync.WaitGroup,
) {
	defer waitGroup.Done()

	for {
		select {
		case <-ctx.Done():
			return

		case value, received := <-input:
			if !received {
				return
			}

			select {
			case <-ctx.Done():
				return

			case merged <- value:
			}
		}
	}
}

func forwardMergedValues(
	ctx context.Context,
	merged chan string,
	output chan string,
) {
	for {
		select {
		case <-ctx.Done():
			return

		case value, received := <-merged:
			if !received {
				return
			}

			if strings.Contains(value, noMultiplexer) {
				continue
			}

			select {
			case <-ctx.Done():
				return

			case output <- value:
			}
		}
	}
}
