package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// OutputBytes executes the command and returns stdout bytes and any error.

	// Example: output bytes
	out, err := process.Command("printf", "hello").OutputBytes()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(out))
	// Output:
	// hello
}
