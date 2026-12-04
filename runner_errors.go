package process

import (
	"context"
	"errors"
	"fmt"
)

// ExitError reports a nonzero child status requested through CheckExit or
// EnsureSuccessful. Result retains captured output and the original exit status.
type ExitError struct {
	// Result contains the child outcome before checked-exit conversion.
	Result Result
}

// Error reports the exit status without including potentially sensitive output.
// @group Errors
//
// Example: describe an exit status
//
//	err := process.ExitError{Result: process.Result{ExitCode: 7}}
//	fmt.Println(err.Error())
//	// Output:
//	// process: command exited with status 7
func (e *ExitError) Error() string {
	return fmt.Sprintf("process: command exited with status %d", e.Result.ExitCode)
}

// TimeoutError reports a command canceled by a total or idle deadline.
// Result retains partial output and the original execution error.
type TimeoutError struct {
	// Result contains output and the execution error observed at cancellation.
	Result Result
	// Idle distinguishes inactivity from a total deadline.
	Idle bool
}

// Error distinguishes inactivity from an elapsed total deadline.
// @group Errors
//
// Example: describe a timeout
//
//	err := process.TimeoutError{Idle: true}
//	fmt.Println(err.Error())
//	// Output:
//	// process: idle timeout exceeded
func (e *TimeoutError) Error() string {
	if e.Idle {
		return "process: idle timeout exceeded"
	}
	return "process: deadline exceeded"
}

// Unwrap preserves deadline classification and any execution failures collected before cancellation.
// @group Errors
//
// Example: inspect a timeout cause
//
//	err := process.TimeoutError{}
//	fmt.Println(errors.Is(err.Unwrap(), context.DeadlineExceeded))
//	// Output:
//	// true
func (e *TimeoutError) Unwrap() error {
	if e.Result.Err == nil {
		return context.DeadlineExceeded
	}
	return errors.Join(context.DeadlineExceeded, e.Result.Err)
}

// EnsureSuccessful returns the execution error or an ExitError for a nonzero
// status. It returns nil for success and does not change the Result.
// @group Results
//
// Example: check a result
//
//	result, err := process.Command("go", "version").Run()
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.EnsureSuccessful() == nil)
//	// Output:
//	// true
func (r Result) EnsureSuccessful() error {
	if r.Err != nil {
		return r.Err
	}
	if r.ExitCode != 0 {
		return &ExitError{Result: r}
	}
	return nil
}
