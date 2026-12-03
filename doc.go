// Package process provides explicit, fluent subprocess execution without shell
// parsing or interpolation.
//
// Run and Start execute ordinary commands with a context. Package-level options
// such as Timeout return independent runners without changing global settings.
//
// A Runner holds immutable settings for repeated or concurrent executions.
// Runner.Run and Runner.Start take a context per invocation. CheckExit opts into
// returning ExitError for nonzero child exits. Applications can accept Executor
// to substitute a scoped fake from the processtest package.
//
// A Cmd is a mutable configuration value and must not be changed or executed
// concurrently. Each execution creates fresh os/exec commands, captures stdout
// and stderr, and reports process status in Result. A non-zero child exit is
// represented by Result.ExitCode rather than an error; errors are reserved for
// failures to start, cancellation, and I/O failures.
//
// Pipelines start every stage concurrently. Stage configuration methods apply
// to the stage on which they are called, while PipeStrict, PipeBestEffort,
// WithPTY, WithProcessTree, and shadow-print settings apply to the full chain.
package process
