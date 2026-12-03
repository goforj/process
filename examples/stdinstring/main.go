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
	// StdinString sets stdin from a string.

	// Example: stdin string
	out, err := process.Command("cat").
		StdinString("hi").
		Output()
	if err != nil {
		return err
	}
	fmt.Println(out)
	// Output:
	// hi
	return nil
}
