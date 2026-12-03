package main

import (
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
	// GracefulShutdown sends a signal and escalates to kill after the timeout.

	// Example: graceful shutdown
	proc := process.Command("sleep", "10").Start()
	if err := proc.GracefulShutdown(os.Interrupt, time.Second); err != nil {
		return err
	}
	result, err := proc.Wait()
	if err != nil {
		return err
	}
	fmt.Println(result.ExitCode != 0)
	// Output:
	// true
	return nil
}
