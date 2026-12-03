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
	// Stderr returns a Runner that streams stderr to w as well as capturing it.
	// The caller owns w. A nil writer disables streaming.

	// Example: stderr with a runner
	var output strings.Builder
	result, err := process.NewRunner().Stderr(&output).Run(context.Background(), "sh", "-c", "printf warning >&2")
	if err != nil {
		return err
	}
	fmt.Println(output.String(), result.Stderr)
	// Output:
	// warning warning
	return nil
}
