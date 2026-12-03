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
	// UnsetEnv returns a Runner that removes key from each child's environment.

	// Example: unsetenv with a runner
	result, err := process.NewRunner().Env("EXAMPLE_TOKEN", "test").UnsetEnv("EXAMPLE_TOKEN").
		Run(context.Background(), "env")
	if err != nil {
		return err
	}
	fmt.Println(strings.Contains(result.Stdout, "EXAMPLE_TOKEN="))
	// Output:
	// false
	return nil
}
