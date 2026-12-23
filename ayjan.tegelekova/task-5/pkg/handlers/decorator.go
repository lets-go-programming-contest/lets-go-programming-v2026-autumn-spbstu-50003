// Package handlers содержит готовые обработчики для конвейера.
package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	decoratorPrefix      = "decorated: "
	forbiddenByDecorator = "no decorator"
)

// ErrCannotDecorate возвращается, если строка содержит "no decorator".
var ErrCannotDecorate = errors.New("can't be decorated")

// PrefixDecoratorFunc добавляет к строке префикс "decorated: ",
// если его там ещё нет. Строки с "no decorator" приводят к ошибке.
func PrefixDecoratorFunc(
	ctx context.Context,
	input, output chan string,
) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case raw, open := <-input:
			if !open {
				return nil
			}

			if strings.Contains(raw, forbiddenByDecorator) {
				return ErrCannotDecorate
			}

			if !strings.HasPrefix(raw, decoratorPrefix) {
				raw = decoratorPrefix + raw
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- raw:
			}
		}
	}
}
