package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const (
	decoratedPrefix   = "decorated: "
	noDecoratorSubstr = "no decorator"
	noMultiplexerSub  = "no multiplexer"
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

			if strings.Contains(val, noDecoratorSubstr) {
				return fmt.Errorf("%w: %s", ErrCantBeDecorated, val)
			}

			if !strings.HasPrefix(val, decoratedPrefix) {
				val = decoratedPrefix + val
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- val:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	idx := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case val, ok := <-input:
			if !ok {
				return nil
			}

			if len(outputs) == 0 {
				continue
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
	var wg sync.WaitGroup
	wg.Add(len(inputs))

	for _, inCh := range inputs {
		go func(ch chan string) {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case val, ok := <-ch:
					if !ok {
						return
					}

					if strings.Contains(val, noMultiplexerSub) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- val:
					}
				}
			}
		}(inCh)
	}

	wg.Wait()

	return nil
}
