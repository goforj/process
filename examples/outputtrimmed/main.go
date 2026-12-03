package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// OutputTrimmed executes the command and returns trimmed stdout and any error.

	// Example: output trimmed
	out, err := process.Command("printf", "hello\n").OutputTrimmed()
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output:
	// hello
}
