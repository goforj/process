//go:build windows

package process

import "os"

// terminateHelperProcess uses an exit code because Windows has no portable self-signal equivalent.
func terminateHelperProcess() {
	os.Exit(3)
}
