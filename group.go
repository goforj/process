package process

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
)

// Invocation describes one executable and its literal arguments in a command group.
type Invocation struct {
	// Name is the executable name or path.
	Name string
	// Args are passed directly to the executable without shell parsing.
	Args []string
}

// Group runs independent commands with a fixed concurrency bound.
// Each configuration method returns a copy. Results retain input order.
// Borrowed executors and their writers must support concurrent calls.
type Group struct {
	executor    Executor
	concurrency int
	failFast    bool
}

// NewGroup returns a group using default process settings. Concurrency must be
// positive; Run reports an invalid value before starting any commands.
// @group Groups
//
// Example: run bounded commands
//
//	results, err := process.NewGroup(2).Run(context.Background(),
//		process.Invocation{Name: "go", Args: []string{"version"}},
//		process.Invocation{Name: "go", Args: []string{"env", "GOOS"}},
//	)
//	if err != nil {
//		return err
//	}
//	fmt.Println(len(results), results[0].OK(), results[1].OK())
//	// Output:
//	// 2 true true
func NewGroup(concurrency int) Group { return Group{executor: Runner{}, concurrency: concurrency} }

// Using returns a group using executor for every command. Use a Runner to share
// settings or a scoped processtest.Fake in application tests.
// @group Groups
//
// Example: share group settings
//
//	results, err := process.NewGroup(2).Using(process.Env("GOTOOLCHAIN", "local").Timeout(5*time.Second).CheckExit()).
//		Run(context.Background(), process.Invocation{Name: "go", Args: []string{"env", "GOTOOLCHAIN"}})
//
//	if err != nil {
//		return err
//	}
//	fmt.Print(results[0].Stdout)
//	// Output:
//	// local
func (g Group) Using(executor Executor) Group {
	g.executor = executor
	return g
}

// FailFast returns a group that cancels running commands and skips pending
// commands after the first execution error. Use CheckExit on the injected runner
// when a nonzero exit should trigger cancellation. The default collects all results.
// @group Groups
//
// Example: stop a failing group
//
//	results, err := process.NewGroup(1).Using(process.CheckExit()).FailFast().
//		Run(context.Background(),
//			process.Invocation{Name: "go", Args: []string{"process-example-missing-command"}},
//			process.Invocation{Name: "go", Args: []string{"version"}},
//		)
//	var failed *process.InvocationError
//	if !errors.As(err, &failed) {
//		return fmt.Errorf("expected a failed command, got %v", err)
//	}
//	fmt.Println("failed command index:", failed.Index)
//	// Output:
//	// failed command index: 0
//	fmt.Println("pending command:", results[1].Err)
//	// Output:
//	// pending command: context canceled
func (g Group) FailFast() Group {
	g.failFast = true
	return g
}

// Run executes at most the configured number of commands concurrently and waits
// for every started command. Results follow input order; their Err fields retain
// individual failures. The returned error joins InvocationError values in that
// same order, retaining each input index and requested command.
// Pending commands receive a cancellation result without invoking the executor.
// Nonzero exits remain data unless the executor reports them as errors.
// @group Groups
//
// Example: inspect group results
//
//	results, err := process.NewGroup(1).Run(context.Background(), process.Invocation{Name: "go", Args: []string{"version"}})
//	if err != nil {
//		return err
//	}
//	fmt.Println(results[0].OK())
//	// Output:
//	// true
func (g Group) Run(ctx context.Context, commands ...Invocation) ([]Result, error) {
	if g.concurrency <= 0 {
		return nil, errors.New("process: group concurrency must be positive")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	owned := make([]Invocation, len(commands))
	for i, command := range commands {
		owned[i] = Invocation{Name: command.Name, Args: slices.Clone(command.Args)}
	}
	results := make([]Result, len(owned))
	if len(owned) == 0 {
		return results, ctx.Err()
	}
	var next atomic.Int64
	var workers sync.WaitGroup
	for range min(g.concurrency, len(owned)) {
		workers.Go(func() {
			for {
				i := int(next.Add(1) - 1)
				if i >= len(owned) {
					return
				}
				if err := ctx.Err(); err != nil {
					results[i] = Result{ExitCode: -1, Err: err}
					continue
				}
				result, err := g.executor.Run(ctx, owned[i].Name, slices.Clone(owned[i].Args)...)
				if err != nil {
					result.Err = err
				}
				results[i] = result
				if g.failFast && result.Err != nil {
					cancel()
				}
			}
		})
	}
	workers.Wait()
	var failures []error
	for i, result := range results {
		if result.Err != nil {
			failures = append(failures, &InvocationError{Index: i, Command: owned[i], Err: result.Err})
		}
	}
	return results, errors.Join(failures...)
}
