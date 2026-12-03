package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// OnStderr registers a line callback for stderr. The final unterminated line is
	// delivered after the process exits. Output callbacks and writers are serialized
	// across one pipeline.

	// Example: stderr lines
	if _, err := process.Command("sh", "-c", "printf 'warning\\n' >&2").
		OnStderr(func(line string) { fmt.Println(line) }).Run(); err != nil {
		panic(err)
	}
	// Output:
	// warning
}
