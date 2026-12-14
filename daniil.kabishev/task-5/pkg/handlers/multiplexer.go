package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexerSubstring = "no multiplexer"

// MultiplexerFunc merges messages from all input channels into output,
// filtering out any string that contains "no multiplexer".
func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var readers sync.WaitGroup

	for _, inputCh := range inputs {
		if inputCh == nil {
			continue
		}

		readers.Add(1)

		go func(source <-chan string) {
			defer readers.Done()

			pumpChannel(ctx, source, output)
		}(inputCh)
	}

	readers.Wait()

	return nil
}

func pumpChannel(
	ctx context.Context,
	source <-chan string,
	destination chan<- string,
) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		var (
			item string
			open bool
		)

		select {
		case <-ctx.Done():
			return
		case item, open = <-source:
		}

		if !open {
			return
		}

		if strings.Contains(item, noMultiplexerSubstring) {
			continue
		}

		select {
		case <-ctx.Done():
			return
		case destination <- item:
		}
	}
}
