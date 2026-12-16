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

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case val, ok := <-input:
			if !ok {
				return nil
			}
			if strings.Contains(val, noDecoratorSubstring) {
				return errors.New("can't be decorated")
			}

			outVal := val
			if !strings.HasPrefix(outVal, decoratedPrefix) {
				outVal = decoratedPrefix + outVal
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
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
				return ctx.Err()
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
			return ctx.Err()
		case val, ok := <-input:
			if !ok {
				return nil
			}

			target := outputs[idx%len(outputs)]
			idx++

			select {
			case <-ctx.Done():
				return ctx.Err()
			case target <- val:
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		<-ctx.Done()
		return ctx.Err()
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(inputs))

	for _, ch := range inputs {
		wg.Add(1)
		go func(in chan string) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					errCh <- ctx.Err()
					return
				case val, ok := <-in:
					if !ok {
						return
					}
					if strings.Contains(val, noMuxSubstring) {
						continue
					}

					select {
					case <-ctx.Done():
						errCh <- ctx.Err()
						return
					case output <- val:
					}
				}
			}
		}(ch)
	}

	doneCh := make(chan struct{})
	go func() {
		wg.Wait()
		close(doneCh)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		return err
	case <-doneCh:
		return nil
	}
}
