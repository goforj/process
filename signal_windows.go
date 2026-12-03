//go:build windows

package process

import "os"

// signalFromState returns nil because Windows ProcessState has no portable os.Signal mapping.
func signalFromState(_ *os.ProcessState) os.Signal {
	return nil
}
