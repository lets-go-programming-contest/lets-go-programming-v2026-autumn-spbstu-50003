package handlers

import "context"

// SeparatorFunc distributes incoming strings across outputs in round-robin order.
func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	outCount := len(outputs)
	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		var (
			item string
			open bool
		)

		select {
		case <-ctx.Done():
			return nil
		case item, open = <-input:
		}

		if !open {
			return nil
		}

		if outCount == 0 {
			continue
		}

		target := outputs[index]
		index = (index + 1) % outCount

		select {
		case <-ctx.Done():
			return nil
		case target <- item:
		}
	}
}
