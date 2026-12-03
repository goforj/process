package main

import (
	"fmt"
	"github.com/goforj/process"
	"strings"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Env adds environment variables to the command.

	// Example: set env
	cmd := process.Command("go", "env", "GOOS").Env("MODE=prod")
	fmt.Println(strings.Contains(strings.Join(cmd.EnvList(), ","), "MODE=prod"))
	// #bool true
}
