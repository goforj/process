//go:build linux || darwin || windows

package process

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"
)

// TestTreeHelperProcess supplies a real parent and descendant with explicit readiness evidence.
func TestTreeHelperProcess(t *testing.T) {
	if os.Getenv("PROCESS_TREE_HELPER") != "1" {
		return
	}
	args := os.Args
	for len(args) > 0 && args[0] != "--" {
		args = args[1:]
	}
	if len(args) != 5 {
		os.Exit(2)
	}
	mode, pidPath, acknowledgement, policy := args[1], args[2], args[3], args[4]
	if mode == "worker" {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, os.Interrupt, terminationSignal())
		if err := os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
			os.Exit(3)
		}
		select {
		case <-stop:
			if policy == "cooperate" {
				time.Sleep(100 * time.Millisecond)
				if err := os.WriteFile(acknowledgement, []byte("cleaned up"), 0o600); err != nil {
					os.Exit(4)
				}
			} else {
				time.Sleep(30 * time.Second)
			}
		case <-time.After(30 * time.Second):
		}
		os.Exit(0)
	}
	child := exec.Command(os.Args[0], "-test.run=TestTreeHelperProcess", "--", "worker", pidPath, acknowledgement, policy)
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	if err := child.Start(); err != nil {
		os.Exit(5)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		// The file can exist before its write completes, so readiness requires the full worker ID.
		if data, err := os.ReadFile(pidPath); err == nil && string(data) == strconv.Itoa(child.Process.Pid) {
			break
		}
		if time.Now().After(deadline) {
			_ = child.Process.Kill()
			_ = child.Wait()
			os.Exit(6)
		}
		time.Sleep(time.Millisecond)
	}
	fmt.Println("ready")
	if mode == "normal" {
		_ = child.Process.Release()
	} else {
		_ = child.Wait()
	}
	os.Exit(0)
}

// treeHelper selects the parent fixture without imposing ownership on the caller.
func treeHelper(mode, pidPath, acknowledgement, policy string) *Cmd {
	return Command(os.Args[0], "-test.run=TestTreeHelperProcess", "--", mode, pidPath, acknowledgement, policy).Env("PROCESS_TREE_HELPER=1")
}

// awaitTreeReady waits for the descendant to install its signal policy before control operations.
func awaitTreeReady(t *testing.T, ready *outputReadyWriter) {
	t.Helper()
	select {
	case <-ready.ready:
	case <-time.After(15 * time.Second):
		t.Fatal("descendant did not become ready")
	}
}

// assertTreeStopped checks native descendant state rather than relying on output-pipe closure.
func assertTreeStopped(t *testing.T, pidPath string) {
	t.Helper()
	data, err := os.ReadFile(pidPath)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(string(data))
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for treeProcessAlive(t, pid) {
		if time.Now().After(deadline) {
			if child, err := os.FindProcess(pid); err == nil {
				_ = child.Kill()
				_ = child.Release()
			}
			t.Fatal("descendant survived process-tree cleanup")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestProcessTreeNormalExit cleans descendants even when the parent exits successfully first.
func TestProcessTreeNormalExit(t *testing.T) {
	pidPath := filepath.Join(t.TempDir(), "worker.pid")
	result, err := treeHelper("normal", pidPath, "", "ignore").WithProcessTree().Run()
	if err != nil || !result.OK() || result.Stdout != "ready\n" {
		t.Fatalf("normal exit: %+v, %v", result, err)
	}
	assertTreeStopped(t, pidPath)
}

// TestProcessTreeControl exercises explicit kills, timers, cancellation, and partial output.
func TestProcessTreeControl(t *testing.T) {
	for _, mode := range []string{"terminate", "timer", "context", "deadline", "idle", "immediate-grace", "pipeline"} {
		t.Run(mode, func(t *testing.T) {
			pidPath := filepath.Join(t.TempDir(), "worker.pid")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			ready := &outputReadyWriter{ready: make(chan struct{})}
			cmd := treeHelper("wait", pidPath, "", "ignore").WithProcessTree().WithContext(ctx).StdoutWriter(ready)
			if mode == "pipeline" {
				cmd = helperPipe(cmd, "cat")
			}
			var proc *Process
			if mode == "deadline" || mode == "idle" {
				runner := NewRunner().Env("PROCESS_TREE_HELPER", "1").WithProcessTree().Stdout(ready)
				if mode == "deadline" {
					runner = runner.Timeout(3 * time.Second)
				} else {
					runner = runner.IdleTimeout(3 * time.Second)
				}
				var err error
				proc, err = runner.Start(ctx, os.Args[0], "-test.run=TestTreeHelperProcess", "--", "wait", pidPath, "", "ignore")
				if err != nil {
					t.Fatal(err)
				}
			} else {
				proc = cmd.Start()
			}
			t.Cleanup(func() { cancel(); _ = proc.Terminate(); _, _ = proc.Wait() })
			awaitTreeReady(t, ready)
			switch mode {
			case "context":
				cancel()
			case "timer":
				proc.KillAfter(time.Millisecond)
			case "immediate-grace":
				if err := proc.GracefulShutdown(os.Kill, 0); err != nil {
					t.Fatal(err)
				}
			case "terminate", "pipeline":
				if err := proc.Terminate(); err != nil {
					t.Fatal(err)
				}
			}
			result, err := proc.Wait()
			if mode == "context" && !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation: %v", err)
			}
			if mode == "deadline" || mode == "idle" {
				var expiry *TimeoutError
				if !errors.As(err, &expiry) || expiry.Idle != (mode == "idle") {
					t.Fatalf("timeout: %v", err)
				}
			} else if mode != "context" && err != nil {
				t.Fatal(err)
			}
			if result.Stdout != "ready\n" {
				t.Fatalf("partial output: %q", result.Stdout)
			}
			again, againErr := proc.Wait()
			if again.Stdout != result.Stdout || again.Err != result.Err || againErr != err {
				t.Fatal("Wait changed its result")
			}
			assertTreeStopped(t, pidPath)
		})
	}
}

// TestProcessTreeRunnerValueIsolation preserves opt-in configuration across immutable copies.
func TestProcessTreeRunnerValueIsolation(t *testing.T) {
	base := testRunner()
	owned := base.WithProcessTree()
	if base.processTree || !owned.processTree {
		t.Fatal("WithProcessTree mutated its receiver")
	}
	for range 3 {
		result, err := owned.Run(nil, os.Args[0], runnerArgs("echo", "owned")...)
		if err != nil || result.Stdout != "owned" {
			t.Fatalf("reused runner: %+v, %v", result, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := owned.Run(ctx, os.Args[0], runnerArgs("echo", "must not run")...)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := owned.Run(nil, filepath.Join(t.TempDir(), "not-installed")); err == nil {
		t.Fatal("missing executable succeeded")
	}
}

// TestProcessTreeScopesStayIndependent keeps concurrent invocations from controlling each other's workers.
func TestProcessTreeScopesStayIndependent(t *testing.T) {
	runner := NewRunner().Env("PROCESS_TREE_HELPER", "1").WithProcessTree()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var processes [2]*Process
	var failures [2]error
	var paths [2]string
	var readiness [2]*outputReadyWriter
	var starts sync.WaitGroup
	for i := range processes {
		paths[i] = filepath.Join(t.TempDir(), "worker.pid")
		readiness[i] = &outputReadyWriter{ready: make(chan struct{})}
		starts.Go(func() {
			processes[i], failures[i] = runner.Stdout(readiness[i]).Start(ctx, os.Args[0], "-test.run=TestTreeHelperProcess", "--", "wait", paths[i], "", "ignore")
		})
	}
	starts.Wait()
	for i, child := range processes {
		if child != nil {
			t.Cleanup(func() { _ = child.Terminate(); _, _ = child.Wait() })
		}
		if failures[i] != nil {
			t.Fatal(failures[i])
		}
		awaitTreeReady(t, readiness[i])
	}
	if err := processes[0].Terminate(); err != nil {
		t.Fatal(err)
	}
	if _, err := processes[0].Wait(); err != nil {
		t.Fatal(err)
	}
	assertTreeStopped(t, paths[0])
	data, err := os.ReadFile(paths[1])
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(string(data))
	if err != nil {
		t.Fatal(err)
	}
	if !treeProcessAlive(t, pid) {
		t.Fatal("terminating one invocation killed another's descendant")
	}
	if err := processes[1].Terminate(); err != nil {
		t.Fatal(err)
	}
	if _, err := processes[1].Wait(); err != nil {
		t.Fatal(err)
	}
	assertTreeStopped(t, paths[1])
}
