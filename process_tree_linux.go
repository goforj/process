//go:build linux

package process

import (
	"golang.org/x/sys/unix"
	"os"
	"syscall"
)

var treeWaitid = unix.Waitid

// waitTreeRootExit leaves the exited child available for os/exec to reap after
// its descendants have received their final group signal.
func waitTreeRootExit(pid int) error {
	var info unix.Siginfo
	for {
		err := treeWaitid(unix.P_PID, pid, &info, unix.WEXITED|unix.WNOWAIT, nil)
		if err != unix.EINTR {
			return err
		}
	}
}

// signalTreeGroup distinguishes an empty group from a failed signal operation.
func signalTreeGroup(group int, signal syscall.Signal) error {
	err := syscall.Kill(group, signal)
	if err == syscall.ESRCH {
		return os.ErrProcessDone
	}
	return err
}
