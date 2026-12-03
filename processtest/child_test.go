package processtest

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/goforj/process"
)

// TestChildCompletion preserves the first result and supports repeated lifecycle observation.
func TestChildCompletion(t *testing.T) {
	var child Child
	if child.Done() != child.Done() {
		t.Fatal("Done channel changed")
	}
	ready := make(chan process.Result, 1)
	go func() { res, _ := child.Wait(); ready <- res }()
	select {
	case <-ready:
		t.Fatal("unfinished child returned")
	default:
	}
	failure := errors.New("worker failed")
	if !child.Complete(process.Result{Stdout: "partial", ExitCode: 3, Err: failure}) || child.Complete(process.Result{}) {
		t.Fatal("completion was not exclusive")
	}
	if result := <-ready; result.Stdout != "partial" || result.Err != failure {
		t.Fatal(result)
	}
	if result, err := child.Wait(); result.ExitCode != 3 || err != failure {
		t.Fatal(result, err)
	}
	if err := child.Terminate(); !errors.Is(err, os.ErrProcessDone) {
		t.Fatal(err)
	}
}

// TestChildConcurrentCompletion publishes one immutable result under competing callers.
func TestChildConcurrentCompletion(t *testing.T) {
	var child Child
	var won atomic.Int32
	var workers sync.WaitGroup
	for range 12 {
		workers.Go(func() {
			if child.Complete(process.Result{Stdout: "done"}) {
				won.Add(1)
			}
		})
	}
	workers.Wait()
	if result, err := child.Wait(); err != nil || result.Stdout != "done" || won.Load() != 1 {
		t.Fatal(result, err, won.Load())
	}
}

// TestFakeStartLifecycle records calls, follows cancellation, and never executes a real command.
func TestFakeStartLifecycle(t *testing.T) {
	var fake Fake
	if child, err := fake.Start(nil, "unexpected"); child != nil || !errors.Is(err, ErrUnexpectedCommand) {
		t.Fatal(child, err)
	}
	child := new(Child)
	fake.QueueStart(child, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if started, err := fake.Start(ctx, "canceled"); started != nil || !errors.Is(err, context.Canceled) {
		t.Fatal(started, err)
	}
	args := []string{"literal argument"}
	started, err := fake.Start(nil, "worker", args...)
	if err != nil || started != child {
		t.Fatal(started, err)
	}
	args[0] = "changed"
	if fake.Calls()[2].Args[0] != "literal argument" {
		t.Fatal(fake.Calls())
	}
	if err := started.Terminate(); err != nil {
		t.Fatal(err)
	}
	if result, err := started.Wait(); err != nil || result.ExitCode != -1 {
		t.Fatal(result, err)
	}
	fake.QueueStart(child, nil)
	if _, err := fake.Start(nil, "reused"); err == nil {
		t.Fatal("reused child accepted")
	}
	if len(fake.Calls()) != 4 {
		t.Fatal(fake.Calls())
	}
}

// TestFakeStartContextAndFailures separates startup errors from eventual cancellation and completion.
func TestFakeStartContextAndFailures(t *testing.T) {
	var fake Fake
	failure := errors.New("not installed")
	fake.QueueStart(nil, failure)
	if child, err := fake.Start(nil, "missing"); child != nil || !errors.Is(err, failure) {
		t.Fatal(child, err)
	}
	fake.QueueStart(nil, nil)
	if child, err := fake.Start(nil, "invalid response"); child != nil || err == nil {
		t.Fatal(child, err)
	}
	child := new(Child)
	fake.QueueStart(child, nil)
	ctx, cancel := context.WithCancel(context.Background())
	started, err := fake.Start(ctx, "worker")
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	<-started.Done()
	if result, err := started.Wait(); !errors.Is(err, context.Canceled) || result.ExitCode != -1 {
		t.Fatal(result, err)
	}
	if child.Complete(process.Result{}) {
		t.Fatal("cancellation result overwritten")
	}
	complete := new(Child)
	complete.Complete(process.Result{Stdout: "already done"})
	fake.QueueStart(complete, nil)
	started, err = fake.Start(nil, "instant")
	if err != nil {
		t.Fatal(err)
	}
	if result, err := started.Wait(); err != nil || result.Stdout != "already done" {
		t.Fatal(result, err)
	}
	active := new(Child)
	fake.QueueStart(active, nil)
	ctx, cancel = context.WithCancel(context.Background())
	started, err = fake.Start(ctx, "completed first")
	if err != nil {
		t.Fatal(err)
	}
	active.Complete(process.Result{Stdout: "first"})
	cancel()
	if result, err := started.Wait(); err != nil || result.Stdout != "first" {
		t.Fatal(result, err)
	}
}
