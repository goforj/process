package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// WithPrefix sets the shadow print prefix.

	// Example: shadow prefix
	result, err := process.Command("printf", "hello").ShadowPrint(process.WithPrefix("build")).Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Stdout)
	// Output:
	// hello
}
