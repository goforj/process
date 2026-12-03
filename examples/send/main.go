package main

import (
	"fmt"
	"os"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Send sends a signal to the process.

	// Example: send signal
	proc := process.Command("sleep", "10").Start()
	if err := proc.Send(os.Interrupt); err != nil {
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
