package main

import (
	"errors"
	"fmt"
	"os"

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
	// LineLimit stops the pipeline if a callback line exceeds bytes before its newline.
	// It bounds OnStdout and OnStderr buffers, including PTY callbacks. The oversized
	// line is not delivered as a truncated callback. A nonpositive limit is unlimited.
	// Capture remains independently controlled by OutputLimit and DisableBuffering.

	// Example: bound a callback line
	_, err := process.Command("go", "version").DisableBuffering().LineLimit(4).
		OnStdout(func(line string) { fmt.Println(line) }).Run()

	var limit *process.OutputLimitError
	fmt.Println(errors.As(err, &limit) && limit.Line)
	// Output:
	// true
	return nil
}
