package main

import (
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
	// PID returns the first pipeline stage's assigned process ID, or zero if no
	// stage started. The ID remains available after completion and can be reused by the OS.

	// Example: inspect a process ID
	proc := process.Command("go", "env", "GOOS").Start()
	if _, err := proc.Wait(); err != nil {
		return err
	}
	fmt.Println(proc.PID() > 0)
	// Output:
	// true
	return nil
}
