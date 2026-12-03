package process

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestRunnerWaitDelayBoundsInheritedPipes reproduces a surviving descendant holding stdout open.
func TestRunnerWaitDelayBoundsInheritedPipes(t *testing.T) {
	start := time.Now()
	result, err := testRunner().Timeout(500*time.Millisecond).WaitDelay(100*time.Millisecond).
		Run(context.Background(), os.Args[0], runnerArgs("spawn-output-holder", "wait")...)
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
	result, err := testRunner().WaitDelay(100*time.Millisecond).
		Run(nil, os.Args[0], runnerArgs("spawn-output-holder")...)
	if !errors.Is(err, exec.ErrWaitDelay) || result.ExitCode != 0 || result.Stdout != "ready\n" || result.Err != err {
		t.Fatalf("drain result = %+v, %v", result, err)
	}
}
