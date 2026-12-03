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
	// Wait waits for the command to complete and returns the result and any error.

	// Example: wait
	proc := process.Command("go", "version").Start()
	result, err := proc.Wait()
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
