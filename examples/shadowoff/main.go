package main

import "github.com/goforj/process"

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// ShadowOff disables shadow printing for this command chain, preserving configuration.

	// Example: shadow off
	_, _ = process.Command("printf", "hi").ShadowPrint().ShadowOff().Run()
}
