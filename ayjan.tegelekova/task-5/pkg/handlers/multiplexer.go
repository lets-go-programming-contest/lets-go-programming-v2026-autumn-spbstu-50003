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

	for _, in := range inputs {
		readers.Add(1)

		go func(source chan string) {
			defer readers.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case item, open := <-source:
					if !open {
						return
					}

					if strings.Contains(item, forbiddenByMultiplexer) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- item:
					}
				}
			}
		}(in)
	}

	readers.Wait()

	return nil
}
