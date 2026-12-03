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
	// Arg appends arguments to the command.

	// Example: add args
	cmd := process.Command("printf").Arg("hello")
	out, err := cmd.Output()
	if err != nil {
		return err
	}
	fmt.Print(out)
	// Output:
	// hello
	return nil
}
