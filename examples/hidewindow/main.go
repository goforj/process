package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// HideWindow is a no-op on non-Windows platforms; on Windows it hides console windows.

	// Example: hide window
	result, err := process.Command("go", "version").HideWindow(true).Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
