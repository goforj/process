//go:build windows

package process

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// treeProcessAlive uses a kernel process handle so an exited descendant is never mistaken for live work.
func treeProcessAlive(t *testing.T, pid int) bool {
	t.Helper()
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return false
	}
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(handle)
	event, err := windows.WaitForSingleObject(handle, 0)
	if err != nil {
		t.Fatal(err)
	}
	return event != windows.WAIT_OBJECT_0
}

// mockWindowsTreeAPI models ownership order and independently failing kernel operations.
func mockWindowsTreeAPI(t *testing.T) windowsTreeAPI {
	t.Helper()
	assigned := false
	return windowsTreeAPI{
		createJob:   func(*windows.SecurityAttributes, *uint16) (windows.Handle, error) { return 1, nil },
		limits:      func(windows.Handle) error { return nil },
		openProcess: func(uint32, bool, uint32) (windows.Handle, error) { return 2, nil },
		assign:      func(windows.Handle, windows.Handle) error { assigned = true; return nil },
		wait:        func(windows.Handle, uint32) (uint32, error) { return windows.WAIT_OBJECT_0, nil },
		terminate:   func(windows.Handle, uint32) error { return nil },
		active:      func(windows.Handle) (uint32, error) { return 0, nil },
		close:       func(windows.Handle) error { return nil },
		snapshot: func(uint32, uint32) (windows.Handle, error) {
			if !assigned {
				t.Error("thread inspection preceded job assignment")
			}
			return 3, nil
		},
		first: func(_ windows.Handle, entry *windows.ThreadEntry32) error {
			entry.OwnerProcessID = 77
			entry.ThreadID = 88
			return nil
		},
		next:       func(windows.Handle, *windows.ThreadEntry32) error { return windows.ERROR_NO_MORE_FILES },
		openThread: func(uint32, bool, uint32) (windows.Handle, error) { return 4, nil },
		resume: func(windows.Handle) (uint32, error) {
			if !assigned {
				t.Error("child resumed outside the job")
			}
			return 1, nil
		},
	}
}

// TestWindowsTreeFailures verifies every native startup boundary and final ownership release.
func TestWindowsTreeFailures(t *testing.T) {
	original := nativeWindowsTreeAPI
	t.Cleanup(func() { nativeWindowsTreeAPI = original })
	failure := errors.New("native job failure")
	for _, mode := range []string{"create", "limits", "open", "assign", "snapshot", "first", "next", "thread-open", "resume", "thread-close", "snapshot-close", "no-thread", "suspended", "wait", "wait-status", "terminate", "accounting", "job-close", "process-close"} {
		t.Run(mode, func(t *testing.T) {
			api := mockWindowsTreeAPI(t)
			closed := map[windows.Handle]int{}
			api.close = func(handle windows.Handle) error {
				closed[handle]++
				if mode == "thread-close" && handle == 4 || mode == "snapshot-close" && handle == 3 || mode == "job-close" && handle == 1 || mode == "process-close" && handle == 2 {
					return failure
				}
				return nil
			}
			switch mode {
			case "create":
				api.createJob = func(*windows.SecurityAttributes, *uint16) (windows.Handle, error) { return 0, failure }
			case "limits":
				api.limits = func(windows.Handle) error { return failure }
			case "open":
				api.openProcess = func(uint32, bool, uint32) (windows.Handle, error) { return 0, failure }
			case "assign":
				api.assign = func(windows.Handle, windows.Handle) error { return failure }
			case "snapshot":
				api.snapshot = func(uint32, uint32) (windows.Handle, error) { return 0, failure }
			case "first":
				api.first = func(windows.Handle, *windows.ThreadEntry32) error { return failure }
			case "next":
				api.next = func(windows.Handle, *windows.ThreadEntry32) error { return failure }
			case "thread-open":
				api.openThread = func(uint32, bool, uint32) (windows.Handle, error) { return 0, failure }
			case "resume":
				api.resume = func(windows.Handle) (uint32, error) { return 0, failure }
			case "no-thread":
				api.first = func(_ windows.Handle, entry *windows.ThreadEntry32) error { entry.OwnerProcessID = 123; return nil }
			case "suspended":
				api.resume = func(windows.Handle) (uint32, error) { return 2, nil }
			case "wait":
				api.wait = func(windows.Handle, uint32) (uint32, error) { return 0, failure }
			case "wait-status":
				api.wait = func(windows.Handle, uint32) (uint32, error) { return uint32(windows.WAIT_TIMEOUT), nil }
			case "terminate":
				api.terminate = func(windows.Handle, uint32) error { return failure }
			case "accounting":
				api.active = func(windows.Handle) (uint32, error) { return 0, failure }
			}
			nativeWindowsTreeAPI = api
			cmd := exec.Command("unused")
			scope, err := newProcessTree(cmd)
			if mode == "create" || mode == "limits" {
				if !errors.Is(err, failure) {
					t.Fatal(err)
				}
				if mode == "limits" && closed[1] != 1 {
					t.Fatal("job leaked after limit failure")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			err = scope.started(&os.Process{Pid: 77})
			startFailure := mode == "open" || mode == "assign" || mode == "snapshot" || mode == "first" || mode == "next" || mode == "thread-open" || mode == "resume" || mode == "thread-close" || mode == "snapshot-close" || mode == "no-thread" || mode == "suspended"
			if startFailure {
				if err == nil {
					t.Fatal("native failure was hidden")
				}
				_ = scope.kill()
			} else {
				if err != nil {
					t.Fatal(err)
				}
				err = scope.wait()
				if mode != "job-close" && mode != "process-close" && err == nil {
					t.Fatal("wait failure was hidden")
				}
			}
			closeErr := scope.close()
			if (mode == "job-close" || mode == "process-close") && !errors.Is(closeErr, failure) {
				t.Fatal(closeErr)
			}
			if closed[1] != 1 || mode != "open" && closed[2] != 1 {
				t.Fatalf("ownership handles leaked: %v", closed)
			}
			_ = scope.close()
			if closed[1] != 1 {
				t.Fatal("job handle closed twice")
			}
		})
	}
}

// TestWindowsTreePolicies preserves native flags and handles cancellation before assignment.
func TestWindowsTreePolicies(t *testing.T) {
	original := nativeWindowsTreeAPI
	t.Cleanup(func() { nativeWindowsTreeAPI = original })
	for _, flags := range []uint32{windows.CREATE_SUSPENDED, windows.CREATE_BREAKAWAY_FROM_JOB} {
		cmd := exec.Command("unused")
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags}
		if _, err := newProcessTree(cmd); err == nil {
			t.Fatal("conflicting creation flags accepted")
		}
	}
	nativeWindowsTreeAPI = mockWindowsTreeAPI(t)
	attrs := &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
	cmd := exec.Command("unused")
	cmd.SysProcAttr = attrs
	scope, err := newProcessTree(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if attrs.CreationFlags != windows.CREATE_NEW_PROCESS_GROUP || cmd.SysProcAttr.CreationFlags&windows.CREATE_SUSPENDED == 0 {
		t.Fatal("caller attributes changed or suspension missing")
	}
	if err := scope.signal(os.Interrupt); err != syscall.EWINDOWS {
		t.Fatal(err)
	}
	if err := scope.signal(os.Kill); err != nil {
		t.Fatal(err)
	}
	if err := scope.kill(); err != nil {
		t.Fatal(err)
	}
	if err := scope.started(&os.Process{Pid: 77}); !errors.Is(err, os.ErrProcessDone) {
		t.Fatal(err)
	}
	if err := scope.close(); err != nil {
		t.Fatal(err)
	}
	if err := scope.kill(); !errors.Is(err, os.ErrProcessDone) {
		t.Fatal(err)
	}

	nativeWindowsTreeAPI = mockWindowsTreeAPI(t)
	tree, err := newProcessTree(exec.Command("unused"))
	if err != nil {
		t.Fatal(err)
	}
	if err := tree.started(&os.Process{Pid: 77}); err != nil {
		t.Fatal(err)
	}
	activeCalls := 0
	tree.(*windowsProcessTree).api.active = func(windows.Handle) (uint32, error) {
		activeCalls++
		if activeCalls == 1 {
			return 1, nil
		}
		return 0, nil
	}
	tree.allowGrace(time.Now().Add(time.Millisecond))
	if err := tree.wait(); err != nil || activeCalls != 2 {
		t.Fatalf("job drain: %d %v", activeCalls, err)
	}
	if err := tree.kill(); !errors.Is(err, os.ErrProcessDone) {
		t.Fatal(err)
	}
	_ = tree.close()
}

// TestWindowsTreeGracefulUnsupported keeps a rejected soft signal from reserving a future delay.
func TestWindowsTreeGracefulUnsupported(t *testing.T) {
	proc := helperCommand("sleep", "1000").WithProcessTree().Start()
	t.Cleanup(func() { _ = proc.Terminate(); _, _ = proc.Wait() })
	if err := proc.GracefulShutdown(os.Interrupt, time.Hour); !errors.Is(err, syscall.EWINDOWS) {
		t.Fatal(err)
	}
	if err := proc.Terminate(); err != nil {
		t.Fatal(err)
	}
	if _, err := proc.Wait(); err != nil {
		t.Fatal(err)
	}
}
