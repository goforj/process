package main

import (
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Args returns the argv slice used for execution.

	// Example: args
	cmd := process.Command("go", "env", "GOOS")
	fmt.Println(strings.Join(cmd.Args(), " "))
	// Output:
	// go env GOOS
}
