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
	// WithTimeout sets a deadline measured from configuration time, shared by repeated executions.
	// Replacing a timeout retains the context previously supplied through WithContext as its parent.

	// Example: with timeout
	res, err := process.Command("go", "env", "GOOS").WithTimeout(2 * time.Second).Run()
	if err != nil {
		return err
	}
	fmt.Println(res.ExitCode == 0)
	// Output:
	// true
	return nil
}
