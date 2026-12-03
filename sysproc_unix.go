//go:build unix && !linux

package process

import "syscall"

// Setpgid places the child in a new process group for group signals.
// @group OS Controls
func (c *Cmd) Setpgid(on bool) *Cmd {
	c.ensureSysProcAttr()
	c.sysProcAttr.Setpgid = on
	return c
}

// Setsid starts the child in a new session, detaching it from the terminal.
// @group OS Controls
func (c *Cmd) Setsid(on bool) *Cmd {
	c.ensureSysProcAttr()
	c.sysProcAttr.Setsid = on
	return c
}

// Pdeathsig signals the child when its creating OS thread exits on Linux.
// It is a no-op on other platforms.
// @group OS Controls
func (c *Cmd) Pdeathsig(_ syscall.Signal) *Cmd {
	return c
}

// ensureSysProcAttr allocates Unix process controls only when a caller opts into them.
func (c *Cmd) ensureSysProcAttr() {
	if c.sysProcAttr == nil {
		c.sysProcAttr = &syscall.SysProcAttr{}
	}
}
