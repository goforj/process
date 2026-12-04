package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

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
	// Chunks iterates from the start of this process's output with an independent cursor.
	// Enable ObserveOutput before Start. Cancellation ends this reader without canceling
	// execution. History loss is reported as ErrOutputLost. Completed history can be replayed.

	// Example: consume background output
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	child, err := process.ObserveOutput(4096).DisableBuffering().Start(ctx, "go", "version")
	if err != nil {
		return err
	}
	var output strings.Builder
	for chunk, err := range child.Chunks(ctx) {
		if err != nil {
			return err
		}
		output.WriteString(chunk.Text)
	}
	result, err := child.Wait()
	if err != nil {
		return err
	}
	fmt.Printf("version streamed: %t\ncaptured bytes: %d\n", strings.Contains(output.String(), "go version"), len(result.Stdout))
	// Output:
	// version streamed: true
	// captured bytes: 0
	return nil
}
