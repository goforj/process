package main

import (
	"fmt"
	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// PIDs returns an independent slice of assigned process IDs in pipeline order.
	// IDs describe started stages, including stages that have already exited.

	// Example: inspect pipeline IDs
	proc := process.Command("go", "env", "GOOS").Start()
	_, _ = proc.Wait()
	fmt.Println(len(proc.PIDs()))
	// 1
}
