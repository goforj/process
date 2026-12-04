package process

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// testExecutor supplies command behavior without mutating global execution state.
type testExecutor func(context.Context, string, ...string) (Result, error)

// Run delegates the test's command behavior.
func (e testExecutor) Run(ctx context.Context, name string, args ...string) (Result, error) {
	return e(ctx, name, args...)
}

// TestGroupOrderingAndBound proves bounded workers and input-ordered results despite concurrent completion.
func TestGroupOrderingAndBound(t *testing.T) {
	var active, max atomic.Int32
	started := make(chan struct{}, 8)
	release := make(chan struct{})
	executor := testExecutor(func(ctx context.Context, name string, args ...string) (Result, error) {
		n := active.Add(1)
		for old := max.Load(); n > old; old = max.Load() {
			if max.CompareAndSwap(old, n) {
				break
			}
		}
		started <- struct{}{}
		<-release
		active.Add(-1)
		if len(args) > 0 {
			args[0] = "owned"
		}
		return Result{Stdout: name}, nil
	})
	commands := make([]Invocation, 6)
	shared := []string{"original"}
	for i := range commands {
		commands[i] = Invocation{Name: strconv.Itoa(i), Args: shared}
	}
	type outcome struct {
		results []Result
		err     error
	}
	done := make(chan outcome, 1)
	go func() { res, err := NewGroup(2).Using(executor).Run(nil, commands...); done <- outcome{res, err} }()
	<-started
	<-started
	if active.Load() != 2 {
		t.Fatal("configured concurrency not reached")
	}
	close(release)
	result := <-done
	if result.err != nil || max.Load() != 2 || shared[0] != "original" {
		t.Fatalf("group bound: %d, %v", max.Load(), result.err)
	}
	for i, res := range result.results {
		if res.Stdout != strconv.Itoa(i) {
			t.Fatal(result.results)
		}
	}
}

// TestGroupFailures distinguishes ordinary exit data, execution failures, and canceled pending work.
func TestGroupFailures(t *testing.T) {
	failure := errors.New("command failed")
	base := NewGroup(1)
	failing := base.Using(testExecutor(func(context.Context, string, ...string) (Result, error) {
		return Result{Stdout: "partial", ExitCode: 3}, failure
	}))
	fast := failing.FailFast()
	if base.failFast || failing.failFast || !fast.failFast {
		t.Fatal("group configuration mutated its receiver")
	}
	results, err := fast.Run(nil, Invocation{Name: "first"}, Invocation{Name: "pending"})
	if !errors.Is(err, failure) || !errors.Is(err, context.Canceled) || results[0].Stdout != "partial" || !errors.Is(results[1].Err, context.Canceled) {
		t.Fatalf("fail fast: %+v %v", results, err)
	}
	results, err = failing.Run(nil, Invocation{Name: "one"}, Invocation{Name: "two"})
	if !errors.Is(err, failure) || len(results) != 2 || results[1].Stdout != "partial" {
		t.Fatalf("collect all: %+v %v", results, err)
	}
	data := base.Using(testExecutor(func(context.Context, string, ...string) (Result, error) { return Result{ExitCode: 7}, nil }))
	results, err = data.Run(nil, Invocation{Name: "normal nonzero"})
	if err != nil || results[0].ExitCode != 7 {
		t.Fatalf("exit data converted to failure: %+v %v", results, err)
	}
	badResult := base.Using(testExecutor(func(context.Context, string, ...string) (Result, error) { return Result{Err: failure}, nil }))
	if _, err := badResult.Run(nil, Invocation{}); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	for _, limit := range []int{0, -1} {
		if _, err := NewGroup(limit).Run(nil); err == nil {
			t.Fatal("invalid concurrency accepted")
		}
	}
	if res, err := base.Run(nil); err != nil || len(res) != 0 {
		t.Fatal(res, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := base.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if results, err := base.Run(ctx, Invocation{Name: "not run"}); !errors.Is(err, context.Canceled) || !errors.Is(results[0].Err, context.Canceled) {
		t.Fatal(results, err)
	}
}

// TestGroupCancelsRunningWork waits for every started executor before returning an aggregate error.
func TestGroupCancelsRunningWork(t *testing.T) {
	failure := errors.New("failed after peer started")
	ready := make(chan struct{})
	var exits atomic.Int32
	var once sync.Once
	executor := testExecutor(func(ctx context.Context, name string, args ...string) (Result, error) {
		if name == "fail" {
			<-ready
			return Result{}, failure
		}
		once.Do(func() { close(ready) })
		<-ctx.Done()
		exits.Add(1)
		return Result{}, ctx.Err()
	})
	results, err := NewGroup(2).Using(executor).FailFast().Run(nil, Invocation{Name: "wait"}, Invocation{Name: "fail"}, Invocation{Name: "pending"})
	if !errors.Is(err, failure) || exits.Load() != 1 || len(results) != 3 {
		t.Fatalf("running cleanup: %+v %v", results, err)
	}
}

// TestGroupRealExecution exercises default execution and injected limits through real subprocesses.
func TestGroupRealExecution(t *testing.T) {
	results, err := NewGroup(2).Run(nil, Invocation{Name: "go", Args: []string{"version"}}, Invocation{Name: "go", Args: []string{"env", "GOOS"}})
	if err != nil || !results[0].OK() || !results[1].OK() {
		t.Fatal(results, err)
	}
	cmd := helperCommand("echo", "abcdef")
	results, err = NewGroup(1).Using(testRunner().OutputLimit(2)).Run(nil, Invocation{Name: cmd.name, Args: cmd.args})
	var limit *OutputLimitError
	if !errors.As(err, &limit) || results[0].Stdout != "ab" {
		t.Fatal(results, err)
	}
}

// TestGroupErrorIdentity preserves requested command metadata and wrapped causes.
func TestGroupErrorIdentity(t *testing.T) {
	failure := errors.New("execution failed")
	executor := testExecutor(func(ctx context.Context, name string, args ...string) (Result, error) {
		args[0] = "mutated"
		return Result{}, failure
	})
	original := []string{"secret-argument"}
	results, err := NewGroup(1).Using(executor).Run(nil, Invocation{Name: "importer", Args: original})
	var invocation *InvocationError
	if !errors.As(err, &invocation) || !errors.Is(err, failure) || results[0].Err != failure {
		t.Fatal(results, err)
	}
	if invocation.Index != 0 || invocation.Command.Name != "importer" || invocation.Command.Args[0] != "secret-argument" {
		t.Fatal(invocation)
	}
	if strings.Contains(err.Error(), "secret-argument") {
		t.Fatal("arguments leaked in group error")
	}
	invocation.Command.Args[0] = "owned"
	if original[0] != "secret-argument" {
		t.Fatal("group error shared caller arguments")
	}
}
