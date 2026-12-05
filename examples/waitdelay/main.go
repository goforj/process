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
	// WaitDelay returns a runner with bounded output-pipe draining.
	// Settings are local to the returned value; no global configuration is changed.

	// Example: bound execution and output draining
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result, err := process.Timeout(5*time.Second).
		WithProcessTree().
		WaitDelay(250*time.Millisecond).
		OutputLimit(1<<20).
		CheckExit().
		Env("GOTOOLCHAIN", "local").
		Run(ctx, "go", "env", "GOTOOLCHAIN")
	if err != nil {
		return err
	}
	fmt.Print(result.Stdout)
	// Output:
	// local
	return nil
}
