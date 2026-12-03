//go:build linux || darwin

package process

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

// unixProcessTree retains the leader until group cleanup, preventing its PID
// from being reused while a group signal is still possible.
type unixProcessTree struct {
	mu        sync.Mutex
	pid       int
	stopped   bool
	done      bool
	grace     time.Time
	force     chan struct{}
	killGroup func(int, syscall.Signal) error
	waitRoot  func(int) error
}

// newProcessTree isolates the stage without modifying caller-owned attributes.
func newProcessTree(cmd *exec.Cmd) (processTree, error) {
	attrs := &syscall.SysProcAttr{}
	if cmd.SysProcAttr != nil {
		*attrs = *cmd.SysProcAttr
	}
	if attrs.Pgid != 0 {
		return nil, errors.New("process: WithProcessTree cannot join an existing process group")
	}
	attrs.Setpgid = !attrs.Setsid
	cmd.SysProcAttr = attrs
	tree := &unixProcessTree{force: make(chan struct{}), killGroup: signalTreeGroup, waitRoot: waitTreeRootExit}
	cmd.Cancel = tree.kill
	return tree, nil
}

// started captures the group leader before the stage can be reaped.
func (t *unixProcessTree) started(child *os.Process) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.pid = child.Pid
	if t.stopped {
		_ = t.killGroup(-t.pid, syscall.SIGKILL)
		return os.ErrProcessDone
	}
	return nil
}

// wait observes exit without reaping so cleanup cannot signal a reused group ID.
func (t *unixProcessTree) wait() error {
	err := t.waitRoot(t.pid)
	if err != nil {
		err = fmt.Errorf("process: observe child exit: %w", err)
	}
	t.mu.Lock()
	grace := t.grace
	t.mu.Unlock()
	if err == nil {
		waitTreeGrace(grace, t.force)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	cleanup := t.killGroup(-t.pid, syscall.SIGKILL)
	if errors.Is(cleanup, os.ErrProcessDone) {
		cleanup = nil
	} else if cleanup != nil {
		cleanup = fmt.Errorf("process: terminate descendants: %w", cleanup)
	}
	t.done = true
	return errors.Join(err, cleanup)
}

// signal sends a native signal only while the leader is retained by this scope.
func (t *unixProcessTree) signal(signal os.Signal) error {
	sig, ok := signal.(syscall.Signal)
	if !ok {
		return syscall.EINVAL
	}
	if sig == syscall.SIGKILL {
		return t.kill()
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.done || t.pid == 0 {
		return os.ErrProcessDone
	}
	return t.killGroup(-t.pid, sig)
}

// kill interrupts graceful waiting and kills every member of the owned group.
func (t *unixProcessTree) kill() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.done {
		return os.ErrProcessDone
	}
	if !t.stopped {
		t.stopped = true
		close(t.force)
	}
	if t.pid == 0 {
		return nil
	}
	return t.killGroup(-t.pid, syscall.SIGKILL)
}

// allowGrace reserves time for workers after the leader handles its signal.
func (t *unixProcessTree) allowGrace(until time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.grace = until
}

// close prevents further signals once os/exec has reaped the leader.
func (t *unixProcessTree) close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.done = true
	return nil
}
