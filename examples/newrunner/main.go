package main

import (
	"context"
	"fmt"
	"time"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// NewRunner returns reusable settings without starting a process.

	// Example: reusable runner
	runner := process.NewRunner().Timeout(5 * time.Second).CheckExit()
	result, err := runner.Run(context.Background(), "go", "version")
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
