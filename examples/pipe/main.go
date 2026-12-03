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
	// Pipe appends a new command to the pipeline. Pipelines run on all platforms.
	// Configuration called on the returned Cmd applies to the new stage; configure
	// the current stage before Pipe when it needs different environment, context, or I/O.

	// Example: pipe
	out, err := process.Command("printf", "go").
		Pipe("tr", "a-z", "A-Z").
		OutputTrimmed()
	if err != nil {
		return err
	}
	fmt.Println(out)
	// Output:
	// GO
	return nil
}
