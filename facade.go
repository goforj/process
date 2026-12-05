package process

import (
	"context"
	"io"
	"time"
)

// Run executes a command with default settings and the caller's context.
// Arguments go directly to the executable. A nonzero exit remains result data.
// @group Execution
//
// Example: run a command
//
//	result, err := process.Run(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func Run(ctx context.Context, name string, args ...string) (Result, error) {
	return (Runner{}).Run(ctx, name, args...)
}

// Start starts a command with default settings and reports startup failures immediately.
// @group Execution
//
// Example: start a command
//
//	child, err := process.Start(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	result, err := child.Wait()
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func Start(ctx context.Context, name string, args ...string) (*Process, error) {
	return (Runner{}).Start(ctx, name, args...)
}

// Dir returns a runner using path as its working directory.
// Settings are local to the returned value; no global configuration is changed.
// @group Working Directory
//
// Example: configure dir
//
//	result, err := process.Dir(os.TempDir()).Run(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func Dir(path string) Runner { return (Runner{}).Dir(path) }

// Env returns a runner with one environment override.
// Settings are local to the returned value; no global configuration is changed.
// @group Environment
//
// Example: configure env
//
//	result, err := process.Env("GOTOOLCHAIN", "local").Run(context.Background(), "go", "env", "GOTOOLCHAIN")
//	if err != nil {
//		return err
//	}
//	fmt.Println(strings.TrimSpace(result.Stdout) == "local")
//	// Output:
//	// true
func Env(key, value string) Runner { return (Runner{}).Env(key, value) }

// UnsetEnv returns a runner that removes key from the inherited environment.
// Settings are local to the returned value; no global configuration is changed.
// @group Environment
//
// Example: configure unsetenv
//
//	result, err := process.UnsetEnv("PROCESS_EXAMPLE_UNUSED").Run(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func UnsetEnv(key string) Runner { return (Runner{}).UnsetEnv(key) }

// WithoutInheritingEnv returns a runner that inherits no environment variables.
// Settings are local to the returned value; no global configuration is changed.
// @group Environment
//
// Example: configure withoutinheritingenv
//
//	result, err := process.WithoutInheritingEnv().Env("PATH", os.Getenv("PATH")).Run(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func WithoutInheritingEnv() Runner { return (Runner{}).WithoutInheritingEnv() }

// Timeout returns a runner with an execution deadline starting at each invocation.
// Use WaitDelay to bound inherited output-pipe draining.
// Settings are local to the returned value; no global configuration is changed.
// @group Context
//
// Example: configure timeout
//
//	result, err := process.Timeout(5*time.Second).Run(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func Timeout(d time.Duration) Runner { return (Runner{}).Timeout(d) }

// IdleTimeout returns a runner that stops after d without output.
// Settings are local to the returned value; no global configuration is changed.
// @group Context
//
// Example: configure idletimeout
//
//	result, err := process.IdleTimeout(5*time.Second).Run(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func IdleTimeout(d time.Duration) Runner { return (Runner{}).IdleTimeout(d) }

// WaitDelay returns a runner with bounded output-pipe draining.
// Settings are local to the returned value; no global configuration is changed.
// @group Context
//
// Example: bound execution and output draining
//
//	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
//	defer cancel()
//	result, err := process.Timeout(5*time.Second).
//		WithProcessTree().
//		WaitDelay(250*time.Millisecond).
//		OutputLimit(1<<20).
//		CheckExit().
//		Env("GOTOOLCHAIN", "local").
//		Run(ctx, "go", "env", "GOTOOLCHAIN")
//	if err != nil {
//		return err
//	}
//	fmt.Print(result.Stdout)
//	// Output:
//	// local
func WaitDelay(d time.Duration) Runner { return (Runner{}).WaitDelay(d) }

// Input returns a runner that supplies a fresh copy of input to each command.
// Settings are local to the returned value; no global configuration is changed.
// @group Input
//
// Example: provide input
//
//	result, err := process.Input("request").Run(context.Background(), "cat")
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.Stdout)
//	// Output:
//	// request
func Input(input string) Runner { return (Runner{}).Input(input) }

// Stdout returns a runner that streams standard output to w while capturing it.
// Settings are local to the returned value; no global configuration is changed.
// @group Streaming
//
// Example: configure stdout
//
//	var output strings.Builder
//	result, err := process.Stdout(&output).Run(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	fmt.Println(output.Len() > 0 && result.Stdout == output.String())
//	// Output:
//	// true
func Stdout(w io.Writer) Runner { return (Runner{}).Stdout(w) }

// Stderr returns a runner that streams standard error to w while capturing it.
// Settings are local to the returned value; no global configuration is changed.
// @group Streaming
//
// Example: configure stderr
//
//	var output strings.Builder
//	// An invalid flag makes the Go tool write to stderr.
//	result, err := process.Stderr(&output).Run(context.Background(), "go", "version", "-invalid-flag")
//	if err != nil {
//		return err
//	}
//	fmt.Println(output.Len() > 0 && result.Stderr == output.String())
//	// Output:
//	// true
func Stderr(w io.Writer) Runner { return (Runner{}).Stderr(w) }

// DisableBuffering returns a runner that streams output without retaining it.
// Settings are local to the returned value; no global configuration is changed.
// @group Output
//
// Example: configure disablebuffering
//
//	result, err := process.DisableBuffering().Stdout(io.Discard).Run(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	fmt.Println(len(result.Stdout))
//	// Output:
//	// 0
func DisableBuffering() Runner { return (Runner{}).DisableBuffering() }

// CheckExit returns a runner that reports nonzero exits as an ExitError.
// Settings are local to the returned value; no global configuration is changed.
// @group Results
//
// Example: configure checkexit
//
//	result, err := process.CheckExit().Env("GOTOOLCHAIN", "local").Run(context.Background(), "go", "env", "GOTOOLCHAIN")
//	if err != nil {
//		return err
//	}
//	fmt.Print(result.Stdout)
//	// Output:
//	// local
func CheckExit() Runner { return (Runner{}).CheckExit() }

// WithProcessTree returns a runner that includes descendants in cancellation and termination.
// Settings are local to the returned value; no global configuration is changed.
// @group OS Controls
//
// Example: configure withprocesstree
//
//	result, err := process.WithProcessTree().Run(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func WithProcessTree() Runner { return (Runner{}).WithProcessTree() }

// OutputLimit returns a runner that stops after more than bytes of stdout and stderr.
// Settings are local to the returned value; no global configuration is changed.
// @group Output
//
// Example: configure outputlimit
//
//	_, err := process.OutputLimit(4).Run(context.Background(), "go", "version")
//	var limit *process.OutputLimitError
//	fmt.Println(errors.As(err, &limit))
//	// Output:
//	// true
func OutputLimit(bytes int64) Runner { return (Runner{}).OutputLimit(bytes) }
