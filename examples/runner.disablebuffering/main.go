package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// DisableBuffering returns a Runner that streams output without retaining it.

	// Example: disablebuffering with a runner
	var output strings.Builder
	result, err := process.NewRunner().Stdout(&output).DisableBuffering().
		Run(context.Background(), "printf", "ready")
	if err != nil {
		panic(err)
	}
	fmt.Println(output.String(), len(result.Stdout))
	// Output:
	// ready 0
}
