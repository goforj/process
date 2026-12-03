package main

import (
	"context"
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Start starts a fresh command and reports startup failures immediately.
	// The returned handle supports the existing Process lifecycle methods. Its Wait
	// result follows this Runner's timeout and CheckExit policies.

	// Example: start with a runner
	child, err := process.NewRunner().Start(context.Background(), "go", "version")
	if err != nil {
		panic(err)
	}
	result, err := child.Wait()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
