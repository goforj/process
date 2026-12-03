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
	// Starter adapts these settings to the consumer-facing background contract.
	// Runner.Start keeps returning *Process for callers that need native controls.

	// Example: inject a background starter
	starter := process.Timeout(5 * time.Second).Starter()
	child, err := starter.Start(context.Background(), "go", "version")
	if err != nil {
		return err
	}
	result, err := child.Wait()
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
