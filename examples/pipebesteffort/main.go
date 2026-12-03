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
	// PipeBestEffort selects the last stage as the primary result while surfacing the
	// first execution error. Every stage is started concurrently.

	// Example: best effort
	res, err := process.Command("false").
		Pipe("printf", "ok").
		PipeBestEffort().
		Run()
	if err != nil {
		return err
	}
	fmt.Print(res.Stdout)
	// Output:
	// ok
	return nil
}
