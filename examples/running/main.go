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
	// Running reports whether a started pipeline is still collecting its result.
	// It returns false for an unstarted handle and after Done closes.

	// Example: inspect completion
	proc := process.Command("go", "env", "GOOS").Start()
	if _, err := proc.Wait(); err != nil {
		return err
	}
	fmt.Println(proc.Running())
	// Output:
	// false
	return nil
}
