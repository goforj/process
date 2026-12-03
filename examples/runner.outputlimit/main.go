package main

import (
	"context"
	"errors"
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
	// OutputLimit returns a runner with a combined stdout and stderr budget per invocation.
	// Overflow stops the command, retains accepted output, and returns an OutputLimitError.
	// A nonpositive limit is unlimited.

	// Example: bound runner output
	_, err := process.OutputLimit(4).Run(context.Background(), "go", "version")
	var limit *process.OutputLimitError
	fmt.Println(errors.As(err, &limit))
	// Output:
	// true
	return nil
}
