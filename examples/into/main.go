package main

import (
	"fmt"
	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Into executes the command and decodes into dst.

	// Example: decode into
	type payload struct {
		Name string `json:"name"`
	}
	var out payload
	_ = process.Command("printf", `{"name":"gopher"}`).
		DecodeJSON().
		Into(&out)
	fmt.Println(out.Name)
	// #string gopher
}
