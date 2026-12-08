package processtest

import (
	"fmt"
	"slices"
	"strings"
)

// TestingT is the portion of testing.T used by fake assertions.
type TestingT interface {
	// Helper marks assertion frames as test helpers.
	Helper()
	// Errorf reports a nonfatal test failure.
	Errorf(string, ...any)
}

// AssertRan reports whether an exact executable and argument list was recorded.
func (f *Fake) AssertRan(t TestingT, name string, args ...string) bool {
	t.Helper()
	calls := f.Calls()
	for _, call := range calls {
		if matches(call, Call{Name: name, Args: args}) {
			return true
		}
	}
	return assertCalls(t, false, fmt.Sprintf("expected %q %q to run", name, args), calls)
}

// AssertNotRan reports whether an exact executable and argument list was absent.
func (f *Fake) AssertNotRan(t TestingT, name string, args ...string) bool {
	t.Helper()
	return f.AssertRanTimes(t, 0, name, args...)
}

// AssertRanTimes checks the number of exact executable and argument matches.
func (f *Fake) AssertRanTimes(t TestingT, count int, name string, args ...string) bool {
	t.Helper()
	calls := f.Calls()
	got := 0
	for _, call := range calls {
		if matches(call, Call{Name: name, Args: args}) {
			got++
		}
	}
	return assertCalls(t, count >= 0 && got == count, fmt.Sprintf("expected %q %q %d times, recorded %d", name, args, count, got), calls)
}

// AssertNothingRan checks that no Run or Start invocation was recorded.
func (f *Fake) AssertNothingRan(t TestingT) bool {
	t.Helper()
	calls := f.Calls()
	return assertCalls(t, len(calls) == 0, "expected no process calls", calls)
}

// AssertRanInOrder checks the complete recorded sequence, including its length.
// Concurrent calls are recorded in lock acquisition order, not completion order.
// Settings are ignored; use AssertRanWhere to inspect policy.
func (f *Fake) AssertRanInOrder(t TestingT, expected ...Call) bool {
	t.Helper()
	calls := f.Calls()
	return assertCalls(t, slices.EqualFunc(calls, expected, matches), "expected complete call sequence: "+describeCalls(expected), calls)
}

// AssertRanWhere checks whether a predicate accepts any recorded call.
// The predicate receives independent snapshots and runs without the fake's lock.
// A nil predicate fails. Diagnostics omit settings, which may contain secrets.
func (f *Fake) AssertRanWhere(t TestingT, predicate func(RecordedCall) bool) bool {
	t.Helper()
	calls := f.Records()
	if predicate != nil {
		for _, call := range calls {
			if predicate(cloneRecordedCall(call)) {
				return true
			}
		}
	}
	recorded := make([]Call, len(calls))
	for i, call := range calls {
		recorded[i] = call.Call
	}
	return assertCalls(t, false, "expected a recorded call matching the predicate", recorded)
}

// matches compares literal argument boundaries without interpreting shell syntax.
func matches(left, right Call) bool {
	return left.Name == right.Name && slices.Equal(left.Args, right.Args)
}

// assertCalls reports nonfatal failures while keeping configuration out of diagnostics.
func assertCalls(t TestingT, ok bool, message string, calls []Call) bool {
	t.Helper()
	if !ok {
		t.Errorf("processtest: %s; recorded: %s", message, describeCalls(calls))
	}
	return ok
}

// describeCalls quotes argument boundaries for actionable assertion failures.
func describeCalls(calls []Call) string {
	descriptions := make([]string, len(calls))
	for i, call := range calls {
		descriptions[i] = fmt.Sprintf("%q %q", call.Name, call.Args)
	}
	return "[" + strings.Join(descriptions, ", ") + "]"
}
