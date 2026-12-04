package processtest

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/goforj/process"
)

// TestCommandResponses stays deterministic under concurrent groups and preserves FIFO fallback.
func TestCommandResponses(t *testing.T) {
	var fake Fake
	args := []string{"one"}
	fake.Respond("tool", args, process.Result{Stdout: "first"})
	args[0] = "changed"
	fake.Respond("tool", []string{"one"}, process.Result{Stdout: "next"})
	fake.Respond("other", nil, process.Result{Stdout: "second"})
	fake.Queue(process.Result{Stdout: "fallback"})
	results, err := process.NewGroup(2).Using(&fake).Run(nil, process.Invocation{Name: "tool", Args: []string{"one"}}, process.Invocation{Name: "other"})
	if err != nil || results[0].Stdout != "first" || results[1].Stdout != "second" {
		t.Fatal(results, err)
	}
	if r, err := fake.Run(nil, "tool", "one"); err != nil || r.Stdout != "next" {
		t.Fatal(r, err)
	}
	if _, err := fake.Run(nil, "tool", "one"); !errors.Is(err, ErrUnexpectedCommand) {
		t.Fatal(err)
	}
	if r, err := fake.Run(nil, "unmatched"); err != nil || r.Stdout != "fallback" {
		t.Fatal(r, err)
	}
}

// TestCommandStartupResponses separates matching start queues and rejects exhaustion.
func TestCommandStartupResponses(t *testing.T) {
	var fake Fake
	child := new(Child)
	fake.Respond("worker", nil, process.Result{Stdout: "run"})
	fake.RespondStart("worker", nil, child, nil)
	fake.QueueStart(new(Child), nil)
	running, err := fake.Start(nil, "worker")
	if err != nil {
		t.Fatal(err)
	}
	child.Complete(process.Result{Stdout: "done"})
	if r, err := running.Wait(); err != nil || r.Stdout != "done" {
		t.Fatal(r, err)
	}
	if _, err := fake.Start(nil, "worker"); !errors.Is(err, ErrUnexpectedCommand) {
		t.Fatal(err)
	}
	if fallback, err := fake.Start(nil, "fallback"); err != nil {
		t.Fatal(err)
	} else {
		_ = fallback.Terminate()
	}
	if r, err := fake.Run(nil, "worker"); err != nil || r.Stdout != "run" {
		t.Fatal(r, err)
	}
}

// TestObservedChild shares native history, marker, and lifecycle semantics without a program.
func TestObservedChild(t *testing.T) {
	child := NewChild(4)
	if err := child.Emit(process.OutputChunk{Stream: process.StdoutStream, Text: "rea"}); err != nil {
		t.Fatal(err)
	}
	if err := child.Emit(process.OutputChunk{Stream: process.StdoutStream, Text: "d"}); err != nil {
		t.Fatal(err)
	}
	if err := child.WaitForOutput(nil, "read"); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, err := range child.Chunks(nil) {
		if err != nil {
			t.Fatal(err)
		}
		count++
		if count == 2 {
			break
		}
	}
	if !child.Complete(process.Result{Stdout: "read"}) {
		t.Fatal("completion failed")
	}
	if err := child.Emit(process.OutputChunk{}); !errors.Is(err, os.ErrProcessDone) {
		t.Fatal(err)
	}
	if err := NewChild(0).Emit(process.OutputChunk{}); !errors.Is(err, process.ErrOutputUnavailable) {
		t.Fatal(err)
	}
	trimmed := NewChild(2)
	if err := trimmed.Emit(process.OutputChunk{Stage: 1, Stream: process.StderrStream, Text: "large"}); err != nil {
		t.Fatal(err)
	}
	if err := trimmed.WaitForOutput(nil, "x"); !errors.Is(err, process.ErrOutputLost) {
		t.Fatal(err)
	}
	trimmed.Complete(process.Result{})
}

// TestFakeStop supports graceful completion, escalation, and independent stop cancellation.
func TestFakeStop(t *testing.T) {
	completed := new(Child)
	completed.Complete(process.Result{Stdout: "done"})
	if r, err := completed.Stop(nil, time.Second); err != nil || r.Stdout != "done" {
		t.Fatal(r, err)
	}
	for _, grace := range []time.Duration{0, time.Millisecond} {
		child := new(Child)
		if r, err := child.Stop(nil, grace); err != nil || r.ExitCode != -1 {
			t.Fatal(r, err)
		}
	}
	if gracefulStop {
		child := new(Child)
		go func() { time.Sleep(5 * time.Millisecond); child.Complete(process.Result{Stdout: "graceful"}) }()
		if r, err := child.Stop(nil, time.Second); err != nil || r.Stdout != "graceful" {
			t.Fatal(r, err)
		}
	}
	for _, already := range []bool{false, true} {
		if !already && !gracefulStop {
			continue
		}
		child := new(Child)
		ctx, cancel := context.WithCancel(context.Background())
		if already {
			cancel()
		} else {
			go func() { time.Sleep(5 * time.Millisecond); cancel() }()
		}
		if r, err := child.Stop(ctx, time.Second); !errors.Is(err, context.Canceled) || r.Err != err {
			t.Fatal(r, err)
		}
	}
}
