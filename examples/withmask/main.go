package main

import (
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// WithMask applies a masker to the shadow-printed command string.

	// Example: shadow mask
	mask := func(command string) string { return strings.ReplaceAll(command, "secret", "***") }
	result, err := process.Command("printf", "secret").ShadowPrint(process.WithMask(mask)).Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
