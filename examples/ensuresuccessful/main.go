package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// EnsureSuccessful returns the execution error or an ExitError for a nonzero
	// status. It returns nil for success and does not change the Result.

	// Example: check a result
	result, err := process.Command("go", "version").Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.EnsureSuccessful() == nil)
	// Output:
	// true
}
