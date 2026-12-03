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
	// EnvInherit restores default environment inheritance.

	// Example: inherit env
	cmd := process.Command("go", "env", "GOOS").EnvInherit()
	fmt.Println(len(cmd.EnvList()) > 0)
	// Output:
	// true
	return nil
}
