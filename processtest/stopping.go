package processtest

import (
	"context"
	"time"

	"github.com/goforj/process"
)

// Stop allows manual completion during grace on Unix, then simulates termination.
// Other platforms terminate immediately, matching native Stop.
// Cancellation terminates the child and returns the wait context's error without
// changing a previously published result. It implements the optional Stopper contract.
func (c *Child) Stop(ctx context.Context, grace time.Duration) (process.Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case <-c.Done():
		return c.Wait()
	default:
	}
	if err := ctx.Err(); err != nil {
		_ = c.Terminate()
		return process.Result{ExitCode: -1, Err: err}, err
	}
	if grace > 0 && gracefulStop {
		timer := time.NewTimer(grace)
		defer timer.Stop()
		select {
		case <-c.Done():
			return c.Wait()
		case <-ctx.Done():
			_ = c.Terminate()
			err := ctx.Err()
			return process.Result{ExitCode: -1, Err: err}, err
		case <-timer.C:
		}
	}
	_ = c.Terminate()
	return c.Wait()
}

var _ process.Stopper = (*Child)(nil)
