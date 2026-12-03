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
	// PIDs returns an independent slice of assigned process IDs in pipeline order.
	// IDs describe started stages, including stages that have already exited.

	// Example: inspect pipeline IDs
	proc := process.Command("go", "env", "GOOS").Start()
	if _, err := proc.Wait(); err != nil {
		return err
	}
	fmt.Println(len(proc.PIDs()))
	// Output:
	// 1
	return nil
}
