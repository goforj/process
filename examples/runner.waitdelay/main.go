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
	// WaitDelay returns a Runner that bounds output-pipe draining after the child
	// exits or its context is canceled. A nonpositive duration leaves draining
	// unlimited. This does not interrupt a caller-owned writer blocked in Write.

	// Example: waitdelay with a runner
	result, err := process.NewRunner().Timeout(5*time.Second).WaitDelay(time.Second).
		Run(context.Background(), "go", "version")
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
