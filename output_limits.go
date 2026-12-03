package process

import (
	"context"
	"errors"
	"fmt"
)

// OutputLimitError reports that a command exceeded an explicitly configured output budget.
type OutputLimitError struct {
	// Limit is the configured maximum number of bytes.
	Limit int64
	// Line distinguishes a callback-line limit from the total stdout and stderr limit.
	Line bool
}

// Error describes the exceeded budget without including command output.
// @group Output
//
// Example: identify an output limit
//
//	err := &process.OutputLimitError{Limit: 4}
//	fmt.Println(err.Error())
//	// Output:
//	// process: output exceeds 4 bytes
func (e *OutputLimitError) Error() string {
	if e.Line {
		return fmt.Sprintf("process: output line exceeds %d bytes", e.Limit)
	}
	return fmt.Sprintf("process: output exceeds %d bytes", e.Limit)
}

// OutputLimit stops the pipeline when this stage emits more than bytes across stdout and stderr.
// @name Cmd.OutputLimit
// It retains and forwards the accepted prefix and returns an OutputLimitError.
// The limit also applies with DisableBuffering. A nonpositive limit is unlimited.
// @group Output
//
// Example: bound command output
//
//	_, err := process.Command("go", "version").OutputLimit(4).Run()
//	var limit *process.OutputLimitError
//	fmt.Println(errors.As(err, &limit))
//	// Output:
//	// true
func (c *Cmd) OutputLimit(bytes int64) *Cmd {
	c.outputLimit = bytes
	return c
}

// LineLimit stops the pipeline if a callback line exceeds bytes before its newline.
// It bounds OnStdout and OnStderr buffers, including PTY callbacks. The oversized
// line is not delivered as a truncated callback. A nonpositive limit is unlimited.
// Capture remains independently controlled by OutputLimit and DisableBuffering.
// @group Output
//
// Example: bound a callback line
//
//	_, err := process.Command("go", "version").DisableBuffering().LineLimit(4).
//		OnStdout(func(line string) { fmt.Println(line) }).Run()
//
//	var limit *process.OutputLimitError
//	fmt.Println(errors.As(err, &limit) && limit.Line)
//	// Output:
//	// true
func (c *Cmd) LineLimit(bytes int64) *Cmd {
	c.lineLimit = bytes
	return c
}

// OutputLimit returns a runner with a combined stdout and stderr budget per invocation.
// Overflow stops the command, retains accepted output, and returns an OutputLimitError.
// A nonpositive limit is unlimited.
// @group Runner
//
// Example: bound runner output
//
//	_, err := process.OutputLimit(4).Run(context.Background(), "go", "version")
//	var limit *process.OutputLimitError
//	fmt.Println(errors.As(err, &limit))
//	// Output:
//	// true
func (r Runner) OutputLimit(bytes int64) Runner {
	r.outputLimit = bytes
	return r
}

// stopForOutput cancels every stage without racing os/exec's process assignment during startup.
func (p *pipeline) stopForOutput(err error) {
	p.outputOnce.Do(func() {
		p.outputErr = err
		for _, cancel := range p.outputCancels {
			cancel(err)
		}
	})
}

// outputCause identifies limit-driven cancellation without treating ordinary cleanup as failure.
func (s *stage) outputCause() *OutputLimitError {
	if s.outputContext == nil {
		return nil
	}
	var limit *OutputLimitError
	if errors.As(context.Cause(s.outputContext), &limit) {
		return limit
	}
	return nil
}
