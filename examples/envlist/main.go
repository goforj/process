package main

import (
	"fmt"
	"github.com/goforj/process"
	"strings"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// EnvList returns the environment list for execution.

	// Example: env list
	cmd := process.Command("go", "env", "GOOS").EnvOnly(map[string]string{"A": "1"})
	fmt.Println(strings.Join(cmd.EnvList(), ","))
	// #string A=1
}
