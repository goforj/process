//go:build windows

package process

import (
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// waitOutputHolder releases the test executable before Windows removes its build directory.
func waitOutputHolder(t *testing.T, pidPath string) {
	t.Helper()
	data, err := os.ReadFile(pidPath)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		t.Error(err)
		return
	}
	pid, err := strconv.Atoi(string(data))
	if err != nil || pid <= 0 {
		t.Errorf("invalid output-holder PID %q: %v", data, err)
		return
	}
	child, err := os.FindProcess(pid)
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return
	}
	if err != nil {
		t.Errorf("open output holder: %v", err)
		return
	}
	done := make(chan error, 1)
	go func() { _, err := child.Wait(); done <- err }()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("wait for output holder: %v", err)
		}
	case <-time.After(10 * time.Second):
		_ = child.Release()
		t.Error("output holder did not exit")
	}
}
