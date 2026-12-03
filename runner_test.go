package process

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// runnerArgs selects the existing deterministic child fixture without a shell.
func runnerArgs(args ...string) []string {
	return append([]string{"-test.run=TestHelperProcess", "--"}, args...)
}

// testRunner configures only the fixture's explicit opt-in environment variable.
func testRunner() Runner {
	return NewRunner().Env("PROCESS_TEST_HELPER", "1")
}

// TestRunnerIsolation verifies immutable branches, input replay, and concurrent reuse.
func TestRunnerIsolation(t *testing.T) {
	base := testRunner().Input("payload")
	left := base.Env("PROCESS_RUNNER_TEST", "left")
	right := base.Env("PROCESS_RUNNER_TEST", "right")
	for _, item := range []struct {
		runner Runner
		want   string
	}{{left, "left"}, {right, "right"}, {base, ""}} {
		res, err := item.runner.Run(context.Background(), os.Args[0], runnerArgs("env", "PROCESS_RUNNER_TEST")...)
		if err != nil || res.Stdout != item.want {
			t.Fatalf("environment = %q, %v; want %q", res.Stdout, err, item.want)
		}
	}
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			res, err := base.Run(nil, os.Args[0], runnerArgs("cat")...)
			if err != nil || res.Stdout != "payload" {
				t.Errorf("reused input = %q, %v", res.Stdout, err)
			}
		})
	}
	wg.Wait()
}

// TestRunnerEnvironment verifies removal, empty values, snapshots, and platform key rules.
func TestRunnerEnvironment(t *testing.T) {
	t.Setenv("PROCESS_RUNNER_INHERIT", "parent")
	runner := testRunner().Env("PROCESS_RUNNER_OTHER", "value")
	removed := runner.UnsetEnv("PROCESS_RUNNER_INHERIT").UnsetEnv("PROCESS_RUNNER_OTHER")
	if _, ok := removed.environment()["PROCESS_RUNNER_INHERIT"]; ok {
		t.Fatal("inherited variable was not removed")
	}
	if _, ok := removed.environment()["PROCESS_RUNNER_OTHER"]; ok {
		t.Fatal("override was not removed")
	}
	if runner.environment()["PROCESS_RUNNER_OTHER"] != "value" {
		t.Fatal("UnsetEnv changed the original runner")
	}
	restored := removed.Env("PROCESS_RUNNER_INHERIT", "")
	if value, ok := restored.environment()["PROCESS_RUNNER_INHERIT"]; !ok || value != "" {
		t.Fatal("empty override did not restore the variable")
	}
	if _, ok := removed.environment()["PROCESS_RUNNER_INHERIT"]; ok {
		t.Fatal("Env changed the original removal policy")
	}
	if env := runner.WithoutInheritingEnv().environment(); len(env) != 2 || env["PROCESS_RUNNER_OTHER"] != "value" {
		t.Fatalf("isolated environment = %v", env)
	}
	t.Setenv("PROCESS_RUNNER_INHERIT", "changed")
	if runner.environment()["PROCESS_RUNNER_INHERIT"] != "changed" {
		t.Fatal("inherited environment was captured before invocation")
	}
	if envKeyForOS("Path", "windows") != "PATH" || envKeyForOS("Path", "linux") != "Path" {
		t.Fatal("incorrect platform key normalization")
	}
}

// TestRunnerWorkingDirectory verifies that settings reach the real execution engine.
func TestRunnerWorkingDirectory(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	res, err := testRunner().Dir(dir).Run(nil, os.Args[0], runnerArgs("pwd")...)
	if err != nil || !strings.EqualFold(res.Stdout, dir) {
		t.Fatalf("working directory = %q, %v; want %q", res.Stdout, err, dir)
	}
}

// TestRunnerStreaming verifies capture, independent streams, and writer failures.
func TestRunnerStreaming(t *testing.T) {
	var output bytes.Buffer
	base := testRunner().Stdout(&output).Stderr(&output)
	res, err := base.Run(nil, os.Args[0], runnerArgs("mix")...)
	if err != nil || res.Stdout != "ac" || res.Stderr != "b" || strings.ReplaceAll(output.String(), "b", "") != "ac" || output.Len() != 3 {
		t.Fatalf("streaming = %+v, %v, output %q", res, err, output.String())
	}
	output.Reset()
	res, err = base.DisableBuffering().IdleTimeout(5*time.Second).Run(nil, os.Args[0], runnerArgs("mix")...)
	if err != nil || res.Stdout != "" || res.Stderr != "" || strings.ReplaceAll(output.String(), "b", "") != "ac" || output.Len() != 3 {
		t.Fatalf("uncaptured streaming = %+v, %v, output %q", res, err, output.String())
	}
	res, err = testRunner().Stdout(&errWriter{}).Run(nil, os.Args[0], runnerArgs("echo", "output")...)
	if err == nil || res.Err != err {
		t.Fatalf("writer failure = %+v, %v", res, err)
	}
}

// TestRunnerExitPolicy verifies opt-in errors and immutable result snapshots.
func TestRunnerExitPolicy(t *testing.T) {
	base := testRunner()
	res, err := base.Run(nil, os.Args[0], runnerArgs("exit", "7")...)
	if err != nil || res.ExitCode != 7 {
		t.Fatalf("default exit = %+v, %v", res, err)
	}
	checked, err := base.CheckExit().Run(nil, os.Args[0], runnerArgs("exit", "7")...)
	var exit *ExitError
	if !errors.As(err, &exit) || exit.Result.ExitCode != 7 || checked.Err != err || exit.Result.Err != nil {
		t.Fatalf("checked exit = %+v, %v", checked, err)
	}
	if err.Error() != "process: command exited with status 7" {
		t.Fatal(err)
	}
	if res.Err != nil {
		t.Fatal("EnsureSuccessful mutated its source")
	}
	if !errors.As(res.EnsureSuccessful(), &exit) {
		t.Fatal("result check did not report exit")
	}
	original := errors.New("I/O failure")
	if got := (Result{Err: original}).EnsureSuccessful(); got != original {
		t.Fatal(got)
	}
	if err := (Result{}).EnsureSuccessful(); err != nil {
		t.Fatal(err)
	}
}

// TestRunnerStartAndCancel verifies immediate startup errors and reusable handle behavior.
func TestRunnerStartAndCancel(t *testing.T) {
	runner := testRunner().CheckExit()
	proc, err := runner.Start(nil, filepath.Join(t.TempDir(), "missing"))
	var execution ErrExec
	if proc != nil || !errors.As(err, &execution) {
		t.Fatalf("start = %v, %v", proc, err)
	}
	res, err := runner.Run(nil, "")
	if err == nil || res.ExitCode != -1 || res.Err != err {
		t.Fatalf("run = %+v, %v", res, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	proc, err = runner.Start(ctx, os.Args[0], runnerArgs("sleep", "10000")...)
	if err != nil || proc.PID() == 0 {
		t.Fatalf("start = %v, %v", proc, err)
	}
	cancel()
	res, err = proc.Wait()
	if !errors.Is(err, context.Canceled) || res.Err != err {
		t.Fatalf("cancel = %+v, %v", res, err)
	}
	<-proc.Done()
	again, againErr := proc.Wait()
	if proc.Running() || !reflect.DeepEqual(res, again) || againErr != err {
		t.Fatal("unstable completed handle")
	}
}

// TestRunnerTimeoutStartsAtInvocation verifies delayed configuration and partial results.
func TestRunnerTimeoutStartsAtInvocation(t *testing.T) {
	runner := testRunner().Timeout(100 * time.Millisecond)
	time.Sleep(150 * time.Millisecond)
	start := time.Now()
	res, err := runner.Run(nil, os.Args[0], runnerArgs("sleep", "10000")...)
	var timeout *TimeoutError
	if !errors.As(err, &timeout) || timeout.Idle || !errors.Is(err, context.DeadlineExceeded) || res.Err != err {
		t.Fatalf("timeout = %+v, %v", res, err)
	}
	if time.Since(start) < 75*time.Millisecond {
		t.Fatal("timeout started during configuration")
	}
	if err.Error() != "process: deadline exceeded" {
		t.Fatal(err)
	}
	res, err = runner.Timeout(0).Run(nil, os.Args[0], runnerArgs("echo", "done")...)
	if err != nil || res.Stdout != "done" {
		t.Fatalf("disabled timeout = %+v, %v", res, err)
	}
}

// TestRunnerIdleTimeout verifies raw stderr activity and captured partial output.
func TestRunnerIdleTimeout(t *testing.T) {
	res, err := testRunner().IdleTimeout(100*time.Millisecond).Run(nil, os.Args[0], runnerArgs("sleep", "10000")...)
	var timeout *TimeoutError
	if !errors.As(err, &timeout) || !timeout.Idle || res.Err != err || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("idle = %+v, %v", res, err)
	}
	if err.Error() != "process: idle timeout exceeded" {
		t.Fatal(err)
	}
	res, err = testRunner().IdleTimeout(time.Second).Run(nil, os.Args[0], runnerArgs("idle-output")...)
	if !errors.As(err, &timeout) || !timeout.Idle || res.Stdout != "ready" || res.Stderr != "waiting" || timeout.Result.Stdout != "ready" {
		t.Fatalf("idle partial output = %+v, %v", res, err)
	}

	res, err = testRunner().IdleTimeout(5*time.Second).Run(nil, os.Args[0], runnerArgs("stderr", "partial")...)
	if err != nil || res.Stderr != "partial" {
		t.Fatalf("stderr = %+v, %v", res, err)
	}
}

// TestIdleWatchQueuedCallbacks verifies resets and shutdown without scheduler timing assumptions.
func TestIdleWatchQueuedCallbacks(t *testing.T) {
	calls := 0
	watch := newIdleWatch(time.Hour, func() { calls++ })
	defer watch.stop()
	watch.expire()
	if calls != 0 {
		t.Fatal("a queued callback ignored recent activity")
	}
	writer := &activityWriter{watch: watch}
	if n, err := writer.Write(nil); n != 0 || err != nil {
		t.Fatal(n, err)
	}
	if n, err := writer.Write([]byte("x")); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	writer.writer = io.Discard
	if n, err := writer.Write([]byte("x")); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	watch.mu.Lock()
	watch.last = time.Now().Add(-2 * time.Hour)
	watch.mu.Unlock()
	watch.expire()
	watch.touch()
	watch.expire()
	if calls != 1 {
		t.Fatalf("expiration calls = %d", calls)
	}
	watch.stop()
	watch.expire()
}

// TestRunnerTerminalCapture verifies that streaming to a terminal does not silently disable capture.
func TestRunnerTerminalCapture(t *testing.T) {
	original := isTerminalFunc
	isTerminalFunc = func(int) bool { return true }
	t.Cleanup(func() { isTerminalFunc = original })
	file, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	res, err := testRunner().Stdout(file).Run(nil, os.Args[0], runnerArgs("echo", "captured")...)
	if err != nil || res.Stdout != "captured" {
		t.Fatalf("terminal output = %+v, %v", res, err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(file)
	if err != nil || string(output) != "captured" {
		t.Fatalf("streamed = %q, %v", output, err)
	}
}

// TestRunnerInvalidEnvironment rejects malformed settings without starting a child.
func TestRunnerInvalidEnvironment(t *testing.T) {
	for _, runner := range []Runner{
		NewRunner().Env("", "value"),
		NewRunner().Env("A=B", "value"),
		NewRunner().Env("A\x00B", "value"),
		NewRunner().Env("A", "secret\x00value"),
		NewRunner().UnsetEnv(""),
		NewRunner().UnsetEnv("A=B"),
		NewRunner().UnsetEnv("A\x00B"),
	} {
		proc, err := runner.Start(nil, os.Args[0], runnerArgs("echo", "should not start")...)
		var execution ErrExec
		if proc != nil || !errors.As(err, &execution) || strings.Contains(err.Error(), "secret") {
			t.Fatalf("invalid configuration = %v, %v", proc, err)
		}
	}
}

// TestRunnerPWDMatchesWorkingDirectory verifies standard-library working-directory environment semantics.
func TestRunnerPWDMatchesWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	standard := &exec.Cmd{Dir: dir}
	var want string
	for _, entry := range standard.Environ() {
		if strings.HasPrefix(entry, "PWD=") {
			want = strings.TrimPrefix(entry, "PWD=")
		}
	}
	result, err := testRunner().Dir(dir).Run(nil, os.Args[0], runnerArgs("env", "PWD")...)
	if err != nil || result.Stdout != want {
		t.Fatalf("PWD = %q, %v; want %q", result.Stdout, err, want)
	}
	result, err = testRunner().Dir(dir).Env("PWD", "override").Run(nil, os.Args[0], runnerArgs("env", "PWD")...)
	if err != nil || result.Stdout != "override" {
		t.Fatalf("explicit PWD = %q, %v", result.Stdout, err)
	}
	result, err = testRunner().Dir(dir).UnsetEnv("PWD").Run(nil, os.Args[0], runnerArgs("env", "PWD")...)
	if err != nil || result.Stdout != "" {
		t.Fatalf("removed PWD = %q, %v", result.Stdout, err)
	}
}

// TestSplitEnvEntry preserves Windows hidden drive variables and values containing equals signs.
func TestSplitEnvEntry(t *testing.T) {
	for _, item := range []struct {
		entry, key, value string
		valid             bool
	}{
		{"A=B=C", "A", "B=C", true},
		{"=C:=C:\\work", "=C:", "C:\\work", true},
		{"EMPTY=", "EMPTY", "", true},
		{"", "", "", false},
		{"malformed", "", "", false},
	} {
		key, value, valid := splitEnvEntry(item.entry)
		if key != item.key || value != item.value || valid != item.valid {
			t.Fatalf("split %q = %q, %q, %t", item.entry, key, value, valid)
		}
	}
}

// TestRunnerWaitDelayDisablesNegativeDurations verifies the documented nonpositive limit policy.
func TestRunnerWaitDelayDisablesNegativeDurations(t *testing.T) {
	if runner := NewRunner().WaitDelay(-time.Second); runner.waitDelay != 0 {
		t.Fatal(runner.waitDelay)
	}
}
