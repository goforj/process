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
	// Setsid starts the child in a new session, detaching it from the terminal.

	// Example: setsid
	out, err := process.Command("printf", "ok").Setsid(true).Output()
	if err != nil {
		return err
	}
	fmt.Print(out)
	// Output:
	// ok
	return nil
}
