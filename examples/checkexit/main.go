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
	// CheckExit returns a runner that reports nonzero exits as an ExitError.
	// Settings are local to the returned value; no global configuration is changed.

	// Example: configure checkexit
	result, err := process.CheckExit().Env("GOTOOLCHAIN", "local").Run(context.Background(), "go", "env", "GOTOOLCHAIN")
	if err != nil {
		return err
	}
	fmt.Print(result.Stdout)
	// Output:
	// local
	return nil
}
