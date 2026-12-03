package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// String returns a human-readable representation of the command.

	// Example: string
	cmd := process.Command("echo", "hello world", "it's")
	fmt.Println(cmd.String())
	// Output:
	// echo "hello world" it's
}
