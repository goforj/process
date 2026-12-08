package processtest

import (
	"context"
	"errors"
	"os"
	"sync"

	"github.com/goforj/process"
	"github.com/goforj/process/internal/observation"
)

// Child is a manually completed background process. Its zero value is ready to use.
// Each child may be queued for one Start call. It never launches a real program.
type Child struct {
	mu       sync.Mutex
	done     chan struct{}
	finished bool
	started  bool
	result   process.Result
	stop     func() bool
	output   *observation.Store[process.OutputChunk]
}

// Done returns a channel closed when Complete, Terminate, or cancellation finishes the child.
func (c *Child) Done() <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.doneLocked()
}

// Wait returns the immutable final result, blocking until Done closes.
func (c *Child) Wait() (process.Result, error) {
	<-c.Done()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.result, c.result.Err
}

// Complete publishes result once and reports whether this call completed the child.
// Later completion attempts do not change the result.
func (c *Child) Complete(result process.Result) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.finishLocked(result)
}

// Terminate completes an active child with exit code -1 and no execution error.
// A completed child returns os.ErrProcessDone, matching native process control.
func (c *Child) Terminate() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.finishLocked(terminatedResult()) {
		return os.ErrProcessDone
	}
	return nil
}

// doneLocked initializes synchronization while the child's mutex is held.
func (c *Child) doneLocked() chan struct{} {
	if c.done == nil {
		c.done = make(chan struct{})
	}
	return c.done
}

// finishLocked stops context observation and publishes exactly one result.
func (c *Child) finishLocked(result process.Result) bool {
	if c.finished {
		return false
	}
	c.finished = true
	c.result = result
	if c.stop != nil {
		c.stop()
		c.stop = nil
	}
	c.output.Close()
	close(c.doneLocked())
	return true
}

// bind attaches one invocation's context without allowing shared mutable fake processes.
func (c *Child) bind(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.started {
		return errors.New("processtest: a child cannot be started twice")
	}
	c.started = true
	if !c.finished {
		c.stop = context.AfterFunc(ctx, func() { c.Complete(process.Result{ExitCode: -1, Err: ctx.Err()}) })
	}
	return nil
}

// startResponse separates process creation failures from eventual child results.
type startResponse struct {
	child *Child
	err   error
}

// QueueStart appends one background startup response. A nonnil err represents
// startup failure and requires no child. Otherwise child must be nonnil.
func (f *Fake) QueueStart(child *Child, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starts = append(f.starts, startResponse{child: child, err: err})
}

// Start records a command and consumes one queued background response.
// Cancellation before startup is recorded without consuming the response.
// An active child follows ctx until manually completed or terminated.
func (f *Fake) Start(ctx context.Context, name string, args ...string) (process.Child, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, RecordedCall{Call: Call{Name: name, Args: append([]string(nil), args...)}})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	response := f.startResponseLocked(name, args)
	if response.err != nil {
		return nil, response.err
	}
	if response.child == nil {
		return nil, errors.New("processtest: successful startup requires a child")
	}
	if err := response.child.bind(ctx); err != nil {
		return nil, err
	}
	return response.child, nil
}

var _ process.Child = (*Child)(nil)
var _ process.Starter = (*Fake)(nil)
