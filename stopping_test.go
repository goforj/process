package process

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"
)

// TestStopLifecycle returns collected results for completed, terminated, and graceful processes.
func TestStopLifecycle(t *testing.T) {
	for _, grace := range []time.Duration{0, 20 * time.Millisecond} {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		proc := helperCommand("emit-hold", "ready").ObserveOutput(1024).Start()
		if err := proc.WaitForOutput(ctx, "ready"); err != nil {
			cancel()
			t.Fatal(err)
		}
		result, err := proc.Stop(ctx, grace)
		cancel()
		if err != nil || result.Stdout != "ready" || result.ExitCode == 0 {
			t.Fatal(result, err)
		}
		if repeated, err := proc.Stop(nil, time.Second); err != nil || repeated.Stdout != result.Stdout {
			t.Fatal(repeated, err)
		}
	}
	var empty *Process
	if _, err := empty.Stop(nil, 0); err == nil {
		t.Fatal("unstarted process accepted")
	}
	if _, err := new(Process).Stop(nil, 0); err == nil {
		t.Fatal("zero process accepted")
	}
	proc := helperCommand("emit-hold", "ready").Start()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if result, err := proc.Stop(ctx, time.Second); !errors.Is(err, context.Canceled) || result.Err != err {
		t.Fatal(result, err)
	}
	_, _ = proc.Wait()
}

// blockingSink models a writer whose lifetime must be managed by its owner.
type blockingSink struct {
	ready   chan struct{}
	release chan struct{}
	once    sync.Once
}

// Write waits for explicit release after reporting that the child produced output.
func (s *blockingSink) Write(p []byte) (int, error) {
	s.once.Do(func() { close(s.ready) })
	<-s.release
	return len(p), nil
}

// TestStopContextBoundsBlockedCollection leaves final collection available after writer release.
func TestStopContextBoundsBlockedCollection(t *testing.T) {
	for _, grace := range []time.Duration{0, time.Second} {
		sink := blockingSink{ready: make(chan struct{}), release: make(chan struct{})}
		proc := helperCommand("emit-hold", "ready").StdoutWriter(&sink).Start()
		<-sink.ready
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		result, err := proc.Stop(ctx, grace)
		cancel()
		close(sink.release)
		_, _ = proc.Wait()
		if !errors.Is(err, context.DeadlineExceeded) || result.Err != err {
			t.Fatal(result, err)
		}
	}
}

// TestStopControlFailures reports failed signal and escalation operations without an unbounded wait.
func TestStopControlFailures(t *testing.T) {
	failure := errors.New("native signal failed")
	for _, mode := range []string{"signal", "kill", "escalate", "done-race"} {
		tree := &stopTree{failure: failure, mode: mode}
		proc := &Process{done: make(chan struct{}), pipeline: &pipeline{stages: []*stage{{cmd: &exec.Cmd{Process: &os.Process{}}, tree: tree}}}}
		grace := time.Millisecond
		if mode == "kill" {
			grace = 0
		}
		if mode == "done-race" {
			go func() { time.Sleep(5 * time.Millisecond); proc.finish(Result{Stdout: "complete"}) }()
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		_, err := proc.Stop(ctx, grace)
		cancel()
		if mode == "done-race" {
			if err != nil {
				t.Fatal(err)
			}
		} else if !errors.Is(err, failure) {
			t.Fatal(mode, err)
		}
	}
}

// stopTree isolates native-control failures without launching or signaling an OS process.
type stopTree struct {
	failure error
	mode    string
}

// started satisfies process ownership setup for the shutdown fixture.
func (s *stopTree) started(*os.Process) error { return nil }

// wait leaves lifecycle completion under the test's control.
func (s *stopTree) wait() error { return nil }

// signal distinguishes graceful failure from later escalation.
func (s *stopTree) signal(sig os.Signal) error {
	if s.mode == "done-race" {
		return os.ErrProcessDone
	}
	if s.mode == "signal" || sig == os.Kill {
		return s.failure
	}
	return nil
}

// kill returns the simulated forceful-control failure.
func (s *stopTree) kill() error { return s.failure }

// allowGrace satisfies the ownership contract without sleeping.
func (s *stopTree) allowGrace(time.Time) {}

// close has no handles to release in the control fixture.
func (s *stopTree) close() error { return nil }

// TestStopCancellationRetainsControlFailure preserves both cancellation and a failed kill.
func TestStopCancellationRetainsControlFailure(t *testing.T) {
	failure := errors.New("kill denied")
	for _, done := range []bool{false, true} {
		mode := "signal"
		if done {
			mode = "done-race"
		}
		tree := &stopTree{failure: failure, mode: mode}
		proc := &Process{done: make(chan struct{}), pipeline: &pipeline{stages: []*stage{{cmd: &exec.Cmd{Process: &os.Process{}}, tree: tree}}}}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := proc.Stop(ctx, 0)
		if !errors.Is(err, context.Canceled) || (!done && !errors.Is(err, failure)) {
			t.Fatal(err)
		}
	}
}

// TestStopRetainsLaterStageFailures ignores only finished stages, never a later control failure.
func TestStopRetainsLaterStageFailures(t *testing.T) {
	failure := errors.New("live stage kill denied")
	for _, grace := range []time.Duration{0, time.Second} {
		proc := &Process{done: make(chan struct{}), pipeline: &pipeline{stages: []*stage{
			{cmd: &exec.Cmd{Process: &os.Process{}}, tree: &stopTree{mode: "done-race"}},
			{cmd: &exec.Cmd{Process: &os.Process{}}, tree: &stopTree{mode: "signal", failure: failure}},
		}}}
		if _, err := proc.Stop(nil, grace); !errors.Is(err, failure) {
			t.Fatal(err)
		}
	}
}

// TestGracefulShutdownReportsEscalationFailure returns a control error instead of waiting forever.
func TestGracefulShutdownReportsEscalationFailure(t *testing.T) {
	failure := errors.New("escalation denied")
	proc := &Process{done: make(chan struct{}), pipeline: &pipeline{stages: []*stage{{cmd: &exec.Cmd{Process: &os.Process{}}, tree: &stopTree{mode: "escalate", failure: failure}}}}}
	done := make(chan error, 1)
	go func() { done <- proc.GracefulShutdown(os.Interrupt, time.Millisecond) }()
	select {
	case err := <-done:
		if !errors.Is(err, failure) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		proc.finish(Result{})
		<-done
		t.Fatal("shutdown ignored failed escalation")
	}
}
