//go:build unix

package process

import (
	"context"
	"errors"
	"os/exec"
	"testing"
	"time"
)

// TestRunnerWaitDelayBoundsInheritedPipes reproduces a surviving descendant holding stdout open.
func TestRunnerWaitDelayBoundsInheritedPipes(t *testing.T) {
	start := time.Now()
	result, err := NewRunner().Timeout(500*time.Millisecond).WaitDelay(100*time.Millisecond).
		Run(context.Background(), "sh", "-c", "sleep 2 & echo ready; wait")
	var timeout *TimeoutError
	if !errors.As(err, &timeout) || result.Stdout != "ready\n" {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if time.Since(start) > 1500*time.Millisecond {
		t.Fatal("cancellation waited for the descendant's inherited pipe")
	}
}

// TestRunnerWaitDelayReportsIncompleteOutput distinguishes successful child exit from a pipe-drain failure.
func TestRunnerWaitDelayReportsIncompleteOutput(t *testing.T) {
	result, err := NewRunner().WaitDelay(100*time.Millisecond).
		Run(nil, "sh", "-c", "sleep 1 & echo ready")
	if !errors.Is(err, exec.ErrWaitDelay) || result.ExitCode != 0 || result.Stdout != "ready\n" || result.Err != err {
		t.Fatalf("drain result = %+v, %v", result, err)
	}
}
