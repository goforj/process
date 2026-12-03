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
	// WithContext binds the command to a context. A nil context is normalized to
	// context.Background when execution begins.

	// Example: with context
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	res, err := process.Command("go", "env", "GOOS").WithContext(ctx).Run()
	if err != nil {
		return err
	}
	fmt.Println(res.ExitCode == 0)
	// Output:
	// true
	return nil
}
