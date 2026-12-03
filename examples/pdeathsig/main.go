package main

import (
	"fmt"
	"os"
	"syscall"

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
	// Pdeathsig signals the child when its creating OS thread exits on Linux.
	// It is a no-op on other platforms.

	// Example: pdeathsig
	out, err := process.Command("printf", "ok").Pdeathsig(syscall.SIGTERM).Output()
	if err != nil {
		return err
	}
	fmt.Print(out)
	// Output:
	// ok
	return nil
}
