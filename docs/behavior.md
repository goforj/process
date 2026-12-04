# Execution and Logging Behavior

Process runs executables directly through `os/exec`. It does not expand shell variables, globs, pipes, or redirections. To use shell syntax, invoke a shell explicitly and validate any untrusted input before passing it to that shell.

## Errors and Exit Status

`Run` and `Wait` return an error for startup, cancellation, and I/O failures. `Result.Err` contains the same execution error. A child command's nonzero exit status is reported separately in `Result.ExitCode`.

Check `err` first. Then use `Result.OK()` or `Result.IsExitCode` to decide whether the command succeeded. Output collected before a writer failure remains available in the result.

## Pipelines

Pipeline stages run concurrently. `PipeStrict`, the default, selects the first stage in pipeline order with an execution error or nonzero exit status. `PipeBestEffort` selects the last stage's result and still reports the first execution error. Neither policy converts a nonzero exit status into a Go error.

Arguments, environment, input, working directory, and context belong to the stage on which you configure them. Configure a stage before calling `Pipe`, then configure the returned stage separately. Pipeline policy, process-tree ownership, PTY mode, and shadow-print settings apply to the whole chain.

## Context and Shutdown

A configured working directory updates inherited `PWD` as `os/exec` does. An explicit `PWD` setting takes priority. `EnvOnly` retains the variables you supply. On Windows, `os/exec` can add `SYSTEMROOT` even when inheritance is disabled.

Use `WithContext`, `WithTimeout`, or `WithDeadline` to bound execution. `Cmd.WithTimeout` starts its budget when configured. Repeated executions share that absolute deadline. Replacing a timeout or deadline keeps the context supplied through `WithContext` as its parent. Each execution releases its deadline timer after collection, including startup failures, without canceling the caller's context.

`Start` returns a handle for background work. `Done` closes after every stage has exited and output collection has finished. `Wait` returns the collected result and can be called repeatedly. `Running` reports whether that result is still being collected, rather than probing whether an OS process exists.

`PID` and `PIDs` identify stages that started. These IDs remain available after completion and may later be reused by the OS. Use `GracefulShutdown` to send a signal and wait before escalating to a kill. By default, signals target direct children in the pipeline. Setting a process group alone does not make `Send` or `Terminate` signal descendants.

### Descendant cleanup

Use `Command(...).WithProcessTree()` or `NewRunner().WithProcessTree()` when a command starts workers that must stop with it. Context cancellation, runner timeouts, `Terminate`, and `KillAfter` then include descendants. Surviving descendants are also terminated when the direct child exits, so they cannot keep its output pipes open indefinitely.

Each pipeline stage owns a separate process group on Linux and macOS or a separate job on Windows. On Windows, the child starts suspended, joins its job, and then resumes. A failure to establish ownership returns a startup error and stops the child. This option also owns the native command's cancellation function.

On Unix, `Send` targets the owned group. `GracefulShutdown` gives descendants the requested grace period even if the parent exits first, then kills remaining members. It can wait for the full period after all descendants have exited. An explicit kill or context cancellation ends the grace period immediately. On Windows, soft signals remain unsupported; use `Terminate`, cancellation, or `GracefulShutdown` with a zero timeout for a forceful shutdown.

Ownership is a cleanup scope, not a security sandbox. Unix children that create another group or session leave the scope. Windows ownership covers descendants that inherit the job; processes started through a separate service or broker can fall outside it. Joining an existing Unix process group or combining Windows suspended or breakaway creation flags with this option returns an error. Other platforms return an error before starting a command.

## Input and Output

`StdinBytes` copies the supplied bytes. Line callbacks receive complete lines, including a final line without a trailing newline. Caller-provided writer failures are returned as execution errors. Input source failures are retained independently of a nonzero child exit or cancellation. When independent streams fail or cancellation follows an I/O failure, `errors.Is` and `errors.As` retain the applicable causes. Diagnostics retain the first failure per stream.

Output is captured by default. `DisableBuffering` stops capturing stdout, stderr, and combined output for the selected stage. Writers, callbacks, and pipeline connections continue receiving output. A line callback can still retain an unfinished line until a newline or the end of the stream.

Configure and execute each `Cmd` on one goroutine. Callbacks and caller-provided writers are serialized within a pipeline. Callbacks must return promptly and must not wait for their own pipeline to finish. Use `Chunks` or `WaitForOutput` to coordinate work without blocking output delivery.

## Terminals and Platforms

Command availability depends on the operating system. Windows shell built-ins need an explicit `cmd /c` or PowerShell invocation. PTY support is available on Linux and macOS. Check the API documentation for platform-specific signal and process-control methods.

Use `Command(...).CheckExit()` to apply checked exits to output helpers, background execution, and JSON or YAML decoding. It checks the result selected by the pipeline policy. The individual values from `PipelineResults` remain unchanged, while its returned error follows that policy.

## Command Logging

`String` and `ShellEscaped` produce display text; Process does not execute that text through a shell.

`ShadowPrint` can expose arguments. Use `WithMask` to redact secrets in command logs. Custom formatters receive a masked `ShadowEvent.Command` and an unmasked `ShadowEvent.RawCommand`. Do not log the raw value when arguments contain secrets.

## Reusable runners

Use `NewRunner()` when several commands share a working directory, environment, or timeout. Each configuration method returns a copy. `Run(ctx, name, args...)` and `Start(ctx, name, args...)` create fresh commands. `Start` returns startup errors immediately. Its handle uses the existing `Wait`, `Done`, signal, and shutdown methods.

`Timeout` starts a new execution deadline at each invocation. `IdleTimeout` measures time without stdout or stderr activity, including partial lines. Both limits are disabled by default. The caller's context also applies. An invocation canceled by either limit returns a `TimeoutError`, including a deadline that expires before startup. It retains partial output in `Result`, distinguishes idle expiry with `Idle`, and matches `context.DeadlineExceeded` through `errors.Is`.

`WaitDelay` bounds the time spent draining output pipes after the direct child exits or its context is canceled. Set it when a command can leave descendants holding stdout or stderr open. Its default is zero, which waits for EOF. It closes inherited pipes but does not terminate descendants or interrupt a caller-owned writer blocked in `Write`.

`CheckExit()` returns an `ExitError` for a nonzero exit. Without it, inspect `Result.ExitCode` or call `Result.EnsureSuccessful()` when that status should fail the operation. Startup, cancellation, and I/O errors retain priority over exit status. `Result.Err` mirrors the error returned by `Run` or `Wait`.

`Env(key, value)` sets one variable. `UnsetEnv(key)` removes it, and `WithoutInheritingEnv()` excludes the parent's environment while keeping explicit settings. The inherited environment is read at invocation time. A configured working directory updates inherited `PWD` as `os/exec` does; explicit `Env("PWD", ...)` and `UnsetEnv("PWD")` settings take priority. Executable lookup uses the parent process's PATH, as with `os/exec`. Use an absolute executable path to control lookup.

`Input` supplies a fresh reader of the same string for every invocation. `Stdout` and `Stderr` borrow writers from the caller. Writes are serialized within one invocation. A writer shared by concurrent invocations must provide its own synchronization. `DisableBuffering` keeps streaming while leaving captured output empty.

The mutable `Cmd` API keeps its existing behavior. In particular, `Cmd.Env` accepts entries such as `MODE=production`, and `Cmd.WithTimeout` starts its deadline when configured.

## Application tests

Accept `process.Executor` where application code needs to run commands. A `Runner` implements that interface. In tests, use a separate `processtest.Fake` for each test and queue `Result` values with `Queue`. `Run` records the executable and arguments, then returns the next result. A result's `Err` becomes the returned error. Inspect `Calls()` to check what the application requested.

An unconfigured call returns `processtest.ErrUnexpectedCommand` and never executes a real program. Canceled calls are recorded without consuming a queued result. Each fake owns its state, so tests do not change package-global execution behavior. The [complete fake example](../processtest/example_test.go) shows this dependency in use.

## Output budgets

Use `process.OutputLimit(bytes)` or `Command(...).OutputLimit(bytes)` to stop a command that emits too much output. The budget counts stdout and stderr together for each stage. `CombinedOutput` does not count those bytes twice. Overflow returns an `OutputLimitError` even if another output destination also fails, preserves both error causes, retains the accepted prefix in captured output, and cancels every pipeline stage. Configured writers receive accepted bytes before the error is returned. In-flight output may not reach later pipeline stages.

The budget also applies with `DisableBuffering`. Use `LineLimit(bytes)` on a `Cmd` when you stream unlimited output through line callbacks but need to bound each unfinished line. It counts raw bytes before a newline, including a trailing carriage return. Completed lines are delivered normally; an oversized line is not emitted as a truncated callback. A nonpositive budget disables that limit.

Limits do not interrupt a caller-owned reader blocked in `Read`, writer blocked in `Write`, or callback blocked in Go code. Process borrows readers without closing them. The application must cancel or close an input source it owns. Descendant termination follows `WithProcessTree`, and inherited-pipe draining follows the command's `WaitDelay` setting. Use those options when the command starts workers that can retain its output pipes.

See [production execution](production.md) for bounded execution, readiness, shutdown, and testing recipes.

## Package entrypoints

Use `process.Run(ctx, program, args...)` and `process.Start(ctx, program, args...)` for ordinary execution. Options such as `process.Timeout(d)`, `process.Env(key, value)`, and `process.Stdout(w)` create fresh runner values. They do not alter global configuration. Keep a runner when several commands share settings. Existing `Command` and `NewRunner` calls retain their behavior.

## Background application tests

Accept `process.Starter` when a service starts background work. Configure production settings once and pass `runner.Starter()` to that service. Its `Start` returns a `process.Child` with `Done`, `Wait`, and `Terminate`. `Runner.Start` and the package-level `Start` still return `*Process` for native signals, process IDs, and graceful shutdown.

In tests, use `processtest.Fake.QueueStart(child, err)`. Queue a zero-value `processtest.Child` for a successful startup, or an error for startup failure. Call `child.Complete(result)` to finish work under test control. Termination finishes with exit code -1; context cancellation finishes with the context error. Fake `Stop` allows a grace interval on Unix and terminates immediately on other platforms, matching native shutdown. Completion is immutable, and each fake child belongs to one startup. Calls to `Run` and `Start` are recorded together by `Calls`. Their response queues are separate, and an unconfigured call never starts a program.

## Bounded command groups

Use `NewGroup(concurrency).Run(ctx, commands...)` for independent commands. Each `Invocation` supplies an executable and literal arguments. The group starts a bounded number of workers and returns results in input order, regardless of completion order. It waits for all started commands and joins execution errors in input order. Nonzero exits remain result data by default.

`Using(executor)` supplies shared runner settings or a scoped fake. `FailFast()` cancels the group's context on the first execution error; workers skip pending commands once cancellation is observed. Use `Using(process.CheckExit())` when a nonzero exit should trigger that policy. Executors must respect cancellation. Writers shared across concurrent invocations must synchronize their own writes.

## Background output and portable stopping

`ObserveOutput(bytes)` enables bounded history for `Chunks` and `WaitForOutput`. Readers have independent cursors, markers can span writes within one stage and stream, and lagging readers receive `ErrOutputLost`. Observation is separate from full result capture and never blocks the producer. `Stop(ctx, grace)` requests portable shutdown, escalates when needed, and bounds collection by the caller's context. See [the production guide](production.md) for ownership and cancellation details.

Completed background handles release their mutable capture buffers after constructing the immutable result. Repeated `Wait` calls retain the same output without keeping a second full buffer copy.

`Result.Duration` stops at each stage's output-collection completion. Time spent subsequently waiting for other pipeline stages is excluded.
