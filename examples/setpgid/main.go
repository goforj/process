package main

import (
	"fmt"
	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Setpgid places the child in a new process group for group signals.

	// Example: setpgid
	out, _ := process.Command("printf", "ok").Setpgid(true).Output()
	fmt.Print(out)
	// ok
}
