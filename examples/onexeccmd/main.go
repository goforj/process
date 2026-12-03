package main

import (
	"fmt"
	"os"
	"os/exec"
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
	// OnExecCmd registers a callback to mutate the underlying exec.Cmd before process
	// attaches its stdin, output capture, and pipeline wiring. Use it for fields such
	// as SysProcAttr; process owns Stdin, Stdout, and Stderr during execution.

	// Example: exec cmd
	result, err := process.Command("go", "version").OnExecCmd(func(cmd *exec.Cmd) {
		cmd.WaitDelay = time.Second
	}).Run()
	if err != nil {
		return err
	}
	fmt.Println(result.OK())
	// Output:
	// true
	return nil
}
