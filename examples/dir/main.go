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
	// Dir returns a runner using path as its working directory.
	// Settings are local to the returned value; no global configuration is changed.

	// Example: configure dir
	result, err := process.Dir(os.TempDir()).Run(context.Background(), "go", "version")
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
