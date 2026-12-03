package main

import (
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
	// WithFormatter sets a formatter for ShadowPrint output.

	// Example: shadow formatter
	formatter := func(event process.ShadowEvent) string {
		return fmt.Sprintf("%s: %s", event.Phase, event.Command)
	}
	result, err := process.Command("printf", "hello").ShadowPrint(process.WithFormatter(formatter)).Run()
	if err != nil {
		return err
	}
	fmt.Println(result.Stdout)
	// Output:
	// hello
	return nil
}
