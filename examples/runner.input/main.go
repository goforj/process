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
	// Input returns a Runner that supplies a fresh reader of input to each child.

	// Example: input with a runner
	result, err := process.NewRunner().Input("request").Run(context.Background(), "cat")
	if err != nil {
		return err
	}
	fmt.Println(result.Stdout)
	// Output:
	// request
	return nil
}
