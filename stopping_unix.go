//go:build unix

package process

import (
	"os"
	"syscall"
)

// stopSignal requests conventional service cleanup on Unix.
func stopSignal() os.Signal { return syscall.SIGTERM }
