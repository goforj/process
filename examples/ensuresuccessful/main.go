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
	// EnsureSuccessful returns the execution error or an ExitError for a nonzero
	// status. It returns nil for success and does not change the Result.

	// Example: check a result
	result, err := process.Command("go", "version").Run()
	if err != nil {
		return err
	}
	fmt.Println(result.EnsureSuccessful() == nil)
	// Output:
	// true
	return nil
}
