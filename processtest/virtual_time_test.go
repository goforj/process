package processtest

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// TestStopVirtualTime exercises long grace periods and cancellation without wall-clock sleeps.
func TestStopVirtualTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		child := new(Child)
		start := time.Now()
		result, err := child.Stop(nil, 24*time.Hour)
		expected := time.Duration(0)
		if gracefulStop {
			expected = 24 * time.Hour
		}
		if err != nil || result.ExitCode != -1 || time.Since(start) != expected {
			t.Fatal(result, err, time.Since(start))
		}
		if !gracefulStop {
			return
		}
		child = new(Child)
		ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
		defer cancel()
		result, err = child.Stop(ctx, 24*time.Hour)
		if !errors.Is(err, context.DeadlineExceeded) || result.Err != err {
			t.Fatal(result, err)
		}
	})
}
