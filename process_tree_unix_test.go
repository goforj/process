//go:build linux || darwin

package process

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// TestUnixTreeAttributes preserves caller-owned native attributes and rejects external process groups.
func TestUnixTreeAttributes(t *testing.T) {
	for _, session := range []bool{false, true} {
		attrs := &syscall.SysProcAttr{Setsid: session}
		cmd := exec.Command(os.Args[0])
		cmd.SysProcAttr = attrs
		scope, err := newProcessTree(cmd)
		if err != nil {
			t.Fatal(err)
		}
		defer scope.close()
		if attrs.Setpgid || cmd.SysProcAttr == attrs || cmd.SysProcAttr.Setpgid == session {
			t.Fatal("caller attributes mutated or conflicting group creation")
		}
	}
	cmd := exec.Command(os.Args[0])
	cmd.SysProcAttr = &syscall.SysProcAttr{Pgid: syscall.Getpgrp()}
	if _, err := newProcessTree(cmd); err == nil {
		t.Fatal("joined an external group")
	}
	if _, err := helperCommand("echo", "session").WithProcessTree().Setsid(true).Run(); err != nil {
		t.Fatal(err)
	}
}

// TestUnixTreeStateTransitions rejects stale signals and keeps cancellation before assignment safe.
func TestUnixTreeStateTransitions(t *testing.T) {
	failure := errors.New("native wait failure")
	calls := 0
	scope := &unixProcessTree{force: make(chan struct{}), waitRoot: func(pid int) error { return failure }, killGroup: func(pid int, sig syscall.Signal) error {
		calls++
		if pid != -123 || sig != syscall.SIGKILL {
			t.Fatalf("signal %d %v", pid, sig)
		}
		return failure
	}}
	if !errors.Is(scope.signal(os.Interrupt), os.ErrProcessDone) || scope.signal(nil) != syscall.EINVAL {
		t.Fatal("unstarted signal accepted")
	}
	if err := scope.kill(); err != nil {
		t.Fatal(err)
	}
	if err := scope.kill(); err != nil {
		t.Fatal(err)
	}
	if err := scope.started(&os.Process{Pid: 123}); !errors.Is(err, os.ErrProcessDone) {
		t.Fatal(err)
	}
	if err := scope.signal(os.Kill); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if err := scope.wait(); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if !errors.Is(scope.kill(), os.ErrProcessDone) || !errors.Is(scope.signal(os.Interrupt), os.ErrProcessDone) {
		t.Fatal("finished group accepted a signal")
	}
	if err := scope.close(); err != nil || calls != 3 {
		t.Fatalf("cleanup %d %v", calls, err)
	}
	scope = &unixProcessTree{force: make(chan struct{}), waitRoot: func(int) error { return nil }, killGroup: func(int, syscall.Signal) error { return os.ErrProcessDone }}
	if err := scope.started(&os.Process{Pid: 123}); err != nil {
		t.Fatal(err)
	}
	scope.allowGrace(time.Now().Add(time.Millisecond))
	if err := scope.wait(); err != nil {
		t.Fatal(err)
	}
}

// TestProcessTreeGracefulDescendants gives a worker time to finish even after the group leader exits.
func TestProcessTreeGracefulDescendants(t *testing.T) {
	for _, policy := range []string{"cooperate", "ignore", "force-during-grace"} {
		t.Run(policy, func(t *testing.T) {
			dir := t.TempDir()
			pidPath, ack := filepath.Join(dir, "worker.pid"), filepath.Join(dir, "cleanup")
			ready := &outputReadyWriter{ready: make(chan struct{})}
			proc := treeHelper("wait", pidPath, ack, policy).WithProcessTree().StdoutWriter(ready).Start()
			t.Cleanup(func() { _ = proc.Terminate(); _, _ = proc.Wait() })
			awaitTreeReady(t, ready)
			if policy == "force-during-grace" {
				done := make(chan error, 1)
				go func() { done <- proc.GracefulShutdown(syscall.SIGTERM, time.Hour) }()
				// The deadline is installed before signal delivery; wait until the leader has exited.
				deadline := time.Now().Add(5 * time.Second)
				for treeProcessAlive(t, proc.PID()) {
					if time.Now().After(deadline) {
						t.Fatal("leader did not exit")
					}
					time.Sleep(time.Millisecond)
				}
				if err := proc.Terminate(); err != nil {
					t.Fatal(err)
				}
				if err := <-done; err != nil {
					t.Fatal(err)
				}
			} else if err := proc.GracefulShutdown(syscall.SIGTERM, 300*time.Millisecond); err != nil {
				t.Fatal(err)
			}
			if _, err := proc.Wait(); err != nil {
				t.Fatal(err)
			}
			assertTreeStopped(t, pidPath)
			data, err := os.ReadFile(ack)
			if policy == "cooperate" && (err != nil || string(data) != "cleaned up") {
				t.Fatalf("cleanup lost: %q %v", data, err)
			}
			if policy != "cooperate" && !os.IsNotExist(err) {
				t.Fatalf("uncooperative worker wrote cleanup: %v", err)
			}
		})
	}
}

// TestProcessTreePTYOwnership preserves terminal output and callbacks under native ownership.
func TestProcessTreePTYOwnership(t *testing.T) {
	var lines []string
	result, err := helperCommand("pty-lines").WithProcessTree().WithPTY().OnStdout(func(line string) { lines = append(lines, line) }).Run()
	if err != nil || !result.OK() || len(lines) != 2 || lines[0] != "a" || lines[1] != "b" {
		t.Fatalf("terminal result: %+v, %v, lines %q", result, err, lines)
	}
}
