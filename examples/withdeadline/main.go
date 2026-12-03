package main

import (
	"fmt"
	"time"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// WithDeadline binds the command to a deadline. Replacing a deadline retains the
	// context previously supplied through WithContext as its parent.

	// Example: with deadline
	res, err := process.Command("go", "env", "GOOS").WithDeadline(time.Now().Add(2 * time.Second)).Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(res.ExitCode == 0)
	// Output:
	// true
}
