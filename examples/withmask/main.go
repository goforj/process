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
	// WithMask applies a masker to the shadow-printed command string.

	// Example: shadow mask
	mask := func(command string) string { return strings.ReplaceAll(command, "secret", "***") }
	result, err := process.Command("printf", "secret").ShadowPrint(process.WithMask(mask)).Run()
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
