package handlers

import (
	"context"
	"errors"
	"strings"
)

const decoration = "decorated: "

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		data, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(data, "no decorator") {
			return errCannotDecorate
		}

		if !strings.HasPrefix(data, decoration) {
			data = decoration + data
		}

		if !forward(ctx, output, data) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	next := 0

	for {
		data, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if len(outputs) == 0 {
			continue
		}

		if !forward(ctx, outputs[next], data) {
			return nil
		}

		next = (next + 1) % len(outputs)
	}
}

func receive(ctx context.Context, input <-chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case data, ok := <-input:
		return data, ok
	}
}

func forward(ctx context.Context, output chan<- string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}
