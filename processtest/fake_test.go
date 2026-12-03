package processtest_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/goforj/process"
	"github.com/goforj/process/processtest"
)

var _ process.Executor = (*processtest.Fake)(nil)
var _ process.Executor = process.NewRunner()

// TestFakeResponses verifies FIFO results, execution errors, and unexpected calls.
func TestFakeResponses(t *testing.T) {
	var fake processtest.Fake
	failure := errors.New("cannot start")
	responses := []process.Result{{Stdout: "first"}, {ExitCode: 7}, {Err: failure, ExitCode: -1}}
	fake.Queue(responses...)
	responses[0].Stdout = "mutated"
	for _, want := range []struct {
		output string
		code   int
		err    error
	}{{"first", 0, nil}, {"", 7, nil}, {"", -1, failure}} {
		res, err := fake.Run(context.Background(), "test-program", "arg")
		if res.Stdout != want.output || res.ExitCode != want.code || !errors.Is(err, want.err) || res.Err != err {
			t.Fatalf("response = %+v, %v", res, err)
		}
	}
	res, err := fake.Run(nil, "never-execute-this-program")
	if !errors.Is(err, processtest.ErrUnexpectedCommand) || res.Err != err || res.ExitCode != -1 {
		t.Fatalf("unexpected call = %+v, %v", res, err)
	}
}

// TestFakeOwnershipAndIsolation verifies scoped state and deep call snapshots.
func TestFakeOwnershipAndIsolation(t *testing.T) {
	var fake, other processtest.Fake
	fake.Queue(process.Result{})
	args := []string{"original"}
	_, _ = fake.Run(nil, "program", args...)
	args[0] = "caller mutation"
	calls := fake.Calls()
	if len(calls) != 1 || calls[0].Name != "program" || calls[0].Args[0] != "original" {
		t.Fatal(calls)
	}
	calls[0].Args[0] = "snapshot mutation"
	calls[0].Name = "changed"
	if got := fake.Calls(); got[0].Name != "program" || got[0].Args[0] != "original" {
		t.Fatal(got)
	}
	if len(other.Calls()) != 0 {
		t.Fatal("state leaked across instances")
	}
}

// TestFakeCancellation verifies that cancellation records a call without consuming its response.
func TestFakeCancellation(t *testing.T) {
	var fake processtest.Fake
	fake.Queue(process.Result{Stdout: "next"})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, err := fake.Run(ctx, "program")
	if !errors.Is(err, context.Canceled) || res.Err != err || res.ExitCode != -1 {
		t.Fatal(res, err)
	}
	res, err = fake.Run(nil, "program")
	if err != nil || res.Stdout != "next" || len(fake.Calls()) != 2 {
		t.Fatal(res, err)
	}
}

// TestFakeConcurrentCalls verifies that concurrent application requests do not race.
func TestFakeConcurrentCalls(t *testing.T) {
	var fake processtest.Fake
	fake.Queue(make([]process.Result, 10)...)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if _, err := fake.Run(nil, "program"); err != nil {
				t.Error(err)
			}
			_ = fake.Calls()
		})
	}
	wg.Wait()
	if len(fake.Calls()) != 10 {
		t.Fatal(fake.Calls())
	}
}
