package process

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"testing/synctest"
	"time"
	"weak"
)

// TestCmdDeadlineCleanup releases every stage's timer without changing the recorded outcome.
func TestCmdDeadlineCleanup(t *testing.T) {
	for _, mode := range []string{"success", "pipeline", "exit", "startup", "partial-startup", "overflow", "canceled", "expired"} {
		t.Run(mode, func(t *testing.T) {
			parent, cancel := context.WithCancel(context.Background())
			defer cancel()
			cmd := helperCommand("echo", "ready").WithContext(parent).WithTimeout(time.Hour)
			switch mode {
			case "exit":
				cmd = helperCommand("exit", "7").WithContext(parent).WithTimeout(time.Hour)
			case "startup":
				cmd.name = "process-missing-deadline-test-program"
			case "pipeline":
				cmd = helperPipe(cmd, "cat").WithContext(parent).WithDeadline(time.Now().Add(time.Hour))
			case "partial-startup":
				cmd = helperPipe(cmd, "cat").WithContext(parent).WithDeadline(time.Now().Add(time.Hour))
				cmd.name = "process-missing-deadline-test-program"
			case "overflow":
				cmd.OutputLimit(1)
			case "canceled":
				cancel()
			case "expired":
				cmd.WithDeadline(time.Time{})
			}
			pipe := cmd.newPipeline(false, nil)
			pipe.start()
			pipe.wait()
			for _, stage := range pipe.stages {
				if !errors.Is(stage.context.Err(), context.Canceled) && !errors.Is(stage.context.Err(), context.DeadlineExceeded) {
					t.Fatalf("stage context remains live: %v", stage.context.Err())
				}
			}
			result, _ := pipe.primaryResult(pipeStrict)
			if mode == "success" || mode == "pipeline" || mode == "exit" {
				if result.Err != nil || pipe.stages[0].contextErr != nil {
					t.Fatalf("cleanup changed execution outcome: %+v", result)
				}
			} else if result.Err == nil {
				t.Fatal("expected execution failure")
			}
			if mode != "canceled" && parent.Err() != nil {
				t.Fatalf("cleanup canceled caller context: %v", parent.Err())
			}
		})
	}
}

// TestCmdDeadlineReuse preserves the original absolute deadline across successful executions.
func TestCmdDeadlineReuse(t *testing.T) {
	for _, configure := range []func(*Cmd) *Cmd{
		func(cmd *Cmd) *Cmd { return cmd.WithTimeout(time.Minute) },
		func(cmd *Cmd) *Cmd { return cmd.WithDeadline(time.Now().Add(time.Minute)) },
	} {
		cmd := configure(helperCommand("echo", "ready"))
		deadline := cmd.deadline
		for range 2 {
			result, err := cmd.Run()
			if err != nil || result.Stdout != "ready" || cmd.deadline != deadline {
				t.Fatalf("reused command lost its deadline or outcome: %+v, %v", result, err)
			}
		}
		result, err := cmd.Start().Wait()
		if err != nil || result.Stdout != "ready" {
			t.Fatalf("background reuse: %+v, %v", result, err)
		}
	}
}

// TestCmdDeadlineBudget keeps configuration time and replacement semantics independent of timer ownership.
func TestCmdDeadlineBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		parent, cancel := context.WithCancel(context.Background())
		defer cancel()
		cmd := Command("unused").WithContext(parent).WithTimeout(time.Second)
		deadline := cmd.deadline
		time.Sleep(2 * time.Second)
		ctx, release := cmd.executionContext()
		if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
			t.Fatal("configuration-time budget restarted at execution")
		}
		release()
		cmd.WithDeadline(time.Now().Add(time.Second))
		ctx, release = cmd.executionContext()
		if ctx.Err() != nil || !cmd.deadline.After(deadline) {
			t.Fatal("replacement retained the old expired budget")
		}
		cancel()
		if !errors.Is(ctx.Err(), context.Canceled) {
			t.Fatal("replacement lost its original parent")
		}
		release()
		for _, duration := range []time.Duration{0, -time.Second} {
			cmd.WithContext(nil).WithTimeout(duration)
			ctx, release = cmd.executionContext()
			if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
				t.Fatalf("nonpositive budget %v allowed execution", duration)
			}
			release()
		}
		cmd.WithContext(context.Background())
		ctx, release = cmd.executionContext()
		if release != nil || ctx.Err() != nil || cmd.hasDeadline {
			t.Fatal("WithContext did not remove the configured deadline")
		}
	})
}

// deadlinePayload holds caller data large enough to avoid tiny-allocation reachability rules.
type deadlinePayload [64 << 10]byte

// deadlinePayloadKey isolates this test's caller value.
type deadlinePayloadKey struct{}

// completedDeadlinePayload discards all command references before the reachability assertion.
func completedDeadlinePayload(t *testing.T, mode string) weak.Pointer[deadlinePayload] {
	t.Helper()
	payload := new(deadlinePayload)
	pointer := weak.Make(payload)
	ctx := context.WithValue(context.Background(), deadlinePayloadKey{}, payload)
	cmd := helperCommand("echo", "ready").WithContext(ctx).WithTimeout(24 * time.Hour)
	if mode == "deadline" {
		cmd.WithDeadline(time.Now().Add(24 * time.Hour))
	}
	if mode != "unexecuted" {
		var err error
		if mode == "background" {
			_, err = cmd.Start().Wait()
		} else {
			_, err = cmd.Run()
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return pointer
}

// deadlinePayloadAlive keeps temporary strong references out of the collector's caller frame.
func deadlinePayloadAlive(pointer weak.Pointer[deadlinePayload]) bool {
	return pointer.Value() != nil
}

// TestCmdDeadlineCallerRetention releases caller values after builders and completed commands are discarded.
func TestCmdDeadlineCallerRetention(t *testing.T) {
	for _, mode := range []string{"unexecuted", "timeout", "deadline", "background"} {
		t.Run(mode, func(t *testing.T) {
			pointer := completedDeadlinePayload(t, mode)
			until := time.Now().Add(5 * time.Second)
			for {
				runtime.GC()
				if !deadlinePayloadAlive(pointer) {
					break
				}
				if time.Now().After(until) {
					t.Fatal("discarded command still retains caller data")
				}
				time.Sleep(10 * time.Millisecond)
			}
		})
	}
}
