package processtest

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/goforj/process"
)

// assertionRecorder collects expected assertion failures without failing its parent test.
type assertionRecorder struct{ failures []string }

// Helper implements the assertion reporting contract.
func (*assertionRecorder) Helper() {}

// Errorf retains the diagnostic for inspection.
func (r *assertionRecorder) Errorf(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
}

// TestAssertions verifies success, failure, order, counts, argument boundaries, and safe diagnostics.
func TestAssertions(t *testing.T) {
	var fake Fake
	fake.AssertNothingRan(t)
	recorder := new(assertionRecorder)
	fake.AssertRan(recorder, "missing")
	fake.AssertRanWhere(recorder, nil)
	fake.Queue(process.Result{}, process.Result{}, process.Result{})
	fake.Run(context.Background(), "tool", "two words")
	fake.Run(context.Background(), "tool", "two", "words")
	fake.Run(context.Background(), "tool", "two words")
	fake.AssertRan(t, "tool", "two words")
	fake.AssertNotRan(t, "other")
	fake.AssertRanTimes(t, 2, "tool", "two words")
	fake.AssertRanWhere(t, func(call RecordedCall) bool { return call.Name == "tool" })
	fake.AssertRanInOrder(t, Call{Name: "tool", Args: []string{"two words"}}, Call{Name: "tool", Args: []string{"two", "words"}}, Call{Name: "tool", Args: []string{"two words"}})
	fake.AssertNothingRan(recorder)
	fake.AssertNotRan(recorder, "tool", "two words")
	fake.AssertRanTimes(recorder, -1, "tool")
	fake.AssertRanInOrder(recorder, Call{Name: "tool"})
	fake.AssertRanWhere(recorder, func(call RecordedCall) bool { call.Args[0] = "mutated"; return false })
	if len(recorder.failures) != 7 {
		t.Fatal(recorder.failures)
	}
	if !strings.Contains(recorder.failures[0], `"missing"`) || !strings.Contains(recorder.failures[3], `["two words"]`) {
		t.Fatal(recorder.failures)
	}
	if fake.Calls()[0].Args[0] != "two words" {
		t.Fatal("predicate mutated recorded arguments")
	}
	var started Fake
	child := new(Child)
	child.Complete(process.Result{})
	started.QueueStart(child, nil)
	started.Start(context.Background(), "worker")
	started.AssertRan(t, "worker")
}

// TestRespondFunc checks queue precedence, repeated callbacks, cancellation, errors, and lock reentry.
func TestRespondFunc(t *testing.T) {
	var fake Fake
	failure := errors.New("scripted")
	fake.Respond("tool", []string{"original"}, process.Result{Stdout: "queued"})
	fake.RespondFunc("tool", []string{"original"}, func(ctx context.Context, call RecordedCall) process.Result {
		fake.Calls()
		fake.Queue(process.Result{Stdout: "fallback"})
		call.Args[0] = "changed"
		return process.Result{Err: failure, ExitCode: 3}
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := fake.Run(ctx, "tool", "original"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if result, err := fake.Run(nil, "tool", "original"); err != nil || result.Stdout != "queued" {
		t.Fatal(result, err)
	}
	for range 2 {
		if result, err := fake.Run(context.Background(), "tool", "original"); !errors.Is(err, failure) || result.ExitCode != 3 {
			t.Fatal(result, err)
		}
	}
	fake.RespondFunc("tool", []string{"original"}, nil)
	if _, err := fake.Run(nil, "tool", "original"); !errors.Is(err, ErrUnexpectedCommand) {
		t.Fatal(err)
	}
	if result, err := fake.Run(nil, "other"); err != nil || result.Stdout != "fallback" {
		t.Fatal(result, err)
	}
	if fake.Calls()[2].Args[0] != "original" {
		t.Fatal("callback mutated recording")
	}
}

// TestConfiguredExecutorOwnership checks policy recording without simulating native execution.
func TestConfiguredExecutorOwnership(t *testing.T) {
	var fake Fake
	runner := process.Env("TOKEN", "secret").UnsetEnv("REMOVE").Input("sensitive").Timeout(time.Second).CheckExit()
	executor := fake.Executor(runner)
	fake.RespondFunc("tool", nil, func(ctx context.Context, call RecordedCall) process.Result {
		if call.Settings == nil || call.Settings.Input != "sensitive" {
			t.Error("missing policy")
		}
		call.Settings.Env["TOKEN"] = "changed"
		call.Settings.UnsetEnv[0] = "changed"
		return process.Result{ExitCode: 7}
	})
	for range 2 {
		result, err := executor.Run(nil, "tool")
		if err != nil || result.ExitCode != 7 {
			t.Fatal(result, err)
		}
	}
	calls := fake.Records()
	if calls[0].Settings.Env["TOKEN"] != "secret" || calls[1].Settings.UnsetEnv[0] != "REMOVE" {
		t.Fatal("callback mutated settings")
	}
	calls[0].Settings.Env["TOKEN"] = "external"
	calls[0].Settings.UnsetEnv[0] = "external"
	calls[0].Settings.Input = "external"
	if fake.Records()[0].Settings.Input != "sensitive" || fake.Records()[0].Settings.Env["TOKEN"] != "secret" {
		t.Fatal("snapshot mutated recording")
	}
	fake.AssertRanWhere(t, func(call RecordedCall) bool { return call.Settings.Timeout == time.Second && call.Settings.CheckExit })
	recorder := new(assertionRecorder)
	fake.AssertRanWhere(recorder, func(RecordedCall) bool { return false })
	if strings.Contains(recorder.failures[0], "secret") || strings.Contains(recorder.failures[0], "sensitive") {
		t.Fatal("diagnostic exposed settings")
	}
	fake.Queue(process.Result{})
	fake.Run(nil, "direct")
	if fake.Records()[2].Settings != nil {
		t.Fatal("direct call gained settings")
	}
}

// TestRespondFuncConcurrent checks concurrent callbacks, snapshots, and bound executors.
func TestRespondFuncConcurrent(t *testing.T) {
	var fake Fake
	fake.RespondFunc("tool", nil, func(ctx context.Context, call RecordedCall) process.Result {
		fake.Calls()
		return process.Result{Stdout: call.Settings.Input}
	})
	var workers sync.WaitGroup
	for i := range 20 {
		workers.Go(func() {
			input := fmt.Sprint(i)
			result, err := fake.Executor(process.Input(input)).Run(nil, "tool")
			if err != nil || result.Stdout != input {
				t.Error(result, err)
			}
		})
	}
	workers.Wait()
	fake.AssertRanTimes(t, 20, "tool")
}

// TestRespondFuncCancellation propagates the invocation context into a waiting answer.
func TestRespondFuncCancellation(t *testing.T) {
	var fake Fake
	entered := make(chan struct{})
	fake.RespondFunc("wait", nil, func(ctx context.Context, call RecordedCall) process.Result {
		close(entered)
		<-ctx.Done()
		return process.Result{ExitCode: -1, Err: ctx.Err()}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := fake.Run(ctx, "wait"); done <- err }()
	<-entered
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	fake.AssertRanInOrder(t, Call{"wait", nil})
}

// TestAssertionOrderRejectsReversedCalls distinguishes order from membership.
func TestAssertionOrderRejectsReversedCalls(t *testing.T) {
	var fake Fake
	fake.Queue(process.Result{}, process.Result{})
	fake.Run(nil, "first")
	fake.Run(nil, "second")
	recorder := new(assertionRecorder)
	if fake.AssertRanInOrder(recorder, Call{Name: "second"}, Call{Name: "first"}) || len(recorder.failures) != 1 {
		t.Fatal("reversed calls passed")
	}
}

// TestAssertionDiagnosticsUseInspectedSnapshot excludes calls recorded during predicate evaluation.
func TestAssertionDiagnosticsUseInspectedSnapshot(t *testing.T) {
	var fake Fake
	fake.Queue(process.Result{}, process.Result{})
	if _, err := fake.Run(nil, "initial"); err != nil {
		t.Fatal(err)
	}
	recorder := new(assertionRecorder)
	if fake.AssertRanWhere(recorder, func(call RecordedCall) bool {
		if _, err := fake.Run(nil, "late"); err != nil {
			t.Fatal(err)
		}
		return call.Name == "late"
	}) {
		t.Fatal("assertion matched a call outside its snapshot")
	}
	if len(recorder.failures) != 1 || !strings.Contains(recorder.failures[0], `"initial"`) || strings.Contains(recorder.failures[0], `"late"`) {
		t.Fatal(recorder.failures)
	}
	fake.AssertRan(t, "late")
}
