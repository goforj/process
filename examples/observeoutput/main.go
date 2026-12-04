package main

import (
	"context"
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
	// ObserveOutput creates fresh runner settings with bounded output observation.

	// Example: observe a background command
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	child, err := process.ObserveOutput(4096).Start(ctx, "go", "version")
	if err != nil {
		return err
	}
	if err := child.WaitForOutput(ctx, "go version"); err != nil {
		return err
	}
	if _, err := child.Wait(); err != nil {
		return err
	}
	fmt.Println("version observed")
	// Output:
	// version observed
	return nil
}
