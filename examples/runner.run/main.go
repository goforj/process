package main

import (
	"context"
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Run executes a fresh command using these settings. Arguments are passed
	// directly to the executable. A nil context is treated as context.Background.

	// Example: run with shared settings
	runner := process.NewRunner().Env("GOTOOLCHAIN", "local")
	result, err := runner.Run(context.Background(), "go", "version")
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
