//go:build !linux && !darwin && !windows

package process

import (
	"errors"
	"os/exec"
)

// newProcessTree rejects unsupported ownership rather than falling back to a direct-child kill.
func newProcessTree(cmd *exec.Cmd) (processTree, error) {
	return nil, errors.New("process: WithProcessTree requires Linux, macOS, or Windows")
}
