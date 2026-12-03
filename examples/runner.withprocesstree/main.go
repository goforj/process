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
	// WithProcessTree returns a Runner that includes descendants in cancellation
	// and termination. The native ownership and platform limits match Cmd.WithProcessTree.

	// Example: reuse descendant ownership
	runner := process.NewRunner().WithProcessTree().Timeout(5 * time.Second)
	result, err := runner.Run(context.Background(), "go", "version")
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
