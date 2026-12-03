package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// ShadowPrint configures shadow printing for this command chain.

	// Example: shadow print
	result, err := process.Command("printf", "hello").ShadowPrint().Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Stdout)
	// Output:
	// hello
}
