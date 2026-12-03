//go:build linux || darwin

package process

import (
	"bytes"
	"strings"
	"testing"
)

// TestDisableBufferingWithRealPTY verifies terminal output still reaches writers and callbacks.
func TestDisableBufferingWithRealPTY(t *testing.T) {
	var output bytes.Buffer
	var lines []string
	result, err := helperCommand("mix").WithPTY().DisableBuffering().
		StdoutWriter(&output).
		OnStdout(func(line string) { lines = append(lines, line) }).Run()
	if err != nil || !result.OK() || result.Stdout != "" || result.Stderr != "" {
		t.Fatalf("terminal capture: %#v, %v", result, err)
	}
	if output.String() != "abc" || strings.Join(lines, "") != "abc" {
		t.Fatalf("terminal streaming: %q, %v", output.String(), lines)
	}
}
