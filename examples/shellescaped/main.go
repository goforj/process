package main

import (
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
	// ShellEscaped returns a shell-escaped string for logging only.

	// Example: shell escaped
	cmd := process.Command("echo", "hello world", "it's")
	fmt.Println(cmd.ShellEscaped())
	// Output:
	// echo 'hello world' "it's"
	return nil
}
