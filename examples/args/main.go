package main

import (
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
	// Args returns the argv slice used for execution.

	// Example: args
	cmd := process.Command("go", "env", "GOOS")
	fmt.Println(strings.Join(cmd.Args(), " "))
	// Output:
	// go env GOOS
	return nil
}
