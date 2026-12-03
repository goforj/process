package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Error distinguishes inactivity from an elapsed total deadline.

	// Example: describe a timeout
	err := process.TimeoutError{Idle: true}
	fmt.Println(err.Error())
	// Output:
	// process: idle timeout exceeded
}
