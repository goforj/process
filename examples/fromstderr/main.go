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
	_ = process.Command("sh", "-c", `printf '{"name":"gopher"}' 1>&2`).
		DecodeJSON().
		FromStderr().
		Into(&out)
	fmt.Println(out.Name)
	// #string gopher
}
