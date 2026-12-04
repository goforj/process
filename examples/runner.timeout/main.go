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
	// Timeout returns a Runner with an execution deadline starting at each Run or Start call.
	// A nonpositive duration disables this limit. The caller's context still applies.
	// Use WaitDelay and WithProcessTree to bound inherited output-pipe lifetimes.

	// Example: timeout with a runner
	result, err := process.NewRunner().Timeout(5*time.Second).Run(context.Background(), "go", "version")
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
