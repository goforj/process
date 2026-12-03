package main

import (
	"context"
	"fmt"
	"os"
	"strings"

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
	// Env returns a runner with one environment override.
	// Settings are local to the returned value; no global configuration is changed.

	// Example: configure env
	result, err := process.Env("GOTOOLCHAIN", "local").Run(context.Background(), "go", "env", "GOTOOLCHAIN")
	if err != nil {
		return err
	}
	fmt.Println(strings.TrimSpace(result.Stdout) == "local")
	// Output:
	// true
	return nil
}
