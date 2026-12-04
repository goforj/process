//go:build linux || darwin || windows

package process

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// TestRepeatedOwnedShutdown releases descendants, goroutines, and native ownership handles.
func TestRepeatedOwnedShutdown(t *testing.T) {
	beforeHandles := resourceCount(t)
	beforeRoutines := runtime.NumGoroutine()
	for i := range 12 {
		pidPath := filepath.Join(t.TempDir(), "worker.pid")
		ctx, cancel := context.WithCancel(context.Background())
		proc := treeHelper("wait", pidPath, "", "ignore").WithContext(ctx).WithProcessTree().ObserveOutput(1024).Start()
		ready, readyCancel := context.WithTimeout(context.Background(), 15*time.Second)
		err := proc.WaitForOutput(ready, "ready")
		readyCancel()
		if err != nil {
			cancel()
			_, _ = proc.Wait()
			t.Fatal(err)
		}
		if i%2 == 0 {
			cancel()
			_, _ = proc.Wait()
		} else {
			stopped, stopCancel := context.WithTimeout(context.Background(), 10*time.Second)
			_, err := proc.Stop(stopped, 10*time.Millisecond)
			stopCancel()
			cancel()
			if err != nil {
				t.Fatal(err)
			}
		}
		assertTreeStopped(t, pidPath)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		runtime.GC()
		handles := resourceCount(t)
		routines := runtime.NumGoroutine()
		if handles <= beforeHandles+4 && routines <= beforeRoutines+4 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("resources retained: handles %d -> %d, goroutines %d -> %d", beforeHandles, handles, beforeRoutines, routines)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
