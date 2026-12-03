package main

import (
	"fmt"
	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// OK reports whether the command exited cleanly without errors.

	// Example: ok
	res, _ := process.Command("go", "env", "GOOS").Run()
	fmt.Println(res.OK())
	// #bool true
}
