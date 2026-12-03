package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Error returns the wrapped error message when available.

	// Example: error string
	err := process.ErrExec{Err: fmt.Errorf("boom")}
	fmt.Println(err.Error())
	// Output:
	// boom
}
