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
	// Output executes the command and returns stdout and any error.

	// Example: output
	out, err := process.Command("printf", "hello").Output()
	if err != nil {
		return err
	}
	fmt.Print(out)
	// Output:
	// hello
	return nil
}
