# Running commands in production

Choose limits for the command you run. A short build, a long-lived server, and a streamed database export need different execution policies.

## Choose the command API

Use package-level `Run` and `Start` for ordinary execution. Chain package options or keep an immutable `Runner` when commands share settings. Configuration creates copies and never changes package-global execution policy.

Use `Command` when you need pipelines, PTY mode, streamed-reader input, callbacks, typed decoding, or native `exec.Cmd` customization. This advanced builder is mutable. Its `WithTimeout` starts at configuration time; `Runner.Timeout` starts at each invocation. Its `Env` takes environment entries; `Runner.Env` takes a key and value. Configure each pipeline stage explicitly.

Do not convert a command to a shell string to move between APIs. Continue passing the executable and literal arguments separately. Executable lookup uses the parent process's PATH, so use an absolute executable path when lookup must be controlled.

## Bound execution and output

Use the [bounded execution example](../examples/waitdelay/main.go) when a command starts workers or can produce excessive output. It combines a per-invocation timeout, descendant ownership, bounded pipe draining, an output budget, and checked exit status. The program runs locally without another service.

Each control has a separate job:

| Control | What it bounds |
| --- | --- |
| `Timeout` | How long the direct command may execute. |
| `WithProcessTree` | Descendants within the owned process group or Windows job. |
| `WaitDelay` | Output-pipe draining after the direct child exits or cancellation occurs. |
| `OutputLimit` | Combined stdout and stderr bytes emitted by each stage. |
| `LineLimit` | An unfinished callback line on the advanced `Cmd` API. |

Limits stay opt-in. `Timeout` alone does not impose a deadline on every output-collection phase. For example, a child can exit while its descendant keeps stdout open. Configure `WaitDelay` and descendant ownership when that can happen.

A caller-owned reader, writer, or callback can block in Go code. Killing the child or closing its pipes cannot interrupt that code. Give these I/O sources and destinations their own cancellation policy. `Stop` can return when its context ends while final collection remains pending; release the blocked I/O and call `Wait` to collect the final result.

The [cancelable input program](../examples/cancelableinput/main.go) uses an application-owned pipe. It closes that reader when execution is canceled, releases a blocked input copy, and collects the child. Process does not close a borrowed reader on your behalf.

An output overflow stops execution even if another output destination fails. The returned error preserves both causes for `errors.Is` and `errors.As`. Captured output retains only the accepted prefix for a total output limit.

## Start a service and observe readiness

Enable `ObserveOutput(bytes)` before `Start`, then call `WaitForOutput` with a separate readiness context. A readiness timeout ends that wait; it does not cancel the service. Stop the process if readiness fails.

The [preview service](../examples/previewservice/main.go) starts a local HTTP server, waits for a split readiness marker, sends a request, and collects shutdown. Its application-owned `previewChild` interface combines `Child`, `OutputSource`, and `Stopper` in one capability check. Its [application test](../examples/previewservice/main_test.go) exercises the same policy with a scoped fake, including startup failure and missing capabilities.

The [readiness example](../examples/waitforoutput/main.go) demonstrates matching output that may arrive before the wait begins. Markers can span writes, but they never span separate streams or pipeline stages.

Use [Chunks](../examples/chunks/main.go) when application code needs to consume output incrementally. Each iterator replays the process's output with an independent cursor. Retention is bounded by the configured byte budget and 1,024 chunk records. Readers that fall behind receive `ErrOutputLost`. Increase the budget or consume output sooner; there is no silent dropping or unbounded replay history.

Observation and capture are independent. Use `DisableBuffering` to avoid retaining a full stdout/stderr copy while preserving the bounded observation history. Check the final `Wait` result even after readiness succeeds.

## Stop and collect

Use `Stop(ctx, grace)` to request shutdown and collect the result in one operation. Unix sends SIGTERM, then escalates after the grace period. Platforms without a portable soft signal terminate immediately. The supplied context bounds the wait for collection and requests immediate termination when canceled.

`Stop` returns the same final result as `Wait` when collection completes. A nonzero exit remains result data unless the command's runner uses `CheckExit`. With checked exits, forced termination returns an `ExitError`.

The older native signal methods and `GracefulShutdown` remain available. Use them when an integration requires a particular signal. A `process.Stopper` is an optional capability, so existing `Child` implementations remain compatible.

## Test background and concurrent work

The [concurrent build](../examples/concurrentbuild/main.go) deliberately fails catalog compilation, cancels the running asset task, and skips publishing. Its [application test](../examples/concurrentbuild/main_test.go) proves the same policy without starting a binary.

Use a separate `processtest.Fake` per test. Match exact names and arguments with `Respond` and `RespondStart` for concurrent commands. FIFO `Queue` and `QueueStart` remain useful for deliberately ordered sequences. An exhausted matching script fails; it does not fall through to an unrelated response. Group execution errors include `InvocationError` with the input index and requested command, while each result retains its original error. Arguments are available for explicit inspection but are omitted from the error message.

Use `processtest.NewChild(bytes)` and `Emit` to control output readiness without an installed binary. `Complete` supplies the final result separately. Native and fake children share marker matching, cancellation, and history-loss behavior. Long fake shutdown timers are tested with Go's `testing/synctest`, so the tests do not sleep for their configured duration. Fakes also implement the optional `OutputSource` and `Stopper` contracts.

`Result.WithSignal` constructs signal outcomes for application tests. Fake immediate termination reports SIGKILL on Unix and retains the native no-signal representation on other platforms.

## Test per-request settings

When input or execution policy varies per request, accept an application-owned factory with the signature `func(process.Runner) process.Executor`. The native factory returns the configured Runner. Tests pass `fake.Executor` directly. Each fake call then records an independent settings snapshot in `fake.Records()`.

The [configured import](../examples/configuredimport/main.go) and its [application test](../examples/configuredimport/main_test.go) verify input, directory, environment, timeout, output limit, and checked exits. The test uses `AssertRanInOrder` to require exactly one validator invocation with the expected arguments. `AssertRanWhere` inspects selected fields on a `RecordedCall`, including its optional `Settings`.

Use `AssertRanTimes` to count exact invocations. `AssertNotRan` checks an executable and its exact argument list. Omitting arguments checks only invocations with an empty argument list. Use `AssertNothingRan` to check that the fake recorded no calls. Concurrent calls are recorded in lock acquisition order, so use counts or predicates when execution order is unspecified. Assertions report nonfatal failures through the supplied test and return a boolean.

`Calls()` retains its existing command-only snapshots. `Records()` adds settings for invocations through `fake.Executor`; direct `Run` and `Start` calls have no settings. Environment maps and removed-key slices are independent copies. Writer references remain borrowed. Input and explicit environment can contain secrets. Assertion diagnostics omit settings, but include executable names and arguments, so avoid passing credentials as command arguments.

Use `RespondFunc` when output depends on the invocation. It matches exact names and arguments, runs after matching queued results are exhausted, and remains active for subsequent calls. Its callback receives a context and an independent `RecordedCall`. It runs without the fake's lock and may execute concurrently. Honor cancellation in callbacks that wait. Passing nil removes the callback and leaves exhausted scripts strict.

A fake returns scripted outcomes. It does not simulate native timeouts, output limits, or checked exits. Supply an execution error for a failed fake outcome, and keep native adapter tests for those policies. Applications with fixed settings can continue accepting `Executor` or `Starter` directly.

## Decode successful command output

Use `Command(...).CheckExit().DecodeJSON().As[Product]()` when a nonzero exit should fail before decoding. The same setting applies to YAML, custom decoders, output helpers, and background `Wait`. An execution error on the selected result takes priority over its exit status. `ExitError.Result` keeps captured output and status.

For pipelines, `PipeStrict` checks the first failed stage and `PipeBestEffort` checks the last stage while retaining execution errors. `PipelineResults` keeps each stage's raw result; its returned error follows the selected checked-exit policy. Existing commands remain unchecked unless you opt in.

## Keep recovery outside the subprocess

A canceled command may already have changed external state. Process does not roll back those changes, retry implicitly, or recover execution after a host restart. Put business retry and idempotency policy in the calling application.

Process-group ownership is cleanup during the host's normal lifecycle, not a security sandbox or durable execution guarantee. Use an external supervisor or container policy for host-crash cleanup. Run production applications on a patched supported Go toolchain.

## Measure streaming and cleanup

The native suite repeatedly starts and stops owned descendants and checks open descriptors or Windows handles and goroutine counts. It also streams 32 MiB with capture disabled and checks retained heap with bounded history. That retained-heap check is separate from peak process memory.

Run the streaming benchmarks to measure throughput and allocations on the machine you deploy to:

```sh
go test -run '^$' -bench '^BenchmarkStreamOutput$' -benchmem
```

Capture, discard, and observe modes consume the same 2 MiB stdout/stderr workload. Limit mode stops at 64 KiB and reports accepted-byte throughput, so its number is not a full-workload speed comparison. The measurements include subprocess startup. They report allocations in the Go host, not memory used by the child.

Fuzz the callback and output-budget boundaries with:

```sh
go test -run '^$' -fuzz '^FuzzLineWriterChunkBoundaries$' -fuzztime=30s
go test -run '^$' -fuzz '^FuzzTotalOutputBudget$' -fuzztime=30s
```

Sample peak and retained Go heap growth separately with:

```sh
go test -run '^$' -bench '^BenchmarkStreamingHeap$' -benchtime=1x
```

This diagnostic samples the Go host's heap every 100 microseconds while a background command emits 32 MiB across stdout and stderr. It includes capture, discard, bounded observation, total output limits, and a bounded unfinished callback line. Each case records the maximum observed heap growth and retains the background handle through a post-GC sample. Limit cases terminate early.

A sampled maximum can miss allocations between samples. It is not a strict peak guarantee, child-process memory measurement, or RSS measurement. Sampling and forced GC affect elapsed time, so use the throughput benchmark for timing comparisons.
