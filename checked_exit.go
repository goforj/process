package process

// CheckExit reports a nonzero selected exit status as an ExitError.
// The setting applies to the entire pipeline and to decoding, output, and background execution.
// PipeStrict checks the first failed stage; PipeBestEffort checks the last stage.
// A selected execution error takes priority over its exit status.
// PipelineResults keeps each stage's raw status.
// @name Cmd.CheckExit
// @group Results
//
// Example: decode checked command output
//
//	type Toolchain struct {
//		Mode string `json:"GOTOOLCHAIN"`
//	}
//	toolchain, err := process.Command("go", "env", "-json", "GOTOOLCHAIN").
//		Env("GOTOOLCHAIN=local").
//		CheckExit().
//		DecodeJSON().As[Toolchain]()
//	if err != nil {
//		return err
//	}
//	fmt.Println(toolchain.Mode)
//	// Output:
//	// local
func (c *Cmd) CheckExit() *Cmd {
	c.rootCmd().checkExit = true
	return c
}
