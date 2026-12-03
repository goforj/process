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
	// OutputTrimmed executes the command and returns trimmed stdout and any error.

	// Example: output trimmed
	out, err := process.Command("printf", "hello\n").OutputTrimmed()
	if err != nil {
		return err
	}
	fmt.Println(out)
	// Output:
	// hello
	return nil
}
