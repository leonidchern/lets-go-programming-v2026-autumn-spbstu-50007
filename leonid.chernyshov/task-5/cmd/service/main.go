package main

import (
	"context"
	"fmt"

	"leonid.chernyshov/task-5/pkg/handlers"
	"leonid.chernyshov/task-5/pkg/pipeline"
)

func main() {
	p := pipeline.New(3)

	p.RegisterDecorator(handlers.PrefixDecorator, "input", "decorated")
	p.RegisterSeparator(handlers.Separator, "decorated", []string{"sep-1", "sep-2"})
	p.RegisterMultiplexer(handlers.Multiplexer, []string{"sep-1", "sep-2"}, "output")

	go func() {
		_ = p.Send("input", "hello world")
		_ = p.Send("input", "goodbye all")
	}()

	if err := p.Run(context.Background()); err != nil {
		fmt.Println("pipeline error:", err)
	}

	if result, err := p.Recv("output"); err == nil {
		fmt.Println(result)
	}
}
