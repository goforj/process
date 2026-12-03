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
	// Env adds environment variables to the command.

	// Example: set env
	cmd := process.Command("go", "env", "GOOS").Env("MODE=prod")
	fmt.Println(strings.Contains(strings.Join(cmd.EnvList(), ","), "MODE=prod"))
	// Output:
	// true
	return nil
}
