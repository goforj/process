package main

import (
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// StdinReader sets stdin from an io.Reader.

	// Example: stdin reader
	out, err := process.Command("cat").
		StdinReader(strings.NewReader("hi")).
		Output()
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output:
	// hi
}
