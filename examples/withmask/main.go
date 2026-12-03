package main

import (
	"github.com/goforj/process"
	"strings"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// WithMask applies a masker to the shadow-printed command string.

	// Example: shadow mask
	mask := func(cmd string) string {
		return strings.ReplaceAll(cmd, "secret", "***")
	}
	_, _ = process.Command("printf", "secret").ShadowPrint(process.WithMask(mask)).Run()
	// process > printf ***
	// process > printf *** (1ms)
}
