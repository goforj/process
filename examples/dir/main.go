package main

import (
	"fmt"
	"os"
	"path/filepath"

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
	// Dir sets the working directory.

	// Example: change dir
	dir, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return err
	}
	out, err := process.Command("pwd").Dir(dir).OutputTrimmed()
	if err != nil {
		return err
	}
	fmt.Println(out == dir)
	// Output:
	// true
	return nil
}
