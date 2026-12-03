package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Dir sets the working directory.

	// Example: change dir
	dir, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		panic(err)
	}
	out, err := process.Command("pwd").Dir(dir).OutputTrimmed()
	if err != nil {
		panic(err)
	}
	fmt.Println(out == dir)
	// Output:
	// true
}
