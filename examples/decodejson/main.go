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
	// DecodeJSON configures JSON decoding for this command.
	// Decoding reads from stdout by default; use FromStdout, FromStderr, or FromCombined to select a source.

	// Example: decode json
	type payload struct {
		Name string `json:"name"`
	}
	var out payload
	if err := process.Command("printf", `{"name":"gopher"}`).
		DecodeJSON().
		Into(&out); err != nil {
		return err
	}
	fmt.Println(out.Name)
	// Output:
	// gopher
	return nil
}
