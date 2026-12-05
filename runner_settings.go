package process

import (
	"io"
	"maps"
	"slices"
	"time"
)

// Settings is a snapshot of explicit Runner configuration. It excludes inherited
// environment values. Env and UnsetEnv are independent copies; writers remain
// borrowed references. Input and explicit environment values may contain secrets.
type Settings struct {
	// Dir is the configured working directory.
	Dir string
	// Env contains explicit environment overrides using platform-normalized keys.
	Env map[string]string
	// UnsetEnv contains removed environment keys in sorted order.
	UnsetEnv []string
	// InheritEnv reports whether execution inherits the parent environment.
	InheritEnv bool
	// Timeout is the configured per-invocation execution limit.
	Timeout time.Duration
	// IdleTimeout is the configured limit without output activity.
	IdleTimeout time.Duration
	// WaitDelay bounds output-pipe draining after exit or cancellation.
	WaitDelay time.Duration
	// Input is the configured standard input.
	Input string
	// Stdout is the borrowed standard-output writer.
	Stdout io.Writer
	// Stderr is the borrowed standard-error writer.
	Stderr io.Writer
	// DisableBuffering reports whether result capture is disabled.
	DisableBuffering bool
	// CheckExit reports whether a nonzero status becomes an ExitError.
	CheckExit bool
	// ProcessTree reports whether execution owns descendant cleanup.
	ProcessTree bool
	// ObserveOutput is the configured observation byte budget.
	ObserveOutput int
	// OutputLimit is the configured combined standard-output and standard-error budget.
	OutputLimit int64
}

// Settings returns an independent configuration snapshot without starting a command
// or reading the inherited environment. Use it in application factories to verify
// execution policy before returning an Executor or Starter.
// @name Runner.Settings
// @group Testing
//
// Example: inspect runner settings
//
//	settings := process.Dir("imports").Env("MODE", "validate").
//		Input("product,price\nCoffee,12\n").Timeout(30*time.Second).CheckExit().Settings()
//	fmt.Println(settings.Dir, settings.Env["MODE"], settings.Timeout, settings.CheckExit)
//	// Output:
//	// imports validate 30s true
func (r Runner) Settings() Settings {
	unset := make([]string, 0, len(r.unset))
	for key := range r.unset {
		unset = append(unset, key)
	}
	slices.Sort(unset)
	return Settings{
		Dir: r.dir, Env: maps.Clone(r.env), UnsetEnv: unset, InheritEnv: !r.clearEnv,
		Timeout: r.timeout, IdleTimeout: r.idleTimeout, WaitDelay: r.waitDelay,
		Input: r.input, Stdout: r.stdout, Stderr: r.stderr,
		DisableBuffering: r.disableBuffering, CheckExit: r.checkExit,
		ProcessTree: r.processTree, ObserveOutput: r.observeOutput, OutputLimit: r.outputLimit,
	}
}
