package main

import (
	"fmt"
	"os"
	"strings"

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
	// StdinReader borrows an io.Reader without taking ownership of closing it.
	// A blocked Read needs cancellation or closure controlled by the reader's owner.
	// Execution deadlines and WaitDelay cannot interrupt arbitrary reader code.

	// Example: stdin reader
	out, err := process.Command("cat").
		StdinReader(strings.NewReader("hi")).
		Output()
	if err != nil {
		return err
	}
	fmt.Println(out)
	// Output:
	// hi
	return nil
}
