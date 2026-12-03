package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Unwrap exposes the underlying error.

	// Example: unwrap
	err := process.ErrExec{Err: fmt.Errorf("boom")}
	fmt.Println(err.Unwrap() != nil)
	// Output:
	// true
}
