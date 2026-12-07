// Package processtest provides isolated command fakes for applications that
// accept process.Executor. It never starts a real child process.
package processtest

import (
	"context"
	"errors"
	"maps"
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

// RecordedCall includes explicit settings supplied through Fake.Executor.
// Direct Run and Start calls leave Settings nil.
type RecordedCall struct {
	// Call contains the executable and literal argument list.
	Call
	// Settings contains explicit policy when execution uses Fake.Executor.
	// It can contain secrets; avoid logging it.
	Settings *process.Settings
}

// Fake implements process.Executor with FIFO responses and recorded calls.
// Its zero value is ready to use and rejects unconfigured calls. Each instance
// owns its state and is safe for concurrent use. Concurrent calls consume queued
// responses in lock acquisition order.
type Fake struct {
	mu        sync.Mutex
	responses []process.Result
	starts    []startResponse
	calls     []RecordedCall
	commands  []commandResponses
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
	return f.run(ctx, RecordedCall{Call: Call{Name: name, Args: slices.Clone(args)}})
}

// Calls returns an independent snapshot of Run and Start commands and arguments.
func (f *Fake) Calls() []Call {
	f.mu.Lock()
	defer f.mu.Unlock()
	var calls []Call
	for _, call := range f.calls {
		calls = append(calls, Call{Name: call.Name, Args: slices.Clone(call.Args)})
	}
	return calls
}

// run selects a response under lock and invokes user code after releasing it.
func (f *Fake) run(ctx context.Context, call RecordedCall) (process.Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	f.mu.Lock()
	f.calls = append(f.calls, cloneRecordedCall(call))
	if err := ctx.Err(); err != nil {
		f.mu.Unlock()
		return process.Result{ExitCode: -1, Err: err}, err
	}
	result, answer := f.runResponseLocked(call.Name, call.Args)
	f.mu.Unlock()
	if answer != nil {
		result = answer(ctx, cloneRecordedCall(call))
	}
	return result, result.Err
}

// cloneRecordedCall separates caller-owned arguments and configuration from recorded state.
func cloneRecordedCall(call RecordedCall) RecordedCall {
	call.Args = slices.Clone(call.Args)
	if call.Settings != nil {
		settings := *call.Settings
		settings.Env = maps.Clone(settings.Env)
		settings.UnsetEnv = slices.Clone(settings.UnsetEnv)
		call.Settings = &settings
	}
	return call
}

// Executor returns a fake executor that records runner's explicit settings with each call.
// It does not run the runner or simulate its timeout, output, or checked-exit policies.
// Use f.Executor directly as an application factory accepting func(process.Runner) process.Executor.
func (f *Fake) Executor(runner process.Runner) process.Executor {
	return configuredExecutor{fake: f, settings: runner.Settings()}
}

// configuredExecutor associates a fixed policy snapshot with fake invocations.
type configuredExecutor struct {
	fake     *Fake
	settings process.Settings
}

// Run records an independent policy snapshot before selecting a scripted outcome.
func (e configuredExecutor) Run(ctx context.Context, name string, args ...string) (process.Result, error) {
	return e.fake.run(ctx, cloneRecordedCall(RecordedCall{Call: Call{Name: name, Args: args}, Settings: &e.settings}))
}

// Records returns independent call and explicit-policy snapshots. Writer references
// remain borrowed. Settings can contain secrets and should not be logged wholesale.
func (f *Fake) Records() []RecordedCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	records := slices.Clone(f.calls)
	for i := range records {
		records[i] = cloneRecordedCall(records[i])
	}
	return records
}
