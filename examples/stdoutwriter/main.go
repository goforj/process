package main

import (
	"fmt"
	"os"
	"strings"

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
		return err
	}
	fmt.Print(out.String())
	// Output:
	// hello
	return nil
}
