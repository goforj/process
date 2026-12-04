//go:build !unix

package process

import "os"

// stopSignal preserves immediate termination where portable soft signals are unavailable.
func stopSignal() os.Signal { return os.Kill }
