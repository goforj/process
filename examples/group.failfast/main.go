package main

import (
	"context"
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
	// FailFast returns a group that cancels running commands and skips pending
	// commands after the first execution error. Use CheckExit on the injected runner
	// when a nonzero exit should trigger cancellation. The default collects all results.

	// Example: stop a failing group
	results, err := process.NewGroup(2).Using(process.CheckExit()).FailFast().
		Run(context.Background(), process.Invocation{Name: "go", Args: []string{"version"}})

	if err != nil {
		return err
	}
	fmt.Println(results[0].OK())
	// Output:
	// true
	return nil
}
