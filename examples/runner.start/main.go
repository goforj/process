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
	// Start starts a fresh command and reports startup failures immediately.
	// The returned handle supports the existing Process lifecycle methods. Its Wait
	// result follows this Runner's timeout and CheckExit policies.

	// Example: start with a runner
	child, err := process.NewRunner().Start(context.Background(), "go", "version")
	if err != nil {
		return err
	}
	result, err := child.Wait()
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
