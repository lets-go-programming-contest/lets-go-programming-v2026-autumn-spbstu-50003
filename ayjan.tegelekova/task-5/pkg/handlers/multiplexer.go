package handlers

import (
	"context"
	"strings"
	"sync"
)

const forbiddenByMultiplexer = "no multiplexer"

// MultiplexerFunc собирает строки из всех входных каналов в выходной,
// отфильтровывая строки с "no multiplexer". Работает, пока открыт
// хотя бы один входной канал, либо пока не отменят контекст.
func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var readers sync.WaitGroup

	for _, inputChannel := range inputs {
		readers.Add(1)

		go func(source chan string) {
			defer readers.Done()

			pumpChannel(ctx, source, output)
		}(inputChannel)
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

		if strings.Contains(item, forbiddenByMultiplexer) {
			continue
		}

		select {
		case <-ctx.Done():
			return
		case destination <- item:
		}
	}
}
