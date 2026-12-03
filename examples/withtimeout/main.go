package main

import (
	"fmt"
	"time"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// WithTimeout binds the command to a timeout. Replacing a timeout retains the
	// context previously supplied through WithContext as its parent.

	// Example: with timeout
	res, err := process.Command("go", "env", "GOOS").WithTimeout(2 * time.Second).Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(res.ExitCode == 0)
	// Output:
	// true
}
