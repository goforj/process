package main

import (
	"encoding/json"
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Decode implements Decoder.

	// Example: call a decoder
	decoder := process.DecoderFunc(json.Unmarshal)
	var product struct {
		Name string `json:"name"`
	}
	if err := decoder.Decode([]byte(`{"name":"Coffee"}`), &product); err != nil {
		panic(err)
	}
	fmt.Println(product.Name)
	// Output:
	// Coffee
}
