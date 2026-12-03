package process

// DisableBuffering stops retaining this stage's stdout and stderr in results.
// @name Cmd.DisableBuffering
// Custom writers, callbacks, and pipeline connections still receive output.
// CombinedOutput also returns no captured bytes for this stage. Line callbacks
// retain an unfinished line until its newline or the end of the stream.
// @group Output
//
// Example: stream without capture
//
//	var output strings.Builder
//	result, err := process.Command("go", "env", "GOOS").
//		StdoutWriter(&output).
//		DisableBuffering().
//		Run()
//	if err != nil {
//		return err
//	}
//	fmt.Println("streamed:", output.Len() > 0, "captured bytes:", len(result.Stdout))
//	// Output:
//	// streamed: true captured bytes: 0
func (c *Cmd) DisableBuffering() *Cmd {
	c.disableBuffering = true
	return c
}
