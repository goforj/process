package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Error reports the exit status without including potentially sensitive output.

	// Example: describe an exit status
	err := process.ExitError{Result: process.Result{ExitCode: 7}}
	fmt.Println(err.Error())
	// Output:
	// process: command exited with status 7
}
