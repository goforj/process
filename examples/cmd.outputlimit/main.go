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
	// OutputLimit stops the pipeline when this stage emits more than bytes across stdout and stderr.
	// It retains and forwards the accepted prefix and returns an OutputLimitError.
	// The limit also applies with DisableBuffering. A nonpositive limit is unlimited.

	// Example: bound command output
	_, err := process.Command("go", "version").OutputLimit(4).Run()
	var limit *process.OutputLimitError
	fmt.Println(errors.As(err, &limit))
	// Output:
	// true
	return nil
}
