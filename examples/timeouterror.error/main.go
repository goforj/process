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
	// Error distinguishes inactivity from an elapsed total deadline.

	// Example: describe a timeout
	err := process.TimeoutError{Idle: true}
	fmt.Println(err.Error())
	// Output:
	// process: idle timeout exceeded
	return nil
}
