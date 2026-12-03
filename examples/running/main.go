package main

import (
	"fmt"
	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Running reports whether a started pipeline is still collecting its result.
	// It returns false for an unstarted handle and after Done closes.

	// Example: inspect completion
	proc := process.Command("go", "env", "GOOS").Start()
	_, _ = proc.Wait()
	fmt.Println(proc.Running())
	// false
}
