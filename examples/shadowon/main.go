package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// ShadowOn enables shadow printing using the previously configured options.

	// Example: shadow on
	cmd := process.Command("printf", "hello").ShadowPrint(process.WithPrefix("build"))
	cmd.ShadowOff()
	result, err := cmd.ShadowOn().Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Stdout)
	// Output:
	// hello
}
