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
	// Input returns a runner that supplies a fresh copy of input to each command.
	// Settings are local to the returned value; no global configuration is changed.

	// Example: provide input
	result, err := process.Input("request").Run(context.Background(), "cat")
	if err != nil {
		return err
	}
	fmt.Println(result.Stdout)
	// Output:
	// request
	return nil
}
