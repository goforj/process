package main

import (
	"fmt"
	"time"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// KillAfter terminates the process after the given duration.

	// Example: kill after
	proc := process.Command("sleep", "10").Start()
	proc.KillAfter(100 * time.Millisecond)
	result, err := proc.Wait()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.ExitCode != 0)
	// Output:
	// true
}
