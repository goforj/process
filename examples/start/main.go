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
	// Start executes the command asynchronously. Startup still completes synchronously,
	// so a returned Process represents either a fully started pipeline or a completed error.

	// Example: start
	proc := process.Command("go", "env", "GOOS").Start()
	res, err := proc.Wait()
	if err != nil {
		return err
	}
	fmt.Println(res.ExitCode == 0)
	// Output:
	// true
	return nil
}
