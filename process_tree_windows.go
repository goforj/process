//go:build windows

package process

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// windowsTreeAPI keeps native ownership failures testable without launching uncontained processes.
type windowsTreeAPI struct {
	createJob   func(*windows.SecurityAttributes, *uint16) (windows.Handle, error)
	limits      func(windows.Handle) error
	openProcess func(uint32, bool, uint32) (windows.Handle, error)
	assign      func(windows.Handle, windows.Handle) error
	wait        func(windows.Handle, uint32) (uint32, error)
	terminate   func(windows.Handle, uint32) error
	active      func(windows.Handle) (uint32, error)
	close       func(windows.Handle) error
	snapshot    func(uint32, uint32) (windows.Handle, error)
	first       func(windows.Handle, *windows.ThreadEntry32) error
	next        func(windows.Handle, *windows.ThreadEntry32) error
	openThread  func(uint32, bool, uint32) (windows.Handle, error)
	resume      func(windows.Handle) (uint32, error)
}

// nativeWindowsTreeAPI supplies the documented job and thread operations.
var nativeWindowsTreeAPI = windowsTreeAPI{
	createJob: windows.CreateJobObject, limits: setTreeJobLimits,
	openProcess: windows.OpenProcess, assign: windows.AssignProcessToJobObject,
	wait: windows.WaitForSingleObject, terminate: windows.TerminateJobObject,
	active: treeJobActiveProcesses, close: windows.CloseHandle,
	snapshot: windows.CreateToolhelp32Snapshot, first: windows.Thread32First,
	next: windows.Thread32Next, openThread: windows.OpenThread, resume: windows.ResumeThread,
}

// windowsProcessTree assigns the suspended child before any of its application code can run.
type windowsProcessTree struct {
	mu      sync.Mutex
	api     windowsTreeAPI
	job     windows.Handle
	process windows.Handle
	stopped bool
	done    bool
	grace   time.Time
	force   chan struct{}
}

// newProcessTree creates an owned job and reserves suspension for assignment before execution.
func newProcessTree(cmd *exec.Cmd) (processTree, error) {
	attrs := &syscall.SysProcAttr{}
	if cmd.SysProcAttr != nil {
		*attrs = *cmd.SysProcAttr
	}
	if attrs.CreationFlags&(windows.CREATE_SUSPENDED|windows.CREATE_BREAKAWAY_FROM_JOB) != 0 {
		return nil, errors.New("process: WithProcessTree cannot combine with suspended or breakaway creation flags")
	}
	api := nativeWindowsTreeAPI
	job, err := api.createJob(nil, nil)
	if err != nil {
		return nil, err
	}
	if err := api.limits(job); err != nil {
		return nil, errors.Join(err, api.close(job))
	}
	attrs.CreationFlags |= windows.CREATE_SUSPENDED
	cmd.SysProcAttr = attrs
	tree := &windowsProcessTree{api: api, job: job, force: make(chan struct{})}
	cmd.Cancel = tree.kill
	return tree, nil
}

// started contains the suspended child before resuming its initial thread.
func (t *windowsProcessTree) started(child *os.Process) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stopped {
		return os.ErrProcessDone
	}
	handle, err := t.api.openProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, uint32(child.Pid))
	if err != nil {
		return err
	}
	t.process = handle
	if err := t.api.assign(t.job, handle); err != nil {
		return err
	}
	return resumeTreeProcess(t.api, uint32(child.Pid))
}

// resumeTreeProcess resumes the initially suspended thread using a snapshot taken before execution.
// os/exec closes CreateProcess's thread handle, so it cannot be borrowed here.
func resumeTreeProcess(api windowsTreeAPI, pid uint32) (err error) {
	snapshot, err := api.snapshot(windows.TH32CS_SNAPTHREAD, 0)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, api.close(snapshot)) }()
	entry := windows.ThreadEntry32{Size: uint32(unsafe.Sizeof(windows.ThreadEntry32{}))}
	err = api.first(snapshot, &entry)
	resumed := false
	for err == nil {
		if entry.OwnerProcessID == pid {
			thread, openErr := api.openThread(windows.THREAD_SUSPEND_RESUME, false, entry.ThreadID)
			if openErr != nil {
				return openErr
			}
			count, resumeErr := api.resume(thread)
			closeErr := api.close(thread)
			if err := errors.Join(resumeErr, closeErr); err != nil {
				return err
			}
			if count > 1 {
				return errors.New("process: initial thread remains suspended")
			}
			resumed = resumed || count == 1
		}
		err = api.next(snapshot, &entry)
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return err
	}
	if !resumed {
		return errors.New("process: suspended initial thread was not found")
	}
	return nil
}

// wait terminates remaining job members before os/exec collects the direct child's result.
func (t *windowsProcessTree) wait() error {
	event, waitErr := t.api.wait(t.process, windows.INFINITE)
	if waitErr == nil && event != windows.WAIT_OBJECT_0 {
		waitErr = fmt.Errorf("process: unexpected process wait status %d", event)
	}
	t.mu.Lock()
	grace := t.grace
	t.mu.Unlock()
	if waitErr == nil {
		waitTreeGrace(grace, t.force)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	killErr := t.api.terminate(t.job, 1)
	var drainErr error
	if killErr == nil {
		for {
			active, err := t.api.active(t.job)
			if err != nil || active == 0 {
				drainErr = err
				break
			}
			time.Sleep(time.Millisecond)
		}
	}
	t.done = true
	return errors.Join(waitErr, killErr, drainErr)
}

// signal preserves Windows' unsupported soft-signal behavior instead of broadcasting to a console.
func (t *windowsProcessTree) signal(signal os.Signal) error {
	if sig, ok := signal.(syscall.Signal); ok && sig == syscall.SIGKILL {
		return t.kill()
	}
	return syscall.EWINDOWS
}

// kill stops the whole job and wakes a pending grace period.
func (t *windowsProcessTree) kill() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.done {
		return os.ErrProcessDone
	}
	if !t.stopped {
		t.stopped = true
		close(t.force)
	}
	return t.api.terminate(t.job, 1)
}

// allowGrace reserves the requested deadline for contained descendants.
func (t *windowsProcessTree) allowGrace(until time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.grace = until
}

// close releases ownership handles, with kill-on-close as the final cleanup safeguard.
func (t *windowsProcessTree) close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.done = true
	var err error
	if t.job != 0 {
		err = t.api.close(t.job)
		t.job = 0
	}
	if t.process != 0 {
		err = errors.Join(err, t.api.close(t.process))
		t.process = 0
	}
	return err
}

// setTreeJobLimits prevents descendants from surviving the final job handle.
func setTreeJobLimits(job windows.Handle) error {
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)))
	runtime.KeepAlive(&limits)
	return err
}

// treeJobAccounting matches JOBOBJECT_BASIC_ACCOUNTING_INFORMATION's native layout.
type treeJobAccounting struct {
	TotalUserTime             int64
	TotalKernelTime           int64
	ThisPeriodTotalUserTime   int64
	ThisPeriodTotalKernelTime int64
	TotalPageFaultCount       uint32
	TotalProcesses            uint32
	ActiveProcesses           uint32
	TotalTerminatedProcesses  uint32
}

// treeJobActiveProcesses checks completion without retaining handles to individual descendants.
func treeJobActiveProcesses(job windows.Handle) (uint32, error) {
	var accounting treeJobAccounting
	err := windows.QueryInformationJobObject(job, windows.JobObjectBasicAccountingInformation, uintptr(unsafe.Pointer(&accounting)), uint32(unsafe.Sizeof(accounting)), nil)
	runtime.KeepAlive(&accounting)
	return accounting.ActiveProcesses, err
}
