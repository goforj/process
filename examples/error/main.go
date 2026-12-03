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
	// Error returns the wrapped error message when available.

	// Example: error string
	err := process.ErrExec{Err: fmt.Errorf("boom")}
	fmt.Println(err.Error())
	// Output:
	// boom
	return nil
}
