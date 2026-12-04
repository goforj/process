package process

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
)

// TestOutputLimits preserves accepted prefixes and typed errors across execution paths.
func TestOutputLimits(t *testing.T) {
	for _, mode := range []string{"stdout", "stderr", "combined", "stream", "disabled", "pipeline", "runner", "exact", "unlimited", "negative"} {
		t.Run(mode, func(t *testing.T) {
			var output bytes.Buffer
			cmd := helperCommand("echo", "abcdef").OutputLimit(4)
			if mode == "stderr" {
				cmd = helperCommand("stderr", "abcdef").OutputLimit(4)
			}
			if mode == "stream" {
				cmd.StdoutWriter(&output)
			}
			if mode == "disabled" {
				cmd.StdoutWriter(&output).DisableBuffering()
			}
			if mode == "pipeline" {
				cmd = helperPipe(cmd, "cat")
			}
			if mode == "exact" {
				cmd.OutputLimit(6)
			}
			if mode == "unlimited" {
				cmd.OutputLimit(0)
			}
			if mode == "negative" {
				cmd.OutputLimit(-1)
			}
			var result Result
			var err error
			if mode == "combined" {
				var combined string
				combined, err = cmd.CombinedOutput()
				result.Stdout = combined
			} else if mode == "runner" {
				result, err = testRunner().OutputLimit(4).Run(nil, cmd.name, cmd.args...)
			} else {
				result, err = cmd.Run()
			}
			if mode == "exact" || mode == "unlimited" || mode == "negative" {
				if err != nil || result.Stdout != "abcdef" {
					t.Fatalf("unlimited/exact: %+v %v", result, err)
				}
				return
			}
			var limit *OutputLimitError
			if !errors.As(err, &limit) || limit.Limit != 4 || limit.Line {
				t.Fatalf("limit: %+v %v", result, err)
			}
			if mode == "stream" || mode == "disabled" {
				if output.String() != "abcd" {
					t.Fatal(output.String())
				}
			}
			if mode == "stdout" || mode == "combined" || mode == "stream" || mode == "runner" {
				if result.Stdout != "abcd" {
					t.Fatal(result.Stdout)
				}
			}
			if mode == "stderr" && result.Stderr != "abcd" {
				t.Fatal(result.Stderr)
			}
			if mode == "disabled" && result.Stdout != "" {
				t.Fatal(result.Stdout)
			}
		})
	}
}

// TestOutputLimitSharesStreams enforces one budget rather than one limit per stream.
func TestOutputLimitSharesStreams(t *testing.T) {
	result, err := helperCommand("mix").OutputLimit(2).Run()
	var limit *OutputLimitError
	if !errors.As(err, &limit) || len(result.Stdout)+len(result.Stderr) != 2 {
		t.Fatalf("shared streams: %+v %v", result, err)
	}
}

// TestLineLimits bounds unfinished lines without changing complete callback delivery.
func TestLineLimits(t *testing.T) {
	for _, stderr := range []bool{false, true} {
		var lines []string
		cmd := helperCommand("echo", "ok\nabcdef").DisableBuffering().LineLimit(4)
		if stderr {
			cmd = helperCommand("stderr", "ok\nabcdef").DisableBuffering().LineLimit(4).OnStderr(func(line string) { lines = append(lines, line) })
		} else {
			cmd.OnStdout(func(line string) { lines = append(lines, line) })
		}
		result, err := cmd.Run()
		var limit *OutputLimitError
		if !errors.As(err, &limit) || !limit.Line || result.Stdout != "" || result.Stderr != "" || len(lines) != 1 || lines[0] != "ok" {
			t.Fatalf("line limit: %+v %v lines %q", result, err, lines)
		}
	}
	for _, size := range []int64{0, -1, 4} {
		var lines []string
		result, err := helperCommand("echo", "abcd\nx").LineLimit(size).OnStdout(func(line string) { lines = append(lines, line) }).Run()
		if err != nil || result.Stdout != "abcd\nx" || len(lines) != 2 {
			t.Fatalf("complete lines: %+v %v %q", result, err, lines)
		}
	}
}

// TestLimitedWritersFailures keeps underlying errors and never emits an oversized partial callback.
func TestLimitedWritersFailures(t *testing.T) {
	failure := errors.New("writer failed")
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	st := &stage{outputLimit: 1, outputContext: ctx, stopOutput: cancel}
	writer := &synchronizedWriter{mu: new(sync.Mutex), writer: failingOutputWriter{err: failure}, stage: st}
	if _, err := writer.Write([]byte("ab")); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if !errors.Is(st.outputErr, failure) {
		t.Fatal(st.outputErr)
	}
	st.outputErr = failure
	writer.writer = io.Discard
	if _, err := writer.Write([]byte("b")); err == nil {
		t.Fatal("overflow accepted")
	}
	if !errors.Is(st.outputErr, failure) {
		t.Fatal("first writer failure overwritten")
	}
	if _, err := writer.Write([]byte("c")); err == nil {
		t.Fatal("write after limit accepted")
	}
	line := &lineWriter{onLine: func(string) { t.Error("oversized line delivered") }, limit: 1}
	if _, err := line.Write([]byte("ab")); err == nil {
		t.Fatal("line overflow accepted")
	}
	if _, err := line.Write([]byte("c")); err == nil {
		t.Fatal("failed line accepted more bytes")
	}
	line.Flush()
	pty := &ptyLineWriter{onStdout: func(string) { t.Error("oversized PTY line delivered") }, limit: 1}
	if _, err := pty.Write([]byte("ab")); err == nil {
		t.Fatal("PTY overflow accepted")
	}
	if _, err := pty.Write([]byte("c")); err == nil {
		t.Fatal("failed PTY line accepted more bytes")
	}
	pty.Flush()
	if text := (&OutputLimitError{Limit: 1, Line: true}).Error(); !strings.Contains(text, "line exceeds 1") {
		t.Fatal(text)
	}
	if text := (&OutputLimitError{Limit: 2}).Error(); !strings.Contains(text, "output exceeds 2") {
		t.Fatal(text)
	}
}

// failingOutputWriter supplies an ordinary I/O error before a budget error.
type failingOutputWriter struct{ err error }

// Write exposes the injected I/O failure without consuming bytes.
func (w failingOutputWriter) Write([]byte) (int, error) { return 0, w.err }

// TestLimitResultRetainsWriterFailure preserves an earlier I/O error during limit cancellation.
func TestLimitResultRetainsWriterFailure(t *testing.T) {
	failure := errors.New("earlier write failure")
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(&OutputLimitError{Limit: 1})
	st := &stage{outputContext: ctx, outputFailure: &OutputLimitError{Limit: 1}, outputErr: failure, cmd: helperCommand("echo").execCmd()}
	if result := st.result(); !errors.Is(result.Err, failure) {
		t.Fatal(result.Err)
	}
}

// TestOutputLimitPreservesExitAndCancellation keeps existing result policies for commands below their budget.
func TestOutputLimitPreservesExitAndCancellation(t *testing.T) {
	result, err := helperCommand("exit", "7").OutputLimit(100).Run()
	if err != nil || result.ExitCode != 7 {
		t.Fatal(result, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = helperCommand("echo", "not executed").WithContext(ctx).OutputLimit(100).Run()
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// TestPipelineLimitKeepsCompletedResults leaves completed stages successful while reporting the later limit.
func TestPipelineLimitKeepsCompletedResults(t *testing.T) {
	cmd := helperPipe(helperCommand("echo", "payload"), "after-input").OutputLimit(2)
	results, err := cmd.PipelineResults()
	var limit *OutputLimitError
	if !errors.As(err, &limit) || len(results) != 2 || results[0].Err != nil || results[0].Stdout != "payload" || results[1].Stdout != "ab" {
		t.Fatalf("completed stage: %+v %v", results, err)
	}
	cmd = helperPipe(helperCommand("echo-exit", "payload"), "after-input").OutputLimit(2)
	result, err := cmd.Run()
	if !errors.As(err, &limit) || result.ExitCode != 7 || result.Stdout != "payload" {
		t.Fatalf("selected exit hid budget failure: %+v %v", result, err)
	}
}

// TestWriterMayReturnLimitError does not assume a caller-owned error came from configured internal limits.
func TestWriterMayReturnLimitError(t *testing.T) {
	failure := &OutputLimitError{Limit: 4}
	_, err := helperCommand("echo", "data").StdoutWriter(failingOutputWriter{err: failure}).Run()
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
}

// TestOutputLimitCapturesTerminalPrefix keeps bounded capture when a stream targets a terminal.
func TestOutputLimitCapturesTerminalPrefix(t *testing.T) {
	original := isTerminalFunc
	isTerminalFunc = func(int) bool { return true }
	defer func() { isTerminalFunc = original }()
	for _, stderr := range []bool{false, true} {
		file, err := os.CreateTemp(t.TempDir(), "output")
		if err != nil {
			t.Fatal(err)
		}
		cmd := helperCommand("echo", "abcdef").OutputLimit(2).StdoutWriter(file)
		if stderr {
			cmd = helperCommand("stderr", "abcdef").OutputLimit(2).StderrWriter(file)
		}
		result, err := cmd.Run()
		var limit *OutputLimitError
		if !errors.As(err, &limit) {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(file.Name())
		if err != nil || string(data) != "ab" {
			t.Fatal(string(data), err)
		}
		if stderr && result.Stderr != "ab" || !stderr && result.Stdout != "ab" {
			t.Fatal(result)
		}
	}
}

// TestLimitedWriterPreservesWrappedErrors retains caller-owned error context under budget cancellation.
func TestLimitedWriterPreservesWrappedErrors(t *testing.T) {
	failure := fmt.Errorf("writer budget: %w", &OutputLimitError{Limit: 2})
	_, err := helperCommand("echo", "abcdef").OutputLimit(100).StdoutWriter(failingOutputWriter{err: failure}).Run()
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
}
