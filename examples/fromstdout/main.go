package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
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
		panic(err)
	}
	fmt.Println(out.Name)
	// Output:
	// gopher
}
