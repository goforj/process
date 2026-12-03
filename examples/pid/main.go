package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// PID returns the first pipeline stage's assigned process ID, or zero if no
	// stage started. The ID remains available after completion and can be reused by the OS.

	// Example: inspect a process ID
	proc := process.Command("go", "env", "GOOS").Start()
	if _, err := proc.Wait(); err != nil {
		panic(err)
	}
	fmt.Println(proc.PID() > 0)
	// Output:
	// true
}
