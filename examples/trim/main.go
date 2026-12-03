package main

import (
	"fmt"
	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Trim trims whitespace before decoding.

	// Example: decode trim
	type payload struct {
		Name string `json:"name"`
	}
	var out payload
	_ = process.Command("printf", "  {\"name\":\"gopher\"}  ").
		DecodeJSON().
		Trim().
		Into(&out)
	fmt.Println(out.Name)
	// #string gopher
}
