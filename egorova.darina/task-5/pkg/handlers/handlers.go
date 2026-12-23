package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratedPrefix   = "decorated: "
	noDecoratorMark   = "no decorator"
	noMultiplexerMark = "no multiplexer"
)

// ErrCantBeDecorated возвращается PrefixDecoratorFunc,
// если входные данные содержат подстроку "no decorator".
var ErrCantBeDecorated = errors.New("can't be decorated")

// PrefixDecoratorFunc добавляет к данным префикс "decorated: ",
// если он ещё не был добавлен.
func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil // входной канал закрыт
			}
			if strings.Contains(data, noDecoratorMark) {
				return ErrCantBeDecorated
			}
			if !strings.HasPrefix(data, decoratedPrefix) {
				data = decoratedPrefix + data
			}
			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

// SeparatorFunc распределяет данные по выходным каналам по порядковому
// номеру получения: первое — в первый канал, второе — во второй и т.д.
func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	idx := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}
			select {
			case outputs[idx%len(outputs)] <- data:
				idx++
			case <-ctx.Done():
				return nil
			}
		}
	}
}

// MultiplexerFunc объединяет данные из всех входных каналов в один выходной,
// отфильтровывая данные с подстрокой "no multiplexer".
func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	merged := make(chan string)
	var wg sync.WaitGroup

	// Одна горутина на каждый вход: так select не нужен динамически,
	// а выход из всех горутин гарантируется закрытием каналов или контекстом.
	wg.Add(len(inputs))
	for _, in := range inputs {
		go func(in chan string) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-in:
					if !ok {
						return
					}
					select {
					case merged <- data:
					case <-ctx.Done():
						return
					}
				}
			}
		}(in)
	}
	go func() {
		wg.Wait()
		close(merged) // все входы закрыты — мерж-канал тоже закрыт
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-merged:
			if !ok {
				return nil // все входные каналы закрыты
			}
			if strings.Contains(data, noMultiplexerMark) {
				continue // фильтрация данных
			}
			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}
