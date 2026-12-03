package main

import (
	"context"
	"errors"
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
	// Unwrap makes timeouts recognizable through errors.Is with context.DeadlineExceeded.

	// Example: inspect a timeout cause
	err := process.TimeoutError{}
	fmt.Println(errors.Is(err.Unwrap(), context.DeadlineExceeded))
	// Output:
	// true
	return nil
}
