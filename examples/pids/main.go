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
	if _, err := proc.Wait(); err != nil {
		panic(err)
	}
	fmt.Println(len(proc.PIDs()))
	// Output:
	// 1
}
