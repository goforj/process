# Process ergonomics review

This review records the usability improvements selected for Process v0.1.0 and how they fit its existing execution model. The additions use Process's own pipeline, output, and lifecycle implementation.

## Additions

| Capability | Process API | Reason |
| --- | --- | --- |
| Completion notification | `Process.Done()` | Callers can wait with `select` and context cancellation. |
| Execution status | `Process.Running()` | Callers can inspect completion without blocking on `Wait`. |
| Process IDs | `Process.PID()` and `Process.PIDs()` | Callers can identify started commands and pipeline stages. |
| Streaming without capture | `Cmd.DisableBuffering()` | Writers and callbacks can consume output without retaining a second copy in results. |

`Done` closes after the pipeline has exited and output collection has finished. `Wait` can retrieve the result repeatedly. `Running` reports completion state rather than probing OS process existence. Process IDs are immutable startup snapshots. `PIDs` returns a copy so callers cannot mutate the handle.

`DisableBuffering` applies to the selected stage. Writers, callbacks, pipeline connections, exit status, and cancellation still work. Captured stdout, stderr, and combined output remain empty for that stage. Line callbacks can still retain an unfinished line until the stream ends or emits a newline.

## Existing APIs retained

Process already supports fluent arguments, environment and working-directory configuration, stdin readers, output callbacks, timeouts, pipelines, asynchronous execution, signals, graceful shutdown, and typed JSON or YAML decoding. These operations keep their established names and behavior.

Commands retain explicit program names and arguments. Shell interpretation requires an explicit shell invocation. Nonzero child exits remain in `Result.ExitCode`; execution errors remain separate.

## Follow-ups

Named concurrent pools need a separate design for command ownership, concurrency limits, cancellation, and per-command results. Test doubles need explicit injection rather than a package-global fake that changes other tests. Neither feature is part of this release.

## Verification

Unit tests cover the new API branches and retain exact 100% statement coverage. Lifecycle tests use real children, blocked input, partial startup, and concurrent handle inspection. Output tests cover discard, writers, callbacks, combined output, pipelines, and real PTYs on supported systems. The race detector and platform compile checks run in CI.

Run `make test`, `make test-race`, `make vet`, and `make generate` to repeat the checks. The generated README and programs come from GoDoc examples.
