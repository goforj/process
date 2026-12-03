package main

import (
	"context"
	"errors"
	"fmt"
	"os"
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
	// IdleTimeout returns a Runner that cancels after d without stdout or stderr
	// activity. Any nonempty output chunk resets the limit, even without a newline.
	// A nonpositive duration disables this limit.

	// Example: idletimeout with a runner
	_, err := process.NewRunner().IdleTimeout(time.Second).Run(context.Background(), "sleep", "10")
	var timeout *process.TimeoutError
	fmt.Println(errors.As(err, &timeout) && timeout.Idle)
	// Output:
	// true
	return nil
}
