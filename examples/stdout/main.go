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
	// Stdout returns a runner that streams standard output to w while capturing it.
	// Settings are local to the returned value; no global configuration is changed.

	// Example: configure stdout
	var output strings.Builder
	result, err := process.Stdout(&output).Run(context.Background(), "go", "version")
	if err != nil {
		return err
	}
	fmt.Println(output.Len() > 0 && result.Stdout == output.String())
	// Output:
	// true
	return nil
}
