//go:build linux

package process

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// treeProcessAlive treats an exited zombie as stopped even when its adopted parent has not reaped it.
func treeProcessAlive(t *testing.T, pid int) bool {
	t.Helper()
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if os.IsNotExist(err) || errors.Is(err, unix.ESRCH) {
		return false
	}
	if err != nil {
		t.Fatal(err)
	}
	state := strings.TrimSpace(string(stat[strings.LastIndex(string(stat), ")")+1:]))
	return !strings.HasPrefix(state, "Z") && !strings.HasPrefix(state, "X")
}

// TestTreeWaitidRetriesInterruptions preserves the child's wait status on every retry.
func TestTreeWaitidRetriesInterruptions(t *testing.T) {
	original := treeWaitid
	t.Cleanup(func() { treeWaitid = original })
	calls := 0
	treeWaitid = func(kind int, pid int, info *unix.Siginfo, options int, usage *unix.Rusage) error {
		calls++
		if kind != unix.P_PID || pid != 123 || options != unix.WEXITED|unix.WNOWAIT || usage != nil {
			t.Fatal("unexpected wait options")
		}
		if calls == 1 {
			return unix.EINTR
		}
		return unix.ECHILD
	}
	if err := waitTreeRootExit(123); !errors.Is(err, unix.ECHILD) || calls != 2 {
		t.Fatalf("wait result: %v, %d calls", err, calls)
	}
}

// TestLinuxTreeEmptyGroup treats an absent group as already finished, never as successful delivery.
func TestLinuxTreeEmptyGroup(t *testing.T) {
	if err := signalTreeGroup(-(1 << 30), 0); !errors.Is(err, os.ErrProcessDone) {
		t.Fatal(err)
	}
}
