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
	// Interrupt sends an interrupt signal to the process.

	// Example: interrupt
	proc := process.Command("sleep", "10").Start()
	if err := proc.Interrupt(); err != nil {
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
