//go:build darwin

package process

import (
	"golang.org/x/sys/unix"
	"os"
	"syscall"
)

var treeKqueue = unix.Kqueue
var treeKevent = unix.Kevent
var treeCloseQueue = unix.Close
var treeGroupSignal = syscall.Kill
var treeGroupMembers = unix.SysctlKinfoProcSlice

// darwinProcessExiting is P_WEXIT from Darwin's public sys/proc.h.
const darwinProcessExiting = 0x00002000

// waitTreeRootExit observes NOTE_EXIT without consuming the process's wait status.
func waitTreeRootExit(pid int) error {
	queue, err := treeKqueue()
	if err != nil {
		return err
	}
	defer treeCloseQueue(queue)
	change := []unix.Kevent_t{{Ident: uint64(pid), Filter: unix.EVFILT_PROC, Flags: unix.EV_ADD | unix.EV_ONESHOT, Fflags: unix.NOTE_EXIT}}
	var events [1]unix.Kevent_t
	for {
		n, err := treeKevent(queue, change, events[:], nil)
		if err == unix.EINTR {
			continue
		}
		if err == unix.ESRCH {
			return nil
		}
		if err != nil {
			return err
		}
		if n == 1 && events[0].Flags&unix.EV_ERROR != 0 {
			if events[0].Data == int64(unix.ESRCH) {
				return nil
			}
			return unix.Errno(events[0].Data)
		}
		if n > 0 {
			return nil
		}
		change = nil
	}
}

// signalTreeGroup accounts for Darwin returning EPERM when only zombies remain.
// A permission failure involving a live member remains an execution error.
func signalTreeGroup(group int, signal syscall.Signal) error {
	err := treeGroupSignal(group, signal)
	if err == syscall.ESRCH {
		return os.ErrProcessDone
	}
	if err != syscall.EPERM {
		return err
	}
	members, lookupErr := treeGroupMembers("kern.proc.pgrp", -group)
	if lookupErr != nil {
		return lookupErr
	}
	for _, member := range members {
		if member.Proc.P_stat != 5 && member.Proc.P_flag&darwinProcessExiting == 0 {
			return err
		}
	}
	return os.ErrProcessDone
}
