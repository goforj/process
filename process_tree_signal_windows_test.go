//go:build windows

package process

import "os"

// terminationSignal uses the signal name accepted by Windows signal.Notify.
func terminationSignal() os.Signal { return os.Interrupt }
