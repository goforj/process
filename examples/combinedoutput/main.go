package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// CombinedOutput executes the command and returns stdout and stderr in observed
	// chunk order plus any execution error. Exact byte interleaving between the two
	// operating-system streams is inherently scheduler-dependent.

	// Example: combined output
	output, err := process.Command("sh", "-c", "printf warning >&2").CombinedOutput()
	if err != nil {
		panic(err)
	}
	fmt.Println(output)
	// Output:
	// warning
}
