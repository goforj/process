package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// ShadowOff disables shadow printing for this command chain, preserving configuration.

	// Example: shadow off
	result, err := process.Command("printf", "hello").ShadowPrint().ShadowOff().Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Stdout)
	// Output:
	// hello
}
