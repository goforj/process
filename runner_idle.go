package process

import (
	"errors"
	"io"
	"sync"
	"time"
)

var errIdleTimeout = errors.New("process: idle deadline")

// idleWatch owns one invocation's inactivity clock. The elapsed-time check
// handles a timer callback already queued when an output write resets the timer.
type idleWatch struct {
	mu      sync.Mutex
	timer   *time.Timer
	limit   time.Duration
	last    time.Time
	stopped bool
	cancel  func()
}

// newIdleWatch begins tracking inactivity independently of line buffering.
func newIdleWatch(limit time.Duration, cancel func()) *idleWatch {
	w := &idleWatch{limit: limit, last: time.Now(), cancel: cancel}
	w.mu.Lock()
	w.timer = time.AfterFunc(limit, w.expire)
	w.mu.Unlock()
	return w
}

// expire rechecks activity because Reset cannot retract an already queued callback.
func (w *idleWatch) expire() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stopped {
		return
	}
	if remaining := w.limit - time.Since(w.last); remaining > 0 {
		w.timer.Reset(remaining)
		return
	}
	w.stopped = true
	w.cancel()
}

// touch records progress before handing output to a caller-owned writer.
func (w *idleWatch) touch() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.stopped {
		w.last = time.Now()
		w.timer.Reset(w.limit)
	}
}

// stop prevents late timer callbacks from canceling a completed invocation.
func (w *idleWatch) stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stopped = true
	w.timer.Stop()
}

// activityWriter observes raw output chunks without changing capture policy.
type activityWriter struct {
	writer io.Writer
	watch  *idleWatch
}

// Write resets the inactivity clock for nonempty output and preserves writer errors.
func (w *activityWriter) Write(p []byte) (int, error) {
	if len(p) > 0 && w.watch != nil {
		w.watch.touch()
	}
	if w.writer != nil {
		return w.writer.Write(p)
	}
	return len(p), nil
}
