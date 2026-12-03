package main

import (
	"fmt"
	"syscall"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Pdeathsig is a no-op on non-Linux platforms; on Linux it signals the child when the parent exits.

	// Example: pdeathsig
	out, err := process.Command("printf", "ok").Pdeathsig(syscall.SIGTERM).Output()
	if err != nil {
		panic(err)
	}
	fmt.Print(out)
	// Output:
	// ok
}
