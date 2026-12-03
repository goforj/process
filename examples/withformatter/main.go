package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// WithFormatter sets a formatter for ShadowPrint output.

	// Example: shadow formatter
	formatter := func(event process.ShadowEvent) string {
		return fmt.Sprintf("%s: %s", event.Phase, event.Command)
	}
	result, err := process.Command("printf", "hello").ShadowPrint(process.WithFormatter(formatter)).Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Stdout)
	// Output:
	// hello
}
