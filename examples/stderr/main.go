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
	// Stderr returns a runner that streams standard error to w while capturing it.
	// Settings are local to the returned value; no global configuration is changed.

	// Example: configure stderr
	var output strings.Builder
	// An invalid flag makes the Go tool write to stderr.
	result, err := process.Stderr(&output).Run(context.Background(), "go", "version", "-invalid-flag")
	if err != nil {
		return err
	}
	fmt.Println(output.Len() > 0 && result.Stderr == output.String())
	// Output:
	// true
	return nil
}
