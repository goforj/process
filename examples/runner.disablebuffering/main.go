package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/goforj/process"
)

// main reports failures after the workflow has released its resources.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run keeps deferred cleanup effective before main chooses an exit status.
func run() error {
	// DisableBuffering returns a Runner that streams output without retaining it.

	// Example: disablebuffering with a runner
	var output strings.Builder
	result, err := process.NewRunner().Stdout(&output).DisableBuffering().
		Run(context.Background(), "printf", "ready")
	if err != nil {
		return err
	}
	fmt.Println(output.String(), len(result.Stdout))
	// Output:
	// ready 0
	return nil
}
