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
	// Run executes at most the configured number of commands concurrently and waits
	// for every started command. Results follow input order; their Err fields retain
	// individual failures. The returned error joins InvocationError values in that
	// same order, retaining each input index and requested command.
	// Pending commands receive a cancellation result without invoking the executor.
	// Nonzero exits remain data unless the executor reports them as errors.

	// Example: inspect group results
	results, err := process.NewGroup(1).Run(context.Background(), process.Invocation{Name: "go", Args: []string{"version"}})
	if err != nil {
		return err
	}
	fmt.Println(results[0].OK())
	// Output:
	// true
	return nil
}
