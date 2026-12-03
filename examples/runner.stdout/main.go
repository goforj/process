package main

import (
	"context"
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
	// Stdout returns a Runner that streams stdout to w as well as capturing it.
	// The caller owns w. A nil writer disables streaming.

	// Example: stdout with a runner
	var output strings.Builder
	result, err := process.NewRunner().Stdout(&output).Run(context.Background(), "printf", "ready")
	if err != nil {
		return err
	}
	fmt.Println(output.String(), result.Stdout)
	// Output:
	// ready ready
	return nil
}
