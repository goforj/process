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
	// Error identifies the command without including potentially sensitive arguments.

	// Example: identify a failed invocation
	failure := &process.InvocationError{Index: 1, Command: process.Invocation{Name: "importer"}, Err: errors.New("input unavailable")}
	fmt.Println(failure.Error())
	// Output:
	// process: command 1 (importer): input unavailable
	return nil
}
