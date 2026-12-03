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
	// OnStderr registers a line callback for stderr. The final unterminated line is
	// delivered after the process exits. Output callbacks and writers are serialized
	// across one pipeline.

	// Example: stderr lines
	if _, err := process.Command("sh", "-c", "printf 'warning\\n' >&2").
		OnStderr(func(line string) { fmt.Println(line) }).Run(); err != nil {
		return err
	}
	// Output:
	// warning
	return nil
}
