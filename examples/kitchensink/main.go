package main

import (
	"context"
	"fmt"
	"time"

	"github.com/goforj/process"
)

// main converts incoming lines through an explicit pipeline with a shared deadline.
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result, err := process.Command("printf", "hello\nworld\n").WithContext(ctx).
		Pipe("tr", "a-z", "A-Z").WithContext(ctx).Run()
	if err != nil {
		panic(err)
	}
	if err := result.EnsureSuccessful(); err != nil {
		panic(err)
	}
	fmt.Print(result.Stdout)
	// Output:
	// HELLO
	// WORLD
}
