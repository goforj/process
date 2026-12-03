package process

import (
	"context"
	"errors"
	"io"
	"maps"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Executor runs a command with explicit arguments. Applications can accept this
// interface to use a Runner in production and a scoped fake in tests.
type Executor interface {
	// Run executes an explicit program and returns its collected result.
	Run(context.Context, string, ...string) (Result, error)
}

// Runner holds reusable command settings. Its zero value is ready to use.
// Configuration methods return independent copies, so a Runner can be shared
// across goroutines. Borrowed writers must support concurrent calls when the
// Runner executes multiple commands concurrently.
type Runner struct {
	dir              string
	env              map[string]string
	unset            map[string]bool
	clearEnv         bool
	timeout          time.Duration
	idleTimeout      time.Duration
	input            string
	stdout           io.Writer
	stderr           io.Writer
	disableBuffering bool
	checkExit        bool
	waitDelay        time.Duration
}

// NewRunner returns reusable settings without starting a process.
// @group Runner
//
// Example: reusable runner
//
//	runner := process.NewRunner().Timeout(5 * time.Second).CheckExit()
//	result, err := runner.Run(context.Background(), "go", "version")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func NewRunner() Runner {
	return Runner{}
}

// Dir returns a Runner using path as each child's working directory.
// @group Runner
//
// Example: dir with a runner
//
//	result, err := process.NewRunner().Dir(os.TempDir()).Run(context.Background(), "go", "version")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func (r Runner) Dir(path string) Runner {
	r.dir = path
	return r
}

// Env returns a Runner with one environment override. An empty value sets an
// empty variable; use UnsetEnv to remove a variable from the child environment.
// @group Runner
//
// Example: env with a runner
//
//	result, err := process.NewRunner().Env("MODE", "production").Run(context.Background(), "env")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(strings.Contains(result.Stdout, "MODE=production"))
//	// Output:
//	// true
func (r Runner) Env(key, value string) Runner {
	r.env = maps.Clone(r.env)
	if r.env == nil {
		r.env = make(map[string]string)
	}
	key = normalizeEnvKey(key)
	r.env[key] = value
	r.unset = maps.Clone(r.unset)
	delete(r.unset, key)
	return r
}

// UnsetEnv returns a Runner that removes key from each child's environment.
// @group Runner
//
// Example: unsetenv with a runner
//
//	result, err := process.NewRunner().Env("EXAMPLE_TOKEN", "test").UnsetEnv("EXAMPLE_TOKEN").
//		Run(context.Background(), "env")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(strings.Contains(result.Stdout, "EXAMPLE_TOKEN="))
//	// Output:
//	// false
func (r Runner) UnsetEnv(key string) Runner {
	key = normalizeEnvKey(key)
	r.env = maps.Clone(r.env)
	delete(r.env, key)
	r.unset = maps.Clone(r.unset)
	if r.unset == nil {
		r.unset = make(map[string]bool)
	}
	r.unset[key] = true
	return r
}

// WithoutInheritingEnv returns a Runner that starts with an empty environment.
// Explicit Env settings are retained. Executable lookup still uses the parent's
// PATH, as with os/exec; use an absolute program path to control lookup.
// @group Runner
//
// Example: withoutinheritingenv with a runner
//
//	result, err := process.NewRunner().WithoutInheritingEnv().Env("MODE", "test").
//		Run(context.Background(), "env")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(strings.TrimSpace(result.Stdout))
//	// Output:
//	// MODE=test
func (r Runner) WithoutInheritingEnv() Runner {
	r.clearEnv = true
	return r
}

// Timeout returns a Runner with a total limit starting at each Run or Start call.
// A nonpositive duration disables this limit. The caller's context still applies.
// @group Runner
//
// Example: timeout with a runner
//
//	result, err := process.NewRunner().Timeout(5*time.Second).Run(context.Background(), "go", "version")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func (r Runner) Timeout(d time.Duration) Runner {
	r.timeout = d
	return r
}

// IdleTimeout returns a Runner that cancels after d without stdout or stderr
// activity. Any nonempty output chunk resets the limit, even without a newline.
// A nonpositive duration disables this limit.
// @group Runner
//
// Example: idletimeout with a runner
//
//	_, err := process.NewRunner().IdleTimeout(time.Second).Run(context.Background(), "sleep", "10")
//	var timeout *process.TimeoutError
//	fmt.Println(errors.As(err, &timeout) && timeout.Idle)
//	// Output:
//	// true
func (r Runner) IdleTimeout(d time.Duration) Runner {
	r.idleTimeout = d
	return r
}

// WaitDelay returns a Runner that bounds output-pipe draining after the child
// exits or its context is canceled. A nonpositive duration leaves draining
// unlimited. This does not interrupt a caller-owned writer blocked in Write.
// @group Runner
//
// Example: waitdelay with a runner
//
//	result, err := process.NewRunner().Timeout(5*time.Second).WaitDelay(time.Second).
//		Run(context.Background(), "go", "version")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func (r Runner) WaitDelay(d time.Duration) Runner {
	if d < 0 {
		d = 0
	}
	r.waitDelay = d
	return r
}

// Input returns a Runner that supplies a fresh reader of input to each child.
// @group Runner
//
// Example: input with a runner
//
//	result, err := process.NewRunner().Input("request").Run(context.Background(), "cat")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(result.Stdout)
//	// Output:
//	// request
func (r Runner) Input(input string) Runner {
	r.input = input
	return r
}

// Stdout returns a Runner that streams stdout to w as well as capturing it.
// The caller owns w. A nil writer disables streaming.
// @group Runner
//
// Example: stdout with a runner
//
//	var output strings.Builder
//	result, err := process.NewRunner().Stdout(&output).Run(context.Background(), "printf", "ready")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(output.String(), result.Stdout)
//	// Output:
//	// ready ready
func (r Runner) Stdout(w io.Writer) Runner {
	r.stdout = w
	return r
}

// Stderr returns a Runner that streams stderr to w as well as capturing it.
// The caller owns w. A nil writer disables streaming.
// @group Runner
//
// Example: stderr with a runner
//
//	var output strings.Builder
//	result, err := process.NewRunner().Stderr(&output).Run(context.Background(), "sh", "-c", "printf warning >&2")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(output.String(), result.Stderr)
//	// Output:
//	// warning warning
func (r Runner) Stderr(w io.Writer) Runner {
	r.stderr = w
	return r
}

// DisableBuffering returns a Runner that streams output without retaining it.
// @group Runner
//
// Example: disablebuffering with a runner
//
//	var output strings.Builder
//	result, err := process.NewRunner().Stdout(&output).DisableBuffering().
//		Run(context.Background(), "printf", "ready")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(output.String(), len(result.Stdout))
//	// Output:
//	// ready 0
func (r Runner) DisableBuffering() Runner {
	r.disableBuffering = true
	return r
}

// CheckExit returns a Runner that reports a nonzero child exit as an ExitError.
// The default keeps nonzero exits in Result.ExitCode without returning an error.
// @group Runner
//
// Example: checkexit with a runner
//
//	_, err := process.NewRunner().CheckExit().Run(context.Background(), "sh", "-c", "exit 7")
//	var exit *process.ExitError
//	if !errors.As(err, &exit) {
//		panic(err)
//	}
//	fmt.Println(exit.Result.ExitCode)
//	// Output:
//	// 7
func (r Runner) CheckExit() Runner {
	r.checkExit = true
	return r
}

// Run executes a fresh command using these settings. Arguments are passed
// directly to the executable. A nil context is treated as context.Background.
// @group Runner
//
// Example: run with shared settings
//
//	runner := process.NewRunner().Env("GOTOOLCHAIN", "local")
//	result, err := runner.Run(context.Background(), "go", "version")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func (r Runner) Run(ctx context.Context, name string, args ...string) (Result, error) {
	proc, err := r.Start(ctx, name, args...)
	if err != nil {
		return Result{ExitCode: -1, Err: err}, err
	}
	return proc.Wait()
}

// Start starts a fresh command and reports startup failures immediately.
// The returned handle supports the existing Process lifecycle methods. Its Wait
// result follows this Runner's timeout and CheckExit policies.
// @group Runner
//
// Example: start with a runner
//
//	child, err := process.NewRunner().Start(context.Background(), "go", "version")
//	if err != nil {
//		panic(err)
//	}
//	result, err := child.Wait()
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func (r Runner) Start(ctx context.Context, name string, args ...string) (*Process, error) {
	if err := r.validateEnvironment(); err != nil {
		return nil, ErrExec{Err: err, ExitCode: -1}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	var cancel context.CancelFunc
	if r.timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, r.timeout)
	} else {
		ctx, cancel = context.WithCancel(ctx)
	}
	ctx, cancelCause := context.WithCancelCause(ctx)
	var idle *idleWatch
	if r.idleTimeout > 0 {
		idle = newIdleWatch(r.idleTimeout, func() { cancelCause(errIdleTimeout) })
	}
	cleanup := func() {
		if idle != nil {
			idle.stop()
		}
		cancelCause(nil)
		cancel()
	}
	cmd := Command(name, args...).WithContext(ctx).Dir(r.dir).StdinString(r.input)
	cmd.EnvOnly(r.environment())
	// Wrapping terminal files keeps Runner capture consistent with other writers.
	// Cmd retains its existing direct-terminal passthrough behavior.
	cmd.stdoutW = &activityWriter{writer: r.stdout, watch: idle}
	cmd.stderrW = &activityWriter{writer: r.stderr, watch: idle}
	cmd.disableBuffering = r.disableBuffering
	cmd.OnExecCmd(func(child *exec.Cmd) { child.WaitDelay = r.waitDelay })
	pipe := cmd.newPipeline(false, nil)
	pipe.start()
	if pipe.startErr != nil {
		pipe.wait()
		result, _ := pipe.primaryResult(pipeStrict)
		cleanup()
		return nil, result.Err
	}
	proc := &Process{pipeline: pipe, pids: pipe.processIDs(), done: make(chan struct{})}
	go func() {
		pipe.wait()
		result, _ := pipe.primaryResult(pipeStrict)
		if result.Err != nil && errors.Is(result.Err, ctx.Err()) {
			switch context.Cause(ctx) {
			case errIdleTimeout:
				result.Err = &TimeoutError{Result: result, Idle: true}
			case context.DeadlineExceeded:
				result.Err = &TimeoutError{Result: result}
			}
		}
		if r.checkExit {
			result.Err = result.EnsureSuccessful()
		}
		cleanup()
		proc.finish(result)
	}()
	return proc, nil
}

// environment snapshots inherited variables at invocation time and applies
// removals before overrides, matching the platform's environment key rules.
func (r Runner) environment() map[string]string {
	env := make(map[string]string)
	if !r.clearEnv {
		for _, entry := range (&exec.Cmd{Dir: r.dir}).Environ() {
			key, value, ok := splitEnvEntry(entry)
			if ok {
				env[normalizeEnvKey(key)] = value
			}
		}
	}
	for key := range r.unset {
		delete(env, normalizeEnvKey(key))
	}
	for key, value := range r.env {
		env[normalizeEnvKey(key)] = value
	}
	return env
}

// normalizeEnvKey matches case-insensitive Windows environment variable names.
func normalizeEnvKey(key string) string {
	return envKeyForOS(key, runtime.GOOS)
}

// envKeyForOS keeps platform key rules testable without altering process globals.
func envKeyForOS(key, goos string) string {
	if goos == "windows" {
		return strings.ToUpper(key)
	}
	return key
}

// validateEnvironment rejects malformed typed settings before they can be
// interpreted as a different variable or silently ignored during removal.
func (r Runner) validateEnvironment() error {
	for key, value := range r.env {
		if err := validateEnvKey(key); err != nil {
			return err
		}
		if strings.ContainsRune(value, 0) {
			return errors.New("process: environment values cannot contain NUL")
		}
	}
	for key := range r.unset {
		if err := validateEnvKey(key); err != nil {
			return err
		}
	}
	return nil
}

// validateEnvKey keeps typed settings distinct from KEY=value entries.
func validateEnvKey(key string) error {
	if key == "" || strings.ContainsAny(key, "=\x00") {
		return errors.New("process: environment names must be nonempty and contain neither '=' nor NUL")
	}
	return nil
}

// splitEnvEntry preserves Windows drive-current-directory entries such as =C:=C:\work.
func splitEnvEntry(entry string) (string, string, bool) {
	start := 0
	if strings.HasPrefix(entry, "=") {
		start = 1
	}
	index := strings.IndexByte(entry[start:], '=')
	if index < 0 {
		return "", "", false
	}
	index += start
	return entry[:index], entry[index+1:], true
}
