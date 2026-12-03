package main

import (
	"context"
	"fmt"
	"os"

	"github.com/goforj/process"
)

// main reports failures after the workflow has released its resources.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run keeps deferred cleanup effective before main chooses an exit status.
func run() error {
	// NewGroup returns a group using default process settings. Concurrency must be
	// positive; Run reports an invalid value before starting any commands.

	// Example: run bounded commands
	results, err := process.NewGroup(2).Run(context.Background(),
		process.Invocation{Name: "go", Args: []string{"version"}},
		process.Invocation{Name: "go", Args: []string{"env", "GOOS"}},
	)
	if err != nil {
		return err
	}
	fmt.Println(len(results), results[0].OK(), results[1].OK())
	// Output:
	// 2 true true
	return nil
}
