package main

import (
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
	// WithSignal returns a copy with the supplied termination signal.
	// It allows executors and test fakes to construct signal outcomes without changing exit status.

	// Example: construct a signal outcome
	result := (process.Result{ExitCode: -1}).WithSignal(os.Kill)
	fmt.Println("terminated:", result.IsSignal(os.Kill))
	// Output:
	// terminated: true
	return nil
}
