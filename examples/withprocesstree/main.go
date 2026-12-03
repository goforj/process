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
	// WithProcessTree includes descendants when canceling or terminating a command.
	// It owns a process group on Linux and macOS and a job object on Windows.
	// Surviving members are terminated when the direct child exits. Unix children
	// that create another group or session leave this scope. Unsupported platforms
	// return an error before starting the command. The option applies to every
	// stage in a pipeline and preserves the default behavior of other commands.

	// Example: own descendant processes
	result, err := process.Command("go", "version").WithProcessTree().Run()
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
