package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/a-sik/task-5/pkg/conveyer"
	"github.com/a-sik/task-5/pkg/handlers"
)

const (
	channelBufferSize = 8
	expectedResults   = 4
)

var errOutputClosed = errors.New("output channel closed before all results were received")

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	pipeline := createPipeline()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runDone := make(chan error, 1)

	go func() {
		runDone <- pipeline.Run(ctx)
	}()

	data := []string{
		"first",
		"second",
		"no multiplexer: filtered",
		"decorated: third",
		"fourth",
	}

	if err := sendInputData(pipeline, data); err != nil {
		return stopPipeline(cancel, runDone, err)
	}

	if err := receiveOutputData(pipeline); err != nil {
		return stopPipeline(cancel, runDone, err)
	}

	return stopPipeline(cancel, runDone, nil)
}

func createPipeline() *conveyer.Conveyer {
	pipeline := conveyer.New(channelBufferSize)

	pipeline.RegisterDecorator(
		handlers.PrefixDecoratorFunc,
		"input",
		"decorated",
	)

	pipeline.RegisterSeparator(
		handlers.SeparatorFunc,
		"decorated",
		[]string{"left", "right"},
	)

	pipeline.RegisterMultiplexer(
		handlers.MultiplexerFunc,
		[]string{"left", "right"},
		"output",
	)

	return pipeline
}

func sendInputData(
	pipeline *conveyer.Conveyer,
	data []string,
) error {
	for _, value := range data {
		if err := pipeline.Send("input", value); err != nil {
			return fmt.Errorf("send input data: %w", err)
		}
	}

	return nil
}

func receiveOutputData(pipeline *conveyer.Conveyer) error {
	for range expectedResults {
		value, err := pipeline.Recv("output")
		if err != nil {
			return fmt.Errorf("receive output data: %w", err)
		}

		if value == "undefined" {
			return errOutputClosed
		}
	}

	return nil
}

func stopPipeline(
	cancel context.CancelFunc,
	runDone <-chan error,
	operationError error,
) error {
	cancel()

	runError := <-runDone

	if runError != nil && !errors.Is(runError, context.Canceled) {
		return runError
	}

	return operationError
}
