package main

import (
	"context"
	"fmt"
	"time"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// WaitDelay returns a Runner that bounds output-pipe draining after the child
	// exits or its context is canceled. A nonpositive duration leaves draining
	// unlimited. This does not interrupt a caller-owned writer blocked in Write.

	// Example: waitdelay with a runner
	result, err := process.NewRunner().Timeout(5*time.Second).WaitDelay(time.Second).
		Run(context.Background(), "go", "version")
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
