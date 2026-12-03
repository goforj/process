package main

import (
	"context"
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Input returns a Runner that supplies a fresh reader of input to each child.

	// Example: input with a runner
	result, err := process.NewRunner().Input("request").Run(context.Background(), "cat")
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Stdout)
	// Output:
	// request
}
