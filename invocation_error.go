package process

import "fmt"

// InvocationError identifies a failed command in a group while preserving its cause.
// The corresponding Result.Err keeps the original execution error.
type InvocationError struct {
	// Index is the zero-based input position, independent of execution order.
	Index int
	// Command retains the requested executable and an independent argument slice.
	Command Invocation
	// Err is the original execution or cancellation error.
	Err error
}

// Error identifies the command without including potentially sensitive arguments.
// @name InvocationError.Error
// @group Groups
//
// Example: identify a failed invocation
//
// \tfailure := &process.InvocationError{Index: 1, Command: process.Invocation{Name: "importer"}, Err: errors.New("input unavailable")}
// \tfmt.Println(failure.Error())
// \t// Output:
// \t// process: command 1 (importer): input unavailable
func (e *InvocationError) Error() string {
	return fmt.Sprintf("process: command %d (%s): %v", e.Index, e.Command.Name, e.Err)
}

// Unwrap preserves errors.Is and errors.As for the execution failure.
// @name InvocationError.Unwrap
// @group Groups
//
// Example: inspect an invocation cause
//
//	cause := errors.New("input unavailable")
//	failure := &process.InvocationError{Err: cause}
//	fmt.Println(failure.Unwrap() == cause)
//	// Output:
//	// true
func (e *InvocationError) Unwrap() error { return e.Err }
