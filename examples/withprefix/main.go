package main

import "github.com/goforj/process"

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// WithPrefix sets the shadow print prefix.

	// Example: shadow prefix
	_, _ = process.Command("printf", "hi").ShadowPrint(process.WithPrefix("run")).Run()
	// run > printf hi
	// run > printf hi (1ms)
}
