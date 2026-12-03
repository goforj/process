package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Interrupt sends an interrupt signal to the process.

	// Example: interrupt
	proc := process.Command("sleep", "10").Start()
	if err := proc.Interrupt(); err != nil {
		panic(err)
	}
	result, err := proc.Wait()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.ExitCode != 0)
	// Output:
	// true
}
