package process

import "context"

// Child is the lifecycle contract for background work. A *Process implements it.
// Applications can depend on Child without requiring an operating-system process in tests.
type Child interface {
	// Done closes after the final result is available.
	Done() <-chan struct{}
	// Wait returns the same final result on every call.
	Wait() (Result, error)
	// Terminate requests immediate termination.
	Terminate() error
}

// Starter starts background commands using the caller's context.
// Accept this interface in services that need a fakeable background lifecycle.
type Starter interface {
	// Start reports startup failures immediately and otherwise returns a lifecycle handle.
	Start(context.Context, string, ...string) (Child, error)
}

// Starter adapts these settings to the consumer-facing background contract.
// Runner.Start keeps returning *Process for callers that need native controls.
// @group Runner
//
// Example: inject a background starter
//
//	starter := process.Timeout(5 * time.Second).Starter()
//	child, err := starter.Start(context.Background(), "go", "version")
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
func (r Runner) Starter() Starter { return runnerStarter{runner: r} }

// runnerStarter bridges the existing concrete Start result without changing its signature.
type runnerStarter struct{ runner Runner }

// Start delegates execution while exposing only the portable lifecycle contract.
func (s runnerStarter) Start(ctx context.Context, name string, args ...string) (Child, error) {
	child, err := s.runner.Start(ctx, name, args...)
	if err != nil {
		return nil, err
	}
	return child, nil
}
