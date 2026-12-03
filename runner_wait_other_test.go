//go:build !windows

package process

import "testing"

// waitOutputHolder needs no executable-file cleanup on systems that can unlink running binaries.
// The fixture's finite sleep still ends independently of the canceled parent.
func waitOutputHolder(t *testing.T, pidPath string) {}
