package main

import (
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Env adds environment variables to the command.

	// Example: set env
	cmd := process.Command("go", "env", "GOOS").Env("MODE=prod")
	fmt.Println(strings.Contains(strings.Join(cmd.EnvList(), ","), "MODE=prod"))
	// Output:
	// true
}
