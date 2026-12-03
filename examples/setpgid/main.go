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
	// Setpgid places the child in a new process group for group signals.

	// Example: setpgid
	out, err := process.Command("printf", "ok").Setpgid(true).Output()
	if err != nil {
		return err
	}
	fmt.Print(out)
	// Output:
	// ok
	return nil
}
