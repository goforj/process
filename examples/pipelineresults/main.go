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
	// PipelineResults executes the command and returns per-stage results and the first
	// execution error. Non-zero exit codes remain data in their corresponding Result.
	// With CheckExit, the returned error follows the selected pipeline exit policy
	// while the individual stage results remain unchanged.

	// Example: pipeline results
	results, err := process.Command("printf", "go").Pipe("tr", "a-z", "A-Z").PipelineResults()
	if err != nil {
		return err
	}
	fmt.Println(results[0].Stdout, results[1].Stdout)
	// Output:
	// go GO
	return nil
}
