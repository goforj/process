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
	// String returns a human-readable representation of the command.

	// Example: string
	cmd := process.Command("echo", "hello world", "it's")
	fmt.Println(cmd.String())
	// Output:
	// echo "hello world" it's
	return nil
}
