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
	// FromStdout decodes from stdout (default).

	// Example: decode from stdout
	type payload struct {
		Name string `json:"name"`
	}
	var out payload
	if err := process.Command("printf", `{"name":"gopher"}`).
		DecodeJSON().
		FromStdout().
		Into(&out); err != nil {
		return err
	}
	fmt.Println(out.Name)
	// Output:
	// gopher
	return nil
}
