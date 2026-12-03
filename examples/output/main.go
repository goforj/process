package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Output executes the command and returns stdout and any error.

	// Example: output
	out, err := process.Command("printf", "hello").Output()
	if err != nil {
		panic(err)
	}
	fmt.Print(out)
	// Output:
	// hello
}
