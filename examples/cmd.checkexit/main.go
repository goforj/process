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
	// CheckExit reports a nonzero selected exit status as an ExitError.
	// The setting applies to the entire pipeline and to decoding, output, and background execution.
	// PipeStrict checks the first failed stage; PipeBestEffort checks the last stage.
	// A selected execution error takes priority over its exit status.
	// PipelineResults keeps each stage's raw status.

	// Example: decode checked command output
	type Toolchain struct {
		Mode string `json:"GOTOOLCHAIN"`
	}
	toolchain, err := process.Command("go", "env", "-json", "GOTOOLCHAIN").
		Env("GOTOOLCHAIN=local").
		CheckExit().
		DecodeJSON().As[Toolchain]()
	if err != nil {
		return err
	}
	fmt.Println(toolchain.Mode)
	// Output:
	// local
	return nil
}
