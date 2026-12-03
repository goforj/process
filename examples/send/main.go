package main

import (
	"fmt"
	"github.com/goforj/process"
	"os"
)

// main keeps this documented example executable so API drift fails during compilation.
func main() {
	// Send sends a signal to the process.

	// Example: send signal
	proc := process.Command("sleep", "2").Start()
	_ = proc.Send(os.Interrupt)
	res, _ := proc.Wait()
	fmt.Printf("%+v", res)
	// {Stdout: Stderr: ExitCode:-1 Err:<nil> Duration:80.123ms signal:interrupt}
}
