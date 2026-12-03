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
	// Env returns a Runner with one environment override. An empty value sets an
	// empty variable; use UnsetEnv to remove a variable from the child environment.

	// Example: env with a runner
	result, err := process.NewRunner().Env("MODE", "production").Run(context.Background(), "env")
	if err != nil {
		return err
	}
	fmt.Println(strings.Contains(result.Stdout, "MODE=production"))
	// Output:
	// true
	return nil
}
