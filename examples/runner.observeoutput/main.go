package main

import (
	"context"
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
	// ObserveOutput returns a runner that retains at most bytes for background observers.
	// Result capture is independent. Nonpositive values disable observation. Slow readers
	// receive ErrOutputLost; they never block the process or silently miss output.

	// Example: share output observation settings
	child, err := process.NewRunner().ObserveOutput(4096).Start(context.Background(), "go", "version")
	if err != nil {
		return err
	}
	if err := child.WaitForOutput(context.Background(), "go version"); err != nil {
		return err
	}
	_, err = child.Wait()
	if err != nil {
		return err
	}
	fmt.Println("version observed")
	// Output:
	// version observed
	return nil
}
