package main

import (
	"fmt"
	"os"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// StdinFile sets stdin from a file.

	// Example: stdin file
	file, err := os.CreateTemp("", "process-input-*")
	if err != nil {
		panic(err)
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if _, err := file.WriteString("hello"); err != nil {
		panic(err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		panic(err)
	}
	output, err := process.Command("cat").StdinFile(file).Output()
	if err != nil {
		panic(err)
	}
	fmt.Println(output)
	// Output:
	// hello
}
