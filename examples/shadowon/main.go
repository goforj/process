package main

import "github.com/goforj/process"

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// ShadowOn enables shadow printing using the previously configured options.

	// Example: shadow on
	cmd := process.Command("printf", "hi").
		ShadowPrint(process.WithPrefix("run"))
	cmd.ShadowOff()
	_, _ = cmd.ShadowOn().Run()
	// run > printf hi
	// run > printf hi (1ms)
}
