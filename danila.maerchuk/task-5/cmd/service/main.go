package main

import (
	"context"
	"time"

	"github.com/Winn-p/task-5/pkg/conveyer"
	"github.com/Winn-p/task-5/pkg/handlers"
)

const (
	defaultBufferSize = 16
	shutdownTimeout   = 2 * time.Second
)

func main() {
	conv := conveyer.New(defaultBufferSize)

	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"in-1", "in-2"}, "mux-out")
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "mux-out", "dec-out")
	conv.RegisterSeparator(handlers.SeparatorFunc, "dec-out", []string{"sep-1", "sep-2"})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errChan := make(chan error, 1)

	go func() {
		errChan <- conv.Run(ctx)
	}()

	_ = conv.Send("in-1", "first")
	_ = conv.Send("in-2", "second")
	_ = conv.Send("in-1", "skip no multiplexer item")
	_ = conv.Send("in-1", "third")

	_, _ = conv.Recv("sep-1")
	_, _ = conv.Recv("sep-2")
	_, _ = conv.Recv("sep-1")

	cancel()

	select {
	case <-errChan:
	case <-time.After(shutdownTimeout):
	}

	_, _ = conv.Recv("sep-1")
}
