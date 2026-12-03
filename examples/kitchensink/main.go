package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/goforj/process"
)

// main converts incoming lines through an explicit pipeline with a shared deadline.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run keeps deferred cleanup effective before main chooses an exit status.
func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result, err := process.Command("printf", "hello\nworld\n").WithContext(ctx).
		Pipe("tr", "a-z", "A-Z").WithContext(ctx).Run()
	if err != nil {
		return err
	}
	if err := result.EnsureSuccessful(); err != nil {
		return err
	}
	fmt.Print(result.Stdout)
	// Output:
	// HELLO
	// WORLD
	return nil
}
