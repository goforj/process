package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Setsid starts the child in a new session, detaching it from the terminal.

	// Example: setsid
	out, err := process.Command("printf", "ok").Setsid(true).Output()
	if err != nil {
		panic(err)
	}
	fmt.Print(out)
	// Output:
	// ok
}
