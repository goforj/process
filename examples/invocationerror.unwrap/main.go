package main

import (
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
	// Unwrap preserves errors.Is and errors.As for the execution failure.

	// Example: inspect an invocation cause
	cause := errors.New("input unavailable")
	failure := &process.InvocationError{Err: cause}
	fmt.Println(failure.Unwrap() == cause)
	// Output:
	// true
	return nil
}
