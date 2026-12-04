package process

import (
	"context"
	"errors"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestOverflowStopsWithFailedSink exercises cancellation independently of error selection.
func TestOverflowStopsWithFailedSink(t *testing.T) {
	failure := errors.New("log sink closed")
	for _, stderr := range []bool{false, true} {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		cmd := helperCommand("emit-hold", "abcdef").WithContext(ctx).OutputLimit(4)
		if stderr {
			cmd = helperCommand("stderr-hold", "abcdef").WithContext(ctx).OutputLimit(4).StderrWriter(failingOutputWriter{err: failure})
		} else {
			cmd.StdoutWriter(failingOutputWriter{err: failure})
		}
		start := time.Now()
		_, err := cmd.Run()
		cancel()
		var limit *OutputLimitError
		if !errors.As(err, &limit) || !errors.Is(err, failure) || time.Since(start) > 5*time.Second {
			t.Fatalf("overflow: %v", err)
		}
	}
}

// TestStageDurationsFreezeAtCompletion excludes downstream waiting from finished stages.
func TestStageDurationsFreezeAtCompletion(t *testing.T) {
	stages, err := helperPipe(helperCommand("echo", "data"), "after-input-delay").PipelineResults()
	if err != nil {
		t.Fatal(err)
	}
	if stages[1].Duration-stages[0].Duration < 100*time.Millisecond {
		t.Fatalf("stage durations: %+v", stages)
	}
}

// TestObservedExecution keeps output observation independent from captured results.
func TestObservedExecution(t *testing.T) {
	base := ObserveOutput(1024)
	if base.observeOutput != 1024 || (Runner{}).observeOutput != 0 {
		t.Fatal("observation mutated defaults")
	}
	child, err := testRunner().ObserveOutput(1024).Start(nil, os.Args[0], runnerArgs("echo", "ready")...)
	if err != nil {
		t.Fatal(err)
	}
	if err := child.WaitForOutput(nil, "ready"); err != nil {
		t.Fatal(err)
	}
	result, err := child.Wait()
	if err != nil || result.Stdout != "ready" {
		t.Fatal(result, err)
	}
	var observed string
	for chunk, err := range child.Chunks(nil) {
		if err != nil {
			t.Fatal(err)
		}
		if chunk.Stream != StdoutStream || chunk.Stage != 0 {
			t.Fatal(chunk)
		}
		observed += chunk.Text
	}
	if observed != "ready" {
		t.Fatal(observed)
	}
	cmd := helperCommand("lines").ObserveOutput(1024)
	running := cmd.Start()
	if _, err := running.Wait(); err != nil {
		t.Fatal(err)
	}
	if err := running.WaitForOutput(nil, "c"); err != nil {
		t.Fatal(err)
	}
	silent := helperCommand("echo", "x").Start()
	_, _ = silent.Wait()
	if err := silent.WaitForOutput(nil, "x"); !errors.Is(err, ErrOutputUnavailable) {
		t.Fatal(err)
	}
	for _, err := range silent.Chunks(nil) {
		if !errors.Is(err, ErrOutputUnavailable) {
			t.Fatal(err)
		}
	}
	limited := helperCommand("echo", strings.Repeat("x", 100)).ObserveOutput(4).Start()
	_, _ = limited.Wait()
	if err := limited.WaitForOutput(nil, "x"); !errors.Is(err, ErrOutputLost) {
		t.Fatal(err)
	}
	noMatch := helperCommand("echo", "x").ObserveOutput(4).Start()
	_, _ = noMatch.Wait()
	if err := noMatch.WaitForOutput(nil, "z"); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

// TestResultSignalCopies leaves existing outcomes unchanged when constructing fake signal data.
func TestResultSignalCopies(t *testing.T) {
	original := Result{ExitCode: -1}
	changed := original.WithSignal(os.Kill)
	if !changed.IsSignal(os.Kill) || original.IsSignal(os.Kill) {
		t.Fatal("signal mutated source result")
	}
}

// TestLineLimitSurvivesFailedSink prevents a log error from bypassing callback buffer bounds.
func TestLineLimitSurvivesFailedSink(t *testing.T) {
	failure := errors.New("failed output destination")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := helperCommand("emit-hold", "abcdef").WithContext(ctx).LineLimit(4).StdoutWriter(failingOutputWriter{err: failure}).OnStdout(func(string) { t.Error("oversized callback") }).Run()
	_, stderrErr := helperCommand("stderr-hold", "abcdef").WithContext(ctx).LineLimit(4).StderrWriter(failingOutputWriter{err: failure}).OnStderr(func(string) { t.Error("oversized stderr callback") }).Run()
	var stderrLimit *OutputLimitError
	if !errors.As(stderrErr, &stderrLimit) || !errors.Is(stderrErr, failure) {
		t.Fatal(stderrErr)
	}
	var limit *OutputLimitError
	if !errors.As(err, &limit) || !limit.Line || !errors.Is(err, failure) {
		t.Fatal(err)
	}
	fanout := &boundedFanout{writers: []io.Writer{shortOutputWriter{}, io.Discard}}
	if _, err := fanout.Write([]byte("x")); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
	if _, err := (&boundedFanout{writers: []io.Writer{io.Discard}}).Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
}

// shortOutputWriter exercises a caller-owned writer violating the io.Writer contract.
type shortOutputWriter struct{}

// Write deliberately reports a short write without its required error.
func (shortOutputWriter) Write([]byte) (int, error) { return 0, nil }

// TestBoundedStreamingRetainedMemory does not retain a large stream as result capture.
func TestBoundedStreamingRetainedMemory(t *testing.T) {
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	proc := helperCommand("stream", "512").DisableBuffering().ObserveOutput(64 << 10).Start()
	result, err := proc.Wait()
	if err != nil || result.Stdout != "" || result.Stderr != "" {
		t.Fatal(result, err)
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(proc)
	retained := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	if retained > 4<<20 {
		t.Fatalf("retained %d heap bytes after a 32 MiB stream with 64 KiB history", retained)
	}
}
