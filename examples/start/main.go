package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Start executes the command asynchronously. Startup still completes synchronously,
	// so a returned Process represents either a fully started pipeline or a completed error.

	// Example: start
	proc := process.Command("go", "env", "GOOS").Start()
	res, err := proc.Wait()
	if err != nil {
		panic(err)
	}
	fmt.Println(res.ExitCode == 0)
	// Output:
	// true
}
