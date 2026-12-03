//go:build linux || darwin

package process

import (
	"os"
	"syscall"
)

// terminationSignal selects the native graceful signal for the shared fixture.
func terminationSignal() os.Signal { return syscall.SIGTERM }
