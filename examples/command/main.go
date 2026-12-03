package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Command constructs a new command without executing it.

	// Example: command
	cmd := process.Command("printf", "hello")
	out, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Print(out)
	// Output:
	// hello
}
