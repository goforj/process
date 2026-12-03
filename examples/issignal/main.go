package main

import (
	"fmt"
	"os"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// IsSignal reports whether the command terminated due to a signal.

	// Example: signal
	res, err := process.Command("go", "env", "GOOS").Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(res.IsSignal(os.Interrupt))
	// Output:
	// false
}
