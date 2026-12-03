package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// CheckExit returns a Runner that reports a nonzero child exit as an ExitError.
	// The default keeps nonzero exits in Result.ExitCode without returning an error.

	// Example: checkexit with a runner
	_, err := process.NewRunner().CheckExit().Run(context.Background(), "sh", "-c", "exit 7")
	var exit *process.ExitError
	if !errors.As(err, &exit) {
		panic(err)
	}
	fmt.Println(exit.Result.ExitCode)
	// Output:
	// 7
}
