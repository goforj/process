package process

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"
)

// stubProcessTree injects ownership failures while standard os/exec still starts and reaps the child.
type stubProcessTree struct {
	startError  error
	waitError   error
	closeError  error
	signalError error
	onStart     func()
	onClose     func()
	kills       atomic.Int32
	closes      atomic.Int32
	deadline    time.Time
}

// started injects assignment failure after the operating system creates a child.
func (s *stubProcessTree) started(*os.Process) error {
	if s.onStart != nil {
		s.onStart()
	}
	return s.startError
}

// wait injects native observation or cleanup failure before ordinary reaping.
func (s *stubProcessTree) wait() error { return s.waitError }

// signal records forceful operations and preserves an injected soft-signal error.
func (s *stubProcessTree) signal(sig os.Signal) error {
	if sig == os.Kill {
		return s.kill()
	}
	return s.signalError
}

// kill records cleanup on partial startup.
func (s *stubProcessTree) kill() error { s.kills.Add(1); return nil }

// allowGrace retains the requested reservation for shutdown policy assertions.
func (s *stubProcessTree) allowGrace(until time.Time) { s.deadline = until }

// close records ownership release even for stages that never started.
func (s *stubProcessTree) close() error {
	if s.onClose != nil {
		s.onClose()
	}
	s.closes.Add(1)
	return s.closeError
}

// TestProcessTreeFailureResults keeps startup, cancellation, observation, and close errors visible.
func TestProcessTreeFailureResults(t *testing.T) {
	original := newProcessTreeFunc
	t.Cleanup(func() { newProcessTreeFunc = original })
	failure := errors.New("native ownership failure")
	for _, mode := range []string{"setup", "start", "canceled-start", "wait", "close"} {
		t.Run(mode, func(t *testing.T) {
			scope := &stubProcessTree{}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch mode {
			case "start":
				scope.startError = failure
			case "canceled-start":
				scope.startError = failure
				scope.onStart = cancel
			case "wait":
				scope.waitError = failure
			case "close":
				scope.closeError = failure
			}
			newProcessTreeFunc = func(cmd *exec.Cmd) (processTree, error) {
				if mode == "start" || mode == "canceled-start" {
					scope.onClose = func() {
						if cmd.ProcessState != nil {
							t.Error("scope remained signalable after the leader was reaped")
						}
					}
				}
				if mode == "setup" {
					return nil, failure
				}
				return scope, nil
			}
			result, err := helperCommand("echo", "owned").WithProcessTree().WithContext(ctx).Run()
			want := failure
			if mode == "canceled-start" {
				want = context.Canceled
			}
			if !errors.Is(err, want) || result.Err != err {
				t.Fatalf("%s: %+v, %v", mode, result, err)
			}
			if mode != "setup" && scope.closes.Load() != 1 {
				t.Fatal("scope not released")
			}
			if mode == "start" && scope.kills.Load() != 1 {
				t.Fatal("assignment failure did not terminate ownership scope")
			}
		})
	}
}

// TestProcessTreePipelineStartupReleasesEveryScope cleans started and unstarted stages after a partial launch.
func TestProcessTreePipelineStartupReleasesEveryScope(t *testing.T) {
	original := newProcessTreeFunc
	t.Cleanup(func() { newProcessTreeFunc = original })
	var scopes []*stubProcessTree
	newProcessTreeFunc = func(*exec.Cmd) (processTree, error) {
		s := &stubProcessTree{}
		scopes = append(scopes, s)
		return s, nil
	}
	cmd := helperCommand("sleep", "1000").WithProcessTree().Pipe("process-not-installed-test")
	cmd = helperPipe(cmd, "cat")
	if _, err := cmd.Run(); err == nil {
		t.Fatal("partial pipeline succeeded")
	}
	if len(scopes) != 3 || scopes[0].kills.Load() != 1 {
		t.Fatal("started stage not terminated")
	}
	for _, s := range scopes {
		if s.closes.Load() != 1 {
			t.Fatal("ownership scope leaked")
		}
	}
}

// TestProcessTreeGracefulErrors releases a reservation when a platform rejects the requested signal.
func TestProcessTreeGracefulErrors(t *testing.T) {
	failure := errors.New("unsupported signal")
	scope := &stubProcessTree{signalError: failure}
	process := &Process{pipeline: &pipeline{stages: []*stage{{cmd: &exec.Cmd{Process: &os.Process{Pid: 123}}, tree: scope}, {cmd: &exec.Cmd{}}}}, done: make(chan struct{})}
	if err := process.GracefulShutdown(os.Interrupt, time.Second); !errors.Is(err, failure) || !scope.deadline.IsZero() {
		t.Fatalf("reservation after failure: %v, %v", scope.deadline, err)
	}
	// An already-finished stage must not hide a later stage's real failure.
	finished := &stubProcessTree{signalError: os.ErrProcessDone}
	process.pipeline.stages = append([]*stage{{cmd: &exec.Cmd{Process: &os.Process{Pid: 456}}, tree: finished}}, process.pipeline.stages...)
	if err := process.GracefulShutdown(os.Interrupt, time.Second); !errors.Is(err, failure) {
		t.Fatalf("later signal failure hidden: %v", err)
	}
	scope.signalError = os.ErrProcessDone
	close(process.done)
	if err := process.GracefulShutdown(os.Interrupt, time.Second); err != nil {
		t.Fatal(err)
	}
}

// TestTreeGraceWaiting covers elapsed deadlines, normal expiry, and forced cancellation.
func TestTreeGraceWaiting(t *testing.T) {
	waitTreeGrace(time.Now().Add(-time.Second), make(chan struct{}))
	waitTreeGrace(time.Now().Add(time.Millisecond), make(chan struct{}))
	force := make(chan struct{})
	close(force)
	waitTreeGrace(time.Now().Add(time.Hour), force)
}

// TestProcessTreeDownstreamAssignmentFailure checks that a failed consumer
// cannot wait forever for stdin from a producer that has yet to be reaped.
func TestProcessTreeDownstreamAssignmentFailure(t *testing.T) {
	original := newProcessTreeFunc
	t.Cleanup(func() { newProcessTreeFunc = original })
	failure := errors.New("consumer assignment failed")
	producer := &stubProcessTree{}
	consumer := &stubProcessTree{startError: failure}
	scopes := []*stubProcessTree{producer, consumer}
	newProcessTreeFunc = func(*exec.Cmd) (processTree, error) {
		scope := scopes[0]
		scopes = scopes[1:]
		return scope, nil
	}
	cmd := helperPipe(helperCommand("sleep", "50").WithProcessTree(), "cat")
	pipe := cmd.newPipeline(false, nil)
	done := make(chan struct{})
	go func() { pipe.start(); pipe.wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = pipe.stages[1].pipeReader.Close()
		<-done
		t.Fatal("startup blocked waiting for the consumer stdin copier")
	}
	if !errors.Is(pipe.startErr, failure) || producer.kills.Load() != 1 || consumer.closes.Load() != 1 {
		t.Fatalf("start error %v, producer kills %d, consumer closes %d", pipe.startErr, producer.kills.Load(), consumer.closes.Load())
	}
}
