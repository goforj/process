//go:build linux || darwin

package process

import (
	"os"
	"runtime"
	"testing"
)

// resourceCount observes open descriptors after each owned process has been joined.
func resourceCount(t *testing.T) int {
	t.Helper()
	path := "/proc/self/fd"
	if runtime.GOOS == "darwin" {
		path = "/dev/fd"
	}
	files, err := os.ReadDir(path)
	if err != nil {
		t.Fatal(err)
	}
	return len(files)
}
