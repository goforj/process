package main

import (
	"encoding/json"
	"fmt"
	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// DecodeWith executes the command and decodes stdout into dst.

	// Example: decode with
	type payload struct {
		Name string `json:"name"`
	}
	var out payload
	_ = process.Command("printf", `{"name":"gopher"}`).
		DecodeWith(&out, process.DecoderFunc(json.Unmarshal))
	fmt.Println(out.Name)
	// #string gopher
}
