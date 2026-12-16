package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Winn-p/task-5/pkg/conveyer"
	"github.com/Winn-p/task-5/pkg/handlers"
)

func main() {
	conv := conveyer.New(16)

	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"in-1", "in-2"}, "mux-out")
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "mux-out", "dec-out")
	conv.RegisterSeparator(handlers.SeparatorFunc, "dec-out", []string{"sep-1", "sep-2"})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- conv.Run(ctx)
	}()

	_ = conv.Send("in-1", "first")
	_ = conv.Send("in-2", "second")
	_ = conv.Send("in-1", "skip no multiplexer item")
	_ = conv.Send("in-1", "third")

	v1, err := conv.Recv("sep-1")
	fmt.Println("sep-1:", v1, err)

	v2, err := conv.Recv("sep-2")
	fmt.Println("sep-2:", v2, err)

	v3, err := conv.Recv("sep-1")
	fmt.Println("sep-1:", v3, err)

	cancel()
	select {
	case err := <-errCh:
		fmt.Println("conveyer finished:", err)
	case <-time.After(2 * time.Second):
		fmt.Println("timeout waiting conveyer")
	}

	afterClose, err := conv.Recv("sep-1")
	fmt.Println("after close:", afterClose, err)
}
