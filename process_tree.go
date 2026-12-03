package process

import (
	"os"
	"time"
)

// newProcessTreeFunc allows deterministic startup and cleanup failure tests.
var newProcessTreeFunc = newProcessTree

// processTree owns the native lifetime of a stage and its contained descendants.
// wait finishes native cleanup before os/exec reaps the direct child.
type processTree interface {
	started(*os.Process) error
	wait() error
	signal(os.Signal) error
	kill() error
	allowGrace(time.Time)
	close() error
}

// WithProcessTree includes descendants when canceling or terminating a command.
// @name Cmd.WithProcessTree
// It owns a process group on Linux and macOS and a job object on Windows.
// Surviving members are terminated when the direct child exits. Unix children
// that create another group or session leave this scope. Unsupported platforms
// return an error before starting the command. The option applies to every
// stage in a pipeline and preserves the default behavior of other commands.
// @group OS Controls
//
// Example: own descendant processes
//
//	result, err := process.Command("go", "version").WithProcessTree().Run()
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func (c *Cmd) WithProcessTree() *Cmd {
	c.rootCmd().processTree = true
	return c
}

// WithProcessTree returns a Runner that includes descendants in cancellation
// and termination. The native ownership and platform limits match Cmd.WithProcessTree.
// @group Runner
//
// Example: reuse descendant ownership
//
//	runner := process.NewRunner().WithProcessTree().Timeout(5 * time.Second)
//	result, err := runner.Run(context.Background(), "go", "version")
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func (r Runner) WithProcessTree() Runner {
	r.processTree = true
	return r
}

// waitTreeGrace preserves the descendant grace period even when its parent
// exits first. An explicit kill or context cancellation interrupts the wait.
func waitTreeGrace(until time.Time, force <-chan struct{}) {
	remaining := time.Until(until)
	if remaining <= 0 {
		return
	}
	timer := time.NewTimer(remaining)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-force:
	}
}
