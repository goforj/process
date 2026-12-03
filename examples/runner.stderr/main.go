package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Stderr returns a Runner that streams stderr to w as well as capturing it.
	// The caller owns w. A nil writer disables streaming.

	// Example: stderr with a runner
	var output strings.Builder
	result, err := process.NewRunner().Stderr(&output).Run(context.Background(), "sh", "-c", "printf warning >&2")
	if err != nil {
		panic(err)
	}
	fmt.Println(output.String(), result.Stderr)
	// Output:
	// warning warning
}
