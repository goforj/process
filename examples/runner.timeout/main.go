package main

import (
	"context"
	"fmt"
	"time"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Timeout returns a Runner with a total limit starting at each Run or Start call.
	// A nonpositive duration disables this limit. The caller's context still applies.

	// Example: timeout with a runner
	result, err := process.NewRunner().Timeout(5*time.Second).Run(context.Background(), "go", "version")
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
