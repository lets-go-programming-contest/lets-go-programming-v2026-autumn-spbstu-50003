package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	decoratedPrefix      = "decorated: "
	noDecoratorSubstring = "no decorator"
)

// ErrCannotDecorate is returned when input data contains the forbidden decorator marker.
var ErrCannotDecorate = errors.New("can't be decorated")

// PrefixDecoratorFunc prepends "decorated: " to incoming strings unless already prefixed.
// It fails with ErrCannotDecorate if a string contains "no decorator".
func PrefixDecoratorFunc(
	ctx context.Context,
	input, output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		var (
			raw  string
			open bool
		)

		select {
		case <-ctx.Done():
			return nil
		case raw, open = <-input:
		}

		if !open {
			return nil
		}

		if strings.Contains(raw, noDecoratorSubstring) {
			return ErrCannotDecorate
		}

		processed := raw
		if !strings.HasPrefix(processed, decoratedPrefix) {
			processed = decoratedPrefix + processed
		}

		select {
		case <-ctx.Done():
			return nil
		case output <- processed:
		}
	}
}
