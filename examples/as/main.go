package main

import (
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
	// As executes the command and decodes its selected output into T.

	// Example: decode as a value
	type Product struct {
		Name string `json:"name"`
	}
	product, err := process.Command("printf", `{"name":"Coffee"}`).DecodeJSON().As[Product]()
	if err != nil {
		return err
	}
	fmt.Println(product.Name)
	// Output:
	// Coffee
	return nil
}
