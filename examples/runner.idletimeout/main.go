package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// IdleTimeout returns a Runner that cancels after d without stdout or stderr
	// activity. Any nonempty output chunk resets the limit, even without a newline.
	// A nonpositive duration disables this limit.

	// Example: idletimeout with a runner
	_, err := process.NewRunner().IdleTimeout(time.Second).Run(context.Background(), "sleep", "10")
	var timeout *process.TimeoutError
	fmt.Println(errors.As(err, &timeout) && timeout.Idle)
	// Output:
	// true
}
