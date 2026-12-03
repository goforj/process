package main

import (
	"fmt"
	"os"

	"github.com/goforj/process"
)

// main reports failures after the workflow has released its resources.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run keeps deferred cleanup effective before main chooses an exit status.
func run() error {
	// OnStdout registers a line callback for stdout. The final unterminated line is
	// delivered after the process exits. Output callbacks and writers are serialized
	// across one pipeline.

	// Example: stdout lines
	if _, err := process.Command("printf", "hi\n").
		OnStdout(func(line string) { fmt.Println(line) }).
		Run(); err != nil {
		return err
	}
	// Output:
	// hi
	return nil
}
