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
	// OK reports whether the command exited cleanly without errors.

	// Example: ok
	res, err := process.Command("go", "env", "GOOS").Run()
	if err != nil {
		return err
	}
	fmt.Println(res.OK())
	// Output:
	// true
	return nil
}
