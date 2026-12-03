package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Unwrap makes timeouts recognizable through errors.Is with context.DeadlineExceeded.

	// Example: inspect a timeout cause
	err := process.TimeoutError{}
	fmt.Println(errors.Is(err.Unwrap(), context.DeadlineExceeded))
	// Output:
	// true
}
