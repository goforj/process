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
	// CheckExit returns a Runner that reports a nonzero child exit as an ExitError.
	// The default keeps nonzero exits in Result.ExitCode without returning an error.

	// Example: checkexit with a runner
	_, err := process.NewRunner().CheckExit().Run(context.Background(), "sh", "-c", "exit 7")
	var exit *process.ExitError
	if !errors.As(err, &exit) {
		return err
	}
	fmt.Println(exit.Result.ExitCode)
	// Output:
	// 7
	return nil
}
