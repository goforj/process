package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Arg appends arguments to the command.

	// Example: add args
	cmd := process.Command("printf").Arg("hello")
	out, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Print(out)
	// Output:
	// hello
}
