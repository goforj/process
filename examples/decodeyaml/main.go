package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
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
		panic(err)
	}
	fmt.Println(out.Name)
	// Output:
	// gopher
}
