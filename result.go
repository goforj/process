package process

import (
	"os"
	"time"
)

// Result captures the outcome of a command execution.
type Result struct {
	// Stdout contains output captured from the selected command or pipeline stage.
	Stdout string
	// Stderr contains error output captured separately from stdout.
	Stderr string
	// ExitCode contains the process exit status, or -1 when no process state exists.
	ExitCode int
	// Err mirrors the execution error returned by Run, Wait, or their variants.
	Err error
	// Duration measures elapsed time from pipeline construction through process completion.
	Duration time.Duration

	signal os.Signal
}

// OK reports whether the command exited cleanly without errors.
// @group Results
//
// Example: ok
//
//	res, err := process.Command("go", "env", "GOOS").Run()
//	if err != nil {
//		return err
//	}
//	fmt.Println(res.OK())
//	// Output:
//	// true
func (r Result) OK() bool {
	return r.Err == nil && r.ExitCode == 0
}

// IsExitCode reports whether the exit code matches.
// @group Results
//
// Example: exit code
//
//	res, err := process.Command("go", "env", "GOOS").Run()
//	if err != nil {
//		return err
//	}
//	fmt.Println(res.IsExitCode(0))
//	// Output:
//	// true
func (r Result) IsExitCode(code int) bool {
	return r.ExitCode == code
}

// IsSignal reports whether the command terminated due to a signal.
// @group Results
//
// Example: signal
//
//	res, err := process.Command("go", "env", "GOOS").Run()
//	if err != nil {
//		return err
//	}
//	fmt.Println(res.IsSignal(os.Interrupt))
//	// Output:
//	// false
func (r Result) IsSignal(sig os.Signal) bool {
	return r.signal == sig
}

// WithSignal returns a copy with the supplied termination signal.
// It allows executors and test fakes to construct signal outcomes without changing exit status.
// @group Results
//
// Example: construct a signal outcome
//
//	result := (process.Result{ExitCode: -1}).WithSignal(os.Kill)
//	fmt.Println("terminated:", result.IsSignal(os.Kill))
//	// Output:
//	// terminated: true
func (r Result) WithSignal(signal os.Signal) Result {
	r.signal = signal
	return r
}
