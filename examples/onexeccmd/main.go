package main

import (
	"fmt"
	"os/exec"
	"time"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// OnExecCmd registers a callback to mutate the underlying exec.Cmd before process
	// attaches its stdin, output capture, and pipeline wiring. Use it for fields such
	// as SysProcAttr; process owns Stdin, Stdout, and Stderr during execution.

	// Example: exec cmd
	result, err := process.Command("go", "version").OnExecCmd(func(cmd *exec.Cmd) {
		cmd.WaitDelay = time.Second
	}).Run()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.OK())
	// Output:
	// true
}
