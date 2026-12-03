package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// CreationFlags is a no-op on non-Windows platforms; on Windows it sets process creation flags.

	// Example: creation flags
	result, err := process.Command("go", "version").CreationFlags(process.CreateNewProcessGroup).Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
