package main

import (
	"context"
	"fmt"
	"os"
	"time"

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
	// NewRunner returns reusable settings without starting a process.

	// Example: reusable runner
	runner := process.NewRunner().Env("GOTOOLCHAIN", "local").Timeout(5 * time.Second).CheckExit()
	result, err := runner.Run(context.Background(), "go", "env", "GOTOOLCHAIN")
	if err != nil {
		return err
	}
	fmt.Print(result.Stdout)
	// Output:
	// local
	return nil
}
