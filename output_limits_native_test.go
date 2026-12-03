//go:build linux || darwin || windows

package process

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// TestOutputLimitsStopLiveCommands terminates a command that would otherwise keep running after overflow.
func TestOutputLimitsStopLiveCommands(t *testing.T) {
	for _, line := range []bool{false, true} {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		cmd := helperCommand("emit-hold", "abcdef").WithContext(ctx)
		if line {
			cmd.LineLimit(4).OnStdout(func(string) { t.Error("oversized line delivered") })
		} else {
			cmd.OutputLimit(4)
		}
		start := time.Now()
		_, err := cmd.Run()
		cancel()
		var limit *OutputLimitError
		if !errors.As(err, &limit) || limit.Line != line || time.Since(start) > 10*time.Second {
			t.Fatalf("live limit: %v", err)
		}
	}
}

// TestOutputLimitStopsDescendants combines bounded output with native process-tree cleanup.
func TestOutputLimitStopsDescendants(t *testing.T) {
	pidPath := filepath.Join(t.TempDir(), "worker.pid")
	result, err := treeHelper("wait", pidPath, "", "ignore").WithProcessTree().OutputLimit(4).Run()
	var limit *OutputLimitError
	if !errors.As(err, &limit) || result.Stdout != "read" {
		t.Fatalf("tree output: %+v %v", result, err)
	}
	assertTreeStopped(t, pidPath)
}
