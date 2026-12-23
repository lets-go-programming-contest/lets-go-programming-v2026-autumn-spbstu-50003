package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/neBr3aD/task-5/pkg/conveyer"
	"github.com/neBr3aD/task-5/pkg/handlers"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	pipeline := conveyer.New(0)
	branches := []string{"left", "right"}

	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", branches)
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, branches, "output")

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- pipeline.Run(ctx)
	}()

	var err error

	for _, input := range []string{"первая строка", "decorated: вторая строка"} {
		err = pipeline.Send("input", input)
		if err != nil {
			break
		}

		var result string

		result, err = pipeline.Recv("output")
		if err != nil {
			break
		}

		if result == conveyer.Undefined {
			break
		}

		log.Print(result)
	}

	cancel()

	runErr := <-done

	if err != nil {
		return fmt.Errorf("process example: %w", err)
	}

	if runErr != nil && !errors.Is(runErr, context.Canceled) {
		return fmt.Errorf("run pipeline: %w", runErr)
	}

	return nil
}
