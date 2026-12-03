package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// PipeStrict selects the first stage with an execution error or non-zero exit as
	// the primary result. Every stage is still started concurrently.

	// Example: strict
	res, err := process.Command("false").
		Pipe("printf", "ok").
		PipeStrict().
		Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(res.ExitCode != 0)
	// Output:
	// true
}
