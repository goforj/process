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
	// CombinedOutput executes the command and returns stdout and stderr in observed
	// chunk order plus any execution error. Exact byte interleaving between the two
	// operating-system streams is inherently scheduler-dependent.

	// Example: combined output
	output, err := process.Command("sh", "-c", "printf warning >&2").CombinedOutput()
	if err != nil {
		return err
	}
	fmt.Println(output)
	// Output:
	// warning
	return nil
}
