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
	// Error describes the exceeded budget without including command output.

	// Example: identify an output limit
	err := &process.OutputLimitError{Limit: 4}
	fmt.Println(err.Error())
	// Output:
	// process: output exceeds 4 bytes
	return nil
}
