package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// StdinString sets stdin from a string.

	// Example: stdin string
	out, err := process.Command("cat").
		StdinString("hi").
		Output()
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output:
	// hi
}
