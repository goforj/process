package main

import (
	"fmt"
	"os"
	"time"

	"github.com/goforj/process"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// GracefulShutdown sends a signal and escalates to kill after the timeout.

	// Example: graceful shutdown
	proc := process.Command("sleep", "10").Start()
	if err := proc.GracefulShutdown(os.Interrupt, time.Second); err != nil {
		panic(err)
	}
	result, err := proc.Wait()
	if err != nil {
		panic(err)
	}
	fmt.Println(result.ExitCode != 0)
	// Output:
	// true
}
