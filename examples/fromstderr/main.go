package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// FromStderr decodes from stderr.

	// Example: decode from stderr
	type payload struct {
		Name string `json:"name"`
	}
	var out payload
	if err := process.Command("sh", "-c", `printf '{"name":"gopher"}' 1>&2`).
		DecodeJSON().
		FromStderr().
		Into(&out); err != nil {
		panic(err)
	}
	fmt.Println(out.Name)
	// Output:
	// gopher
}
