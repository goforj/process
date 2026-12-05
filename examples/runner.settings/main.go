package main

import (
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
	// Settings returns an independent configuration snapshot without starting a command
	// or reading the inherited environment. Use it in application factories to verify
	// execution policy before returning an Executor or Starter.

	// Example: inspect runner settings
	settings := process.Dir("imports").Env("MODE", "validate").
		Input("product,price\nCoffee,12\n").Timeout(30 * time.Second).CheckExit().Settings()
	fmt.Println(settings.Dir, settings.Env["MODE"], settings.Timeout, settings.CheckExit)
	// Output:
	// imports validate 30s true
	return nil
}
