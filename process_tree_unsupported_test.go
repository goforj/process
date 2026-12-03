//go:build !linux && !darwin && !windows

package process

import (
	"strings"
	"testing"
)

// TestUnsupportedProcessTreeFailsBeforeLaunch rejects ownership without starting a direct-child fallback.
func TestUnsupportedProcessTreeFailsBeforeLaunch(t *testing.T) {
	result, err := helperCommand("echo", "must not run").WithProcessTree().Run()
	if err == nil || !strings.Contains(err.Error(), "requires Linux, macOS, or Windows") || result.Stdout != "" || result.ExitCode != -1 {
		t.Fatalf("unsupported ownership: %+v, %v", result, err)
	}
}
