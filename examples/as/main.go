package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// As executes the command and decodes its selected output into T.

	// Example: decode as a value
	type Product struct {
		Name string `json:"name"`
	}
	product, err := process.Command("printf", `{"name":"Coffee"}`).DecodeJSON().As[Product]()
	if err != nil {
		panic(err)
	}
	fmt.Println(product.Name)
	// Output:
	// Coffee
}
