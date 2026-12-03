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
	// Command constructs a new command without executing it.

	// Example: command
	cmd := process.Command("printf", "hello")
	out, err := cmd.Output()
	if err != nil {
		return err
	}
	fmt.Print(out)
	// Output:
	// hello
	return nil
}
