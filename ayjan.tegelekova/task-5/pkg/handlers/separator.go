package handlers

import "context"

// SeparatorFunc распределяет строки по выходным каналам по порядковому
// номеру: первое значение — в первый канал, второе — во второй и так по кругу.
func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	next := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case item, open := <-input:
			if !open {
				return nil
			}

			if len(outputs) == 0 {
				continue
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[next] <- item:
			}

			next = (next + 1) % len(outputs)
		}
	}
}
