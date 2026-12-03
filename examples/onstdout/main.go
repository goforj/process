package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// OnStdout registers a line callback for stdout. The final unterminated line is
	// delivered after the process exits. Output callbacks and writers are serialized
	// across one pipeline.

	// Example: stdout lines
	if _, err := process.Command("printf", "hi\n").
		OnStdout(func(line string) { fmt.Println(line) }).
		Run(); err != nil {
		panic(err)
	}
	// Output:
	// hi
}
