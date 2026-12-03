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
	// Run executes a fresh command using these settings. Arguments are passed
	// directly to the executable. A nil context is treated as context.Background.

	// Example: run with shared settings
	runner := process.NewRunner().Env("GOTOOLCHAIN", "local")
	result, err := runner.Run(context.Background(), "go", "version")
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
