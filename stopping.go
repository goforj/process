package process

import (
	"context"
	"errors"
	"os"
	"time"
)

// Stopper provides optional graceful shutdown without expanding the Child interface.
// Stop returns collected output when completion succeeds within ctx.
type Stopper interface {
	Stop(context.Context, time.Duration) (Result, error)
}

// Stop requests portable shutdown, waits for grace, and then escalates to termination.
// Unix uses SIGTERM; other platforms use immediate termination. ctx bounds this
// call, including output collection. Cancellation also requests immediate termination.
// If collection outlives ctx, the returned result carries the context error; Wait
// can still collect the final result later. Caller-owned blocking writers remain
// the caller's responsibility. A completed process returns its existing result.
// @group Process
//
// Example: stop and collect a process
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//	child, err := process.WithProcessTree().Start(ctx, "go", "version")
//	if err != nil {
//		return err
//	}
//	if _, err := child.Stop(ctx, time.Second); err != nil {
//		return err
//	}
//	fmt.Println("process stopped:", !child.Running())
//	// Output:
//	// process stopped: true
func (p *Process) Stop(ctx context.Context, grace time.Duration) (Result, error) {
	if p == nil || p.done == nil {
		err := errors.New("process: not started")
		return Result{ExitCode: -1, Err: err}, err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case <-p.done:
		return p.Wait()
	default:
	}
	if err := ctx.Err(); err != nil {
		err = errors.Join(err, p.terminateForStop())
		return Result{ExitCode: -1, Err: err}, err
	}
	var err error
	if grace <= 0 {
		err = p.Terminate()
	} else {
		until := time.Now().Add(grace)
		for _, stage := range p.pipeline.stages {
			if stage.tree != nil {
				stage.tree.allowGrace(until)
			}
		}
		err = p.Send(stopSignal())
	}
	if err != nil && !errors.Is(err, os.ErrProcessDone) {
		return Result{ExitCode: -1, Err: err}, err
	}
	if grace > 0 {
		timer := time.NewTimer(grace)
		defer timer.Stop()
		select {
		case <-p.done:
			return p.Wait()
		case <-ctx.Done():
			err := errors.Join(ctx.Err(), p.terminateForStop())
			return Result{ExitCode: -1, Err: err}, err
		case <-timer.C:
			if err := p.Terminate(); err != nil && !errors.Is(err, os.ErrProcessDone) {
				return Result{ExitCode: -1, Err: err}, err
			}
		}
	}
	select {
	case <-p.done:
		return p.Wait()
	case <-ctx.Done():
		err := errors.Join(ctx.Err(), p.terminateForStop())
		return Result{ExitCode: -1, Err: err}, err
	}
}

var _ Stopper = (*Process)(nil)

// terminateForStop ignores only a process that completed concurrently with shutdown.
func (p *Process) terminateForStop() error {
	err := p.Terminate()
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}
