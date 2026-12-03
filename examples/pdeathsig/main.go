package main

import (
	"fmt"
	"syscall"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Pdeathsig signals the child when its creating OS thread exits on Linux.
	// It is a no-op on other platforms.

	// Example: pdeathsig
	out, err := process.Command("printf", "ok").Pdeathsig(syscall.SIGTERM).Output()
	if err != nil {
		panic(err)
	}
	fmt.Print(out)
	// Output:
	// ok
}
