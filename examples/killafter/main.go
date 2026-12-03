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
	// KillAfter terminates the process after the given duration.

	// Example: kill after
	proc := process.Command("sleep", "10").Start()
	proc.KillAfter(100 * time.Millisecond)
	result, err := proc.Wait()
	if err != nil {
		return err
	}
	fmt.Println(result.ExitCode != 0)
	// Output:
	// true
	return nil
}
