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
	// Error reports the exit status without including potentially sensitive output.

	// Example: describe an exit status
	err := process.ExitError{Result: process.Result{ExitCode: 7}}
	fmt.Println(err.Error())
	// Output:
	// process: command exited with status 7
	return nil
}
