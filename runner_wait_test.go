package process

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// TestRunnerWaitDelayBoundsInheritedPipes reproduces a surviving descendant holding stdout open.
func TestRunnerWaitDelayBoundsInheritedPipes(t *testing.T) {
	pidPath := filepath.Join(t.TempDir(), "holder.pid")
	t.Cleanup(func() { waitOutputHolder(t, pidPath) })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ready := &outputReadyWriter{ready: make(chan struct{})}
	child, err := testRunner().WaitDelay(100*time.Millisecond).Stdout(ready).
		Start(ctx, os.Args[0], runnerArgs("spawn-output-holder", pidPath, "wait")...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); _, _ = child.Wait() })
	select {
	case <-ready.ready:
	case <-time.After(10 * time.Second):
		t.Fatal("output holder did not become ready")
	}
	start := time.Now()
	cancel()
	result, err := child.Wait()
	if !errors.Is(err, context.Canceled) || result.Stdout != "ready\n" {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("cancellation waited for the descendant's inherited pipe")
	}
}

// TestRunnerWaitDelayReportsIncompleteOutput distinguishes successful child exit from a pipe-drain failure.
func TestRunnerWaitDelayReportsIncompleteOutput(t *testing.T) {
	pidPath := filepath.Join(t.TempDir(), "holder.pid")
	t.Cleanup(func() { waitOutputHolder(t, pidPath) })
	result, err := testRunner().WaitDelay(100*time.Millisecond).
		Run(nil, os.Args[0], runnerArgs("spawn-output-holder", pidPath)...)
	if !errors.Is(err, exec.ErrWaitDelay) || result.ExitCode != 0 || result.Stdout != "ready\n" || result.Err != err {
		t.Fatalf("drain result = %+v, %v", result, err)
	}
}

// outputReadyWriter coordinates cancellation after the descendant owns the inherited pipe.
// Process serializes this invocation's writes before the readiness channel closes.
type outputReadyWriter struct {
	data  []byte
	ready chan struct{}
	once  sync.Once
}

// Write reports readiness only after the complete marker arrives, including split chunks.
func (w *outputReadyWriter) Write(data []byte) (int, error) {
	w.data = append(w.data, data...)
	if bytes.Contains(w.data, []byte("ready\n")) {
		w.once.Do(func() { close(w.ready) })
	}
	return len(data), nil
}
