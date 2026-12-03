package main

import (
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// OK reports whether the command exited cleanly without errors.

	// Example: ok
	res, err := process.Command("go", "env", "GOOS").Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(res.OK())
	// Output:
	// true
}
