package main

import (
	"fmt"
	"github.com/goforj/process"
	"os"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Dir sets the working directory.

	// Example: change dir
	dir := os.TempDir()
	out, _ := process.Command("pwd").
		Dir(dir).
		OutputTrimmed()
	fmt.Println(out == dir)
	// #bool true
}
