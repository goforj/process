package process

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// TestLifecycleObservations keeps a real child blocked while concurrent readers inspect its handle.
func TestLifecycleObservations(t *testing.T) {
	input, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = input.Close(); _ = writer.Close() })
	proc := helperCommand("cat").StdinFile(input).Start()
	t.Cleanup(func() { _ = proc.Terminate(); _, _ = proc.Wait() })
	if !proc.Running() || proc.PID() <= 0 || proc.Done() == nil {
		t.Fatal("started child has no active lifecycle state")
	}
	ids := proc.PIDs()
	if len(ids) != 1 || ids[0] != proc.PID() {
		t.Fatalf("unexpected process IDs: %v", ids)
	}
	ids[0] = -1
	if proc.PID() <= 0 {
		t.Fatal("caller changed stored process IDs")
	}
	var readers sync.WaitGroup
	for range 4 {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for range 100 {
				_ = proc.PID()
				_ = proc.PIDs()
				_ = proc.Running()
				_ = proc.Done()
			}
		}()
	}
	readers.Wait()
	if _, err := writer.Write([]byte("ready")); err != nil {
		t.Fatal(err)
	}
	_ = writer.Close()
	select {
	case <-proc.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("completion channel did not close")
	}
	result, err := proc.Wait()
	if err != nil || result.Stdout != "ready" || proc.Running() {
		t.Fatalf("completed state: %#v, %v", result, err)
	}
}

// TestLifecycleZeroAndFailedStarts ensures handles without started children have no process IDs.
func TestLifecycleZeroAndFailedStarts(t *testing.T) {
	var zero Process
	if zero.Running() || zero.PID() != 0 || len(zero.PIDs()) != 0 || zero.Done() != nil {
		t.Fatal("unstarted handle reports a started process")
	}
	failed := Command(filepath.Join(t.TempDir(), "missing-command")).Start()
	<-failed.Done()
	if _, err := failed.Wait(); err == nil || failed.Running() || failed.PID() != 0 || len(failed.PIDs()) != 0 {
		t.Fatal("failed startup reports a running child")
	}
	invalid := helperPipe(helperCommand("echo", "unused").WithPTY(), "cat").Start()
	<-invalid.Done()
	if _, err := invalid.Wait(); err == nil || invalid.PID() != 0 {
		t.Fatal("invalid PTY pipeline reports a started child")
	}
}

// TestLifecyclePipelineIDs retains IDs from all started stages, including an aborted partial startup.
func TestLifecyclePipelineIDs(t *testing.T) {
	input, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = input.Close(); _ = writer.Close() })
	proc := helperPipe(helperCommand("cat").StdinFile(input), "cat").Start()
	t.Cleanup(func() { _ = proc.Terminate(); _, _ = proc.Wait() })
	ids := proc.PIDs()
	if len(ids) != 2 || ids[0] == ids[1] || proc.PID() != ids[0] {
		t.Fatalf("pipeline IDs: %v", ids)
	}
	_ = writer.Close()
	if _, err := proc.Wait(); err != nil {
		t.Fatal(err)
	}
	partial := helperCommand("sleep", "10000").Pipe(filepath.Join(t.TempDir(), "missing-command")).Start()
	if _, err := partial.Wait(); err == nil || len(partial.PIDs()) != 1 {
		t.Fatalf("partial startup IDs: %v, error: %v", partial.PIDs(), err)
	}
}

// TestKillAfterReleasesCompletedTimer verifies completed children do not retain long-lived kill timers.
func TestKillAfterReleasesCompletedTimer(t *testing.T) {
	proc := helperCommand("echo", "done").Start()
	proc.KillAfter(time.Hour)
	if _, err := proc.Wait(); err != nil {
		t.Fatal(err)
	}
	proc.mu.Lock()
	pending := proc.killTimer != nil
	proc.mu.Unlock()
	if pending {
		t.Fatal("completed process retained its kill timer")
	}
	proc.KillAfter(time.Hour)
	proc.mu.Lock()
	defer proc.mu.Unlock()
	if proc.killTimer != nil {
		t.Fatal("completed process accepted another kill timer")
	}
}
