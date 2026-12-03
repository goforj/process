package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Wait waits for the command to complete and returns the result and any error.

	// Example: wait
	proc := process.Command("go", "version").Start()
	result, err := proc.Wait()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
