package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// PipelineResults executes the command and returns per-stage results and the first
	// execution error. Non-zero exit codes remain data in their corresponding Result.

	// Example: pipeline results
	results, err := process.Command("printf", "go").Pipe("tr", "a-z", "A-Z").PipelineResults()
	if err != nil {
		panic(err)
	}
	fmt.Println(results[0].Stdout, results[1].Stdout)
	// Output:
	// go GO
}
