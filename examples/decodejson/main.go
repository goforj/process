package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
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
		panic(err)
	}
	fmt.Println(out.Name)
	// Output:
	// gopher
}
