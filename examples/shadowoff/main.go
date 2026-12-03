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
	// ShadowOff disables shadow printing for this command chain, preserving configuration.

	// Example: shadow off
	result, err := process.Command("printf", "hello").ShadowPrint().ShadowOff().Run()
	if err != nil {
		return err
	}
	fmt.Println(result.Stdout)
	// Output:
	// hello
	return nil
}
