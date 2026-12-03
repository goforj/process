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
	// StderrWriter sets a raw writer for stderr.
	//
	// When the writer is a terminal and no line callbacks or combined output are enabled,
	// process passes stderr through directly and does not buffer it for results.
	// Writer failures are returned as ErrExec after already received bytes are captured.

	// Example: stderr writer
	var output strings.Builder
	if _, err := process.Command("sh", "-c", "printf warning >&2").StderrWriter(&output).Run(); err != nil {
		return err
	}
	fmt.Println(output.String())
	// Output:
	// warning
	return nil
}
