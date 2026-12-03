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
	// PipeStrict selects the first stage with an execution error or non-zero exit as
	// the primary result. Every stage is still started concurrently.

	// Example: strict
	res, err := process.Command("false").
		Pipe("printf", "ok").
		PipeStrict().
		Run()
	if err != nil {
		return err
	}
	fmt.Println(res.ExitCode != 0)
	// Output:
	// true
	return nil
}
