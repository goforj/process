package main

import (
	"fmt"
	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// WithFormatter sets a formatter for ShadowPrint output.

	// Example: shadow formatter
	formatter := func(ev process.ShadowEvent) string {
		return fmt.Sprintf("shadow: %s %s", ev.Phase, ev.Command)
	}
	_, _ = process.Command("printf", "hi").ShadowPrint(process.WithFormatter(formatter)).Run()
	// shadow: before printf hi
	// shadow: after printf hi
}
