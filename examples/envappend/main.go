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
	// EnvAppend merges variables into the inherited environment.

	// Example: append env
	cmd := process.Command("go", "env", "GOOS").EnvAppend(map[string]string{"A": "1"})
	fmt.Println(strings.Contains(strings.Join(cmd.EnvList(), ","), "A=1"))
	// Output:
	// true
	return nil
}
