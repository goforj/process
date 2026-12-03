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
	// Run executes a command with default settings and the caller's context.
	// Arguments go directly to the executable. A nonzero exit remains result data.

	// Example: run a command
	result, err := process.Run(context.Background(), "go", "version")
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
