package main

import (
	"fmt"
	"strings"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// StderrWriter sets a raw writer for stderr.
	//
	// When the writer is a terminal and no line callbacks or combined output are enabled,
	// process passes stderr through directly and does not buffer it for results.
	// Writer failures are returned as ErrExec after already received bytes are captured.

	// Example: stderr writer
	var output strings.Builder
	if _, err := process.Command("sh", "-c", "printf warning >&2").StderrWriter(&output).Run(); err != nil {
		panic(err)
	}
	fmt.Println(output.String())
	// Output:
	// warning
}
