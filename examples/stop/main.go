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
	// Stop requests portable shutdown, waits for grace, and then escalates to termination.
	// Unix uses SIGTERM; other platforms use immediate termination. ctx bounds this
	// call, including output collection. Cancellation also requests immediate termination.
	// If collection outlives ctx, the returned result carries the context error; Wait
	// can still collect the final result later. Caller-owned blocking readers and
	// writers remain the caller's responsibility. A completed process returns its existing result.

	// Example: stop and collect a process
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	child, err := process.WithProcessTree().Start(ctx, "go", "version")
	if err != nil {
		return err
	}
	if _, err := child.Stop(ctx, time.Second); err != nil {
		return err
	}
	fmt.Println("process stopped:", !child.Running())
	// Output:
	// process stopped: true
	return nil
}
