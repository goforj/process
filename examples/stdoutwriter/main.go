package main

import (
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// StdoutWriter sets a raw writer for stdout.
	//
	// When the writer is a terminal and no line callbacks or combined output are enabled,
	// process passes stdout through directly and does not buffer it for results.
	// Writer failures are returned as ErrExec after already received bytes are captured.

	// Example: stdout writer
	var out strings.Builder
	if _, err := process.Command("printf", "hello").
		StdoutWriter(&out).
		Run(); err != nil {
		panic(err)
	}
	fmt.Print(out.String())
	// Output:
	// hello
}
