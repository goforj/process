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
	// ShadowOn enables shadow printing using the previously configured options.

	// Example: shadow on
	cmd := process.Command("printf", "hello").ShadowPrint(process.WithPrefix("build"))
	cmd.ShadowOff()
	result, err := cmd.ShadowOn().Run()
	if err != nil {
		return err
	}
	fmt.Println(result.Stdout)
	// Output:
	// hello
	return nil
}
