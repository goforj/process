package main

import (
	"fmt"
	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// IsExitCode reports whether the exit code matches.

	// Example: exit code
	res, _ := process.Command("go", "env", "GOOS").Run()
	fmt.Println(res.IsExitCode(0))
	// #bool true
}
