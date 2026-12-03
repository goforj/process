//go:build linux || darwin

package process

import (
	"errors"
	"testing"
)

// TestPTYOutputLimits bounds terminal capture and callback buffers under descendant ownership.
func TestPTYOutputLimits(t *testing.T) {
	for _, line := range []bool{false, true} {
		cmd := helperCommand("echo", "abcdef").WithPTY().WithProcessTree()
		if line {
			cmd.LineLimit(2).OnStdout(func(string) { t.Error("oversized terminal line delivered") })
		} else {
			cmd.OutputLimit(2)
		}
		result, err := cmd.Run()
		var limit *OutputLimitError
		if !errors.As(err, &limit) || limit.Line != line {
			t.Fatalf("terminal limit: %+v %v", result, err)
		}
		if !line && len(result.Stdout) != 2 {
			t.Fatal(result.Stdout)
		}
	}
}
