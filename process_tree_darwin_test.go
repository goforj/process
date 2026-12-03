//go:build darwin

package process

import (
	"errors"
	"testing"

	"golang.org/x/sys/unix"
)

// treeProcessAlive distinguishes running descendants from exited, unreaped children.
func treeProcessAlive(t *testing.T, pid int) bool {
	t.Helper()
	info, err := unix.SysctlKinfoProcSlice("kern.proc.pid", pid)
	if errors.Is(err, unix.ESRCH) || errors.Is(err, unix.ENOENT) {
		return false
	}
	if err != nil {
		t.Fatal(err)
	}
	return len(info) != 0 && info[0].Proc.P_stat != 5
}

// TestTreeKqueueFailures verifies native observation errors without consuming wait status.
func TestTreeKqueueFailures(t *testing.T) {
	create, event, closeQueue := treeKqueue, treeKevent, treeCloseQueue
	t.Cleanup(func() { treeKqueue, treeKevent, treeCloseQueue = create, event, closeQueue })
	treeKqueue = func() (int, error) { return -1, unix.EMFILE }
	if err := waitTreeRootExit(12); !errors.Is(err, unix.EMFILE) {
		t.Fatal(err)
	}
	treeKqueue = func() (int, error) { return 42, nil }
	closed := 0
	treeCloseQueue = func(fd int) error {
		if fd != 42 {
			t.Fatal(fd)
		}
		closed++
		return nil
	}
	for _, mode := range []string{"retry", "gone", "failure", "event-gone", "event-failure"} {
		calls := 0
		treeKevent = func(fd int, changes, events []unix.Kevent_t, timeout *unix.Timespec) (int, error) {
			calls++
			if calls == 1 && mode == "retry" {
				return 0, unix.EINTR
			}
			switch mode {
			case "gone":
				return 0, unix.ESRCH
			case "failure":
				return 0, unix.EIO
			case "event-gone":
				events[0] = unix.Kevent_t{Flags: unix.EV_ERROR, Data: int64(unix.ESRCH)}
				return 1, nil
			case "event-failure":
				events[0] = unix.Kevent_t{Flags: unix.EV_ERROR, Data: int64(unix.EIO)}
				return 1, nil
			}
			if calls == 2 {
				return 0, nil
			}
			return 1, nil
		}
		err := waitTreeRootExit(12)
		wantError := mode == "failure" || mode == "event-failure"
		if errors.Is(err, unix.EIO) != wantError {
			t.Fatalf("%s: %v", mode, err)
		}
	}
	if closed != 5 {
		t.Fatal(closed)
	}
}
