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
	// Using returns a group using executor for every command. Use a Runner to share
	// settings or a scoped processtest.Fake in application tests.

	// Example: share group settings
	results, err := process.NewGroup(2).Using(process.Env("GOTOOLCHAIN", "local").Timeout(5*time.Second).CheckExit()).
		Run(context.Background(), process.Invocation{Name: "go", Args: []string{"env", "GOTOOLCHAIN"}})

	if err != nil {
		return err
	}
	fmt.Print(results[0].Stdout)
	// Output:
	// local
	return nil
}
