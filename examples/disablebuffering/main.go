package main

import (
	"context"
	"fmt"
	"io"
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
	// DisableBuffering returns a runner that streams output without retaining it.
	// Settings are local to the returned value; no global configuration is changed.

	// Example: configure disablebuffering
	result, err := process.DisableBuffering().Stdout(io.Discard).Run(context.Background(), "go", "version")
	if err != nil {
		return err
	}
	fmt.Println(len(result.Stdout))
	// Output:
	// 0
	return nil
}
