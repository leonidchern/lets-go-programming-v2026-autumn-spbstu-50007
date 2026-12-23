package main

import (
	"context"
	"fmt"

	"leonid.chernyshov/task-5/pkg/conveyer"
	"leonid.chernyshov/task-5/pkg/handlers"
)

const bufferSize = 3

func main() {
	c := conveyer.New(bufferSize)

	c.RegisterDecorator(handlers.PrefixDecorator, "input", "decorated")
	c.RegisterSeparator(handlers.Separator, "decorated", []string{"sep-1", "sep-2"})
	c.RegisterMultiplexer(handlers.Multiplexer, []string{"sep-1", "sep-2"}, "output")

	go func() {
		_ = c.Send("input", "hello world")
		_ = c.Send("input", "goodbye all")
	}()

	if err := c.Run(context.Background()); err != nil {
		fmt.Printf("conveyer error: %v\n", err)
	}

	if result, err := c.Recv("output"); err == nil {
		fmt.Printf("%s\n", result)
	}
}
