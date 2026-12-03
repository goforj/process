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
	// DecodeYAML configures YAML decoding for this command.
	// Decoding reads from stdout by default; use FromStdout, FromStderr, or FromCombined to select a source.

	// Example: decode yaml
	type payload struct {
		Name string `yaml:"name"`
	}
	var out payload
	if err := process.Command("printf", "name: gopher").
		DecodeYAML().
		Into(&out); err != nil {
		return err
	}
	fmt.Println(out.Name)
	// Output:
	// gopher
	return nil
}
