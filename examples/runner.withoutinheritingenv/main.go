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
	// WithoutInheritingEnv returns a Runner that starts with an empty environment.
	// Explicit Env settings are retained. Executable lookup still uses the parent's
	// PATH, as with os/exec; use an absolute program path to control lookup.

	// Example: withoutinheritingenv with a runner
	result, err := process.NewRunner().WithoutInheritingEnv().Env("MODE", "test").
		Run(context.Background(), "env")
	if err != nil {
		return err
	}
	fmt.Println(strings.TrimSpace(result.Stdout))
	// Output:
	// MODE=test
	return nil
}
