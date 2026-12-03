package main

import (
	"context"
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
	// OutputLimit returns a runner that stops after more than bytes of stdout and stderr.
	// Settings are local to the returned value; no global configuration is changed.

	// Example: configure outputlimit
	_, err := process.OutputLimit(4).Run(context.Background(), "go", "version")
	var limit *process.OutputLimitError
	fmt.Println(errors.As(err, &limit))
	// Output:
	// true
	return nil
}
