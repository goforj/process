package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Stdout returns a Runner that streams stdout to w as well as capturing it.
	// The caller owns w. A nil writer disables streaming.

	// Example: stdout with a runner
	var output strings.Builder
	result, err := process.NewRunner().Stdout(&output).Run(context.Background(), "printf", "ready")
	if err != nil {
		panic(err)
	}
	fmt.Println(output.String(), result.Stdout)
	// Output:
	// ready ready
}
