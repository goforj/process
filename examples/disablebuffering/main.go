package main

import (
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
	// DisableBuffering stops retaining this stage's stdout and stderr in results.
	// Custom writers, callbacks, and pipeline connections still receive output.
	// CombinedOutput also returns no captured bytes for this stage. Line callbacks
	// retain an unfinished line until its newline or the end of the stream.

	// Example: stream without capture
	var output strings.Builder
	result, err := process.Command("go", "env", "GOOS").
		StdoutWriter(&output).
		DisableBuffering().
		Run()
	if err != nil {
		return err
	}
	fmt.Println("streamed:", output.Len() > 0, "captured bytes:", len(result.Stdout))
	// Output:
	// streamed: true captured bytes: 0
	return nil
}
