package main

import (
	"encoding/json"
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
	// Decode implements Decoder.

	// Example: call a decoder
	decoder := process.DecoderFunc(json.Unmarshal)
	var product struct {
		Name string `json:"name"`
	}
	if err := decoder.Decode([]byte(`{"name":"Coffee"}`), &product); err != nil {
		return err
	}
	fmt.Println(product.Name)
	// Output:
	// Coffee
	return nil
}
