package process

import (
	"context"
	"errors"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"
)

// observedFailure lets a test cancel only after the output destination actually failed.
type observedFailure struct {
	err     error
	written chan struct{}
	once    sync.Once
}

// Write publishes an attempted write before reporting its diagnostic.
func (w *observedFailure) Write([]byte) (int, error) {
	w.once.Do(func() { close(w.written) })
	return 0, w.err
}

// TestCancellationRetainsWriterFailure checks error routing after independent output and execution failures.
func TestCancellationRetainsWriterFailure(t *testing.T) {
	for _, stream := range []string{"stdout", "stderr"} {
		for _, policy := range []string{"cancel", "timeout", "idle"} {
			t.Run(stream+"/"+policy, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				failure := errors.New("destination unavailable")
				writer := &observedFailure{err: failure, written: make(chan struct{})}
				runner := testRunner()
				mode := "emit-hold"
				if stream == "stderr" {
					mode = "stderr-hold"
					runner = runner.Stderr(writer)
				} else {
					runner = runner.Stdout(writer)
				}
				if policy == "timeout" {
					runner = runner.Timeout(2 * time.Second)
				}
				if policy == "idle" {
					runner = runner.IdleTimeout(2 * time.Second)
				}
				child, err := runner.Start(ctx, os.Args[0], runnerArgs(mode, "ready")...)
				if err != nil {
					t.Fatal(err)
				}
				select {
				case <-writer.written:
				case <-ctx.Done():
					t.Fatal("output never reached the writer")
				}
				if policy == "cancel" {
					cancel()
				}
				result, err := child.Wait()
				if !errors.Is(err, failure) || result.Err != err {
					t.Fatal(result.ExitCode, err)
				}
				if policy == "cancel" {
					if !errors.Is(err, context.Canceled) {
						t.Fatal(err)
					}
				} else {
					var timeout *TimeoutError
					if !errors.As(err, &timeout) || !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || timeout.Idle != (policy == "idle") {
						t.Fatal(err)
					}
				}
			})
		}
	}
}

// TestIndependentOutputFailures keeps diagnostics bounded to the first failure of each stream.
func TestIndependentOutputFailures(t *testing.T) {
	first, second, terminal, later := errors.New("stdout"), errors.New("stderr"), errors.New("terminal"), errors.New("later")
	st := new(stage)
	st.recordOutputError(StdoutStream, first)
	st.recordOutputError(StderrStream, second)
	st.recordOutputError(TerminalStream, terminal)
	for range 1000 {
		st.recordOutputError(StdoutStream, later)
	}
	if !errors.Is(st.outputErr, first) || !errors.Is(st.outputErr, second) || !errors.Is(st.outputErr, terminal) || errors.Is(st.outputErr, later) {
		t.Fatal(st.outputErr)
	}
	_, err := testRunner().Stdout(failingOutputWriter{err: first}).Stderr(failingOutputWriter{err: second}).Run(nil, os.Args[0], runnerArgs("mix")...)
	if !errors.Is(err, first) || !errors.Is(err, second) {
		t.Fatal(err)
	}
}

// TestStageFailureCauses preserves cleanup and I/O causes alongside cancellation.
func TestStageFailureCauses(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cleanup, output, wait := errors.New("cleanup"), errors.New("output"), errors.New("wait")
	cmd := helperCommand("echo").WithContext(ctx)
	st := &stage{cmd: cmd.execCmd(), def: cmd, contextErr: ctx.Err(), contextCause: context.Cause(ctx), waitErr: wait, treeErr: cleanup, outputErr: output}
	err := st.result().Err
	for _, cause := range []error{context.Canceled, cleanup, output, wait} {
		if !errors.Is(err, cause) {
			t.Fatalf("missing %v in %v", cause, err)
		}
	}
}

// TestStartupDeadlineClassification keeps startup and runtime deadline handling consistent.
func TestStartupDeadlineClassification(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, err := Run(ctx, os.Args[0])
	var timeout *TimeoutError
	if !errors.As(err, &timeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	_, err = Timeout(time.Nanosecond).Run(context.Background(), os.Args[0])
	if !errors.As(err, &timeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

// TestCapturedMemoryRetention keeps completed background handles from retaining duplicate payload arrays.
func TestCapturedMemoryRetention(t *testing.T) {
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	child := helperCommand("stream", "512").ObserveOutput(64 << 10).Start()
	result, err := child.Wait()
	if err != nil || len(result.Stdout)+len(result.Stderr) != 32<<20 {
		t.Fatal("capture failed", err)
	}
	again, err := child.Wait()
	if err != nil || again.Stdout != result.Stdout || again.Stderr != result.Stderr {
		t.Fatal("result changed", err)
	}
	for _, st := range child.pipeline.stages {
		if st.stdoutBuf.Cap() != 0 || st.stderrBuf.Cap() != 0 || st.combinedBuf.buf.Cap() != 0 {
			t.Fatal("capture buffers retained")
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(child)
	if retained := int64(after.HeapAlloc) - int64(before.HeapAlloc); retained > 40<<20 {
		t.Fatalf("retained %d bytes for a 32 MiB result", retained)
	}
	if child.Running() || child.PID() == 0 {
		t.Fatal("lifecycle metadata changed")
	}
}

// TestEmptyTimeoutCause preserves deadline matching for constructed timeout results.
func TestEmptyTimeoutCause(t *testing.T) {
	if err := (&TimeoutError{}).Unwrap(); err != context.DeadlineExceeded {
		t.Fatal(err)
	}
}

// TestEarlyStageFailuresRetainCleanup keeps cleanup visible after startup or budget failure.
func TestEarlyStageFailuresRetainCleanup(t *testing.T) {
	cleanup := errors.New("cleanup failed")
	start := errors.New("startup failed")
	cmd := helperCommand("echo")
	st := &stage{cmd: cmd.execCmd(), startErr: start, treeErr: cleanup}
	if err := st.result().Err; !errors.Is(err, start) || !errors.Is(err, cleanup) {
		t.Fatal(err)
	}
	st.startErr = nil
	st.outputFailure = &OutputLimitError{Limit: 1}
	var limit *OutputLimitError
	if err := st.result().Err; !errors.Is(err, cleanup) || !errors.As(err, &limit) {
		t.Fatal(err)
	}
}

// TestIdleCancellationClassification hides the internal cancellation mechanism while retaining other failures.
func TestIdleCancellationClassification(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errIdleTimeout)
	cmd := helperCommand("echo").WithContext(ctx)
	failure := errors.New("output failed")
	st := &stage{cmd: cmd.execCmd(), def: cmd, contextErr: ctx.Err(), contextCause: context.Cause(ctx), waitErr: context.Canceled, outputErr: failure}
	result := (Runner{}).classifyResult(ctx, st.result())
	var timeout *TimeoutError
	if !errors.As(result.Err, &timeout) || !timeout.Idle || !errors.Is(result.Err, failure) || !errors.Is(result.Err, context.DeadlineExceeded) || errors.Is(result.Err, context.Canceled) {
		t.Fatal(result.Err)
	}
	st.startErr = context.Canceled
	result = (Runner{}).classifyResult(ctx, st.result())
	if !errors.As(result.Err, &timeout) || !timeout.Idle || !errors.Is(result.Err, failure) || errors.Is(result.Err, context.Canceled) {
		t.Fatal("idle deadline before startup:", result.Err)
	}
}
