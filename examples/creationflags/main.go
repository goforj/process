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
	// CreationFlags is a no-op on non-Windows platforms; on Windows it sets process creation flags.

	// Example: creation flags
	result, err := process.Command("go", "version").CreationFlags(process.CreateNewProcessGroup).Run()
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
