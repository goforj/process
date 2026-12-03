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
	// WithPTY attaches stdout/stderr to a pseudo-terminal.
	//
	// When enabled, stdout and stderr are merged into a single stream. OnStdout and
	// OnStderr both receive the same lines, and Result.Stderr remains empty.
	// Platforms without PTY support return an error when the command runs.

	// Example: with pty
	if _, err := process.Command("printf", "hi").
		WithPTY().
		OnStdout(func(line string) { fmt.Println(line) }).
		Run(); err != nil {
		return err
	}
	// Output:
	// hi
	return nil
}
