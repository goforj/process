// Package processtest provides isolated command fakes for applications that
// accept process.Executor. It never starts a real child process.
package processtest

import (
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/goforj/process"
)

// ErrUnexpectedCommand reports a call without a queued response.
var ErrUnexpectedCommand = errors.New("processtest: unexpected command")

// Call records one execution request. Args is independent of the caller's slice.
type Call struct {
	// Name is the requested executable.
	Name string
	// Args contains the explicit arguments without the executable name.
	Args []string
}

// Fake implements process.Executor with FIFO responses and recorded calls.
// Its zero value is ready to use and rejects unconfigured calls. Each instance
// owns its state and is safe for concurrent use. Concurrent calls consume queued
// responses in lock acquisition order.
type Fake struct {
	mu        sync.Mutex
	responses []process.Result
	starts    []startResponse
	calls     []Call
}

// Queue appends results consumed by subsequent Run calls. A result's Err is
// returned as the execution error. Nonzero exit codes alone do not return errors.
func (f *Fake) Queue(results ...process.Result) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.responses = append(f.responses, results...)
}

// Run records a call and consumes its next response without starting a process.
// A canceled context is recorded but does not consume a queued response.
func (f *Fake) Run(ctx context.Context, name string, args ...string) (process.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, Call{Name: name, Args: slices.Clone(args)})
	if ctx != nil && ctx.Err() != nil {
		return process.Result{ExitCode: -1, Err: ctx.Err()}, ctx.Err()
	}
	if len(f.responses) == 0 {
		return process.Result{ExitCode: -1, Err: ErrUnexpectedCommand}, ErrUnexpectedCommand
	}
	result := f.responses[0]
	f.responses[0] = process.Result{}
	f.responses = f.responses[1:]
	return result, result.Err
}

// Calls returns an independent snapshot of Run and Start commands and arguments.
func (f *Fake) Calls() []Call {
	f.mu.Lock()
	defer f.mu.Unlock()
	calls := slices.Clone(f.calls)
	for i := range calls {
		calls[i].Args = slices.Clone(calls[i].Args)
	}
	return calls
}
