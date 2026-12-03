//go:build linux

package process

import "syscall"

// Setpgid places the child in a new process group for group signals.
// @group OS Controls
//
// Example: setpgid
//
//	out, err := process.Command("printf", "ok").Setpgid(true).Output()
//	if err != nil {
//		return err
//	}
//	fmt.Print(out)
//	// Output:
//	// ok
func (c *Cmd) Setpgid(on bool) *Cmd {
	c.ensureSysProcAttr()
	c.sysProcAttr.Setpgid = on
	return c
}

// Setsid starts the child in a new session, detaching it from the terminal.
// @group OS Controls
//
// Example: setsid
//
//	out, err := process.Command("printf", "ok").Setsid(true).Output()
//	if err != nil {
//		return err
//	}
//	fmt.Print(out)
//	// Output:
//	// ok
func (c *Cmd) Setsid(on bool) *Cmd {
	c.ensureSysProcAttr()
	c.sysProcAttr.Setsid = on
	return c
}

// Pdeathsig signals the child when its creating OS thread exits on Linux.
// It is a no-op on other platforms.
// @group OS Controls
//
// Example: pdeathsig
//
//	out, err := process.Command("printf", "ok").Pdeathsig(syscall.SIGTERM).Output()
//	if err != nil {
//		return err
//	}
//	fmt.Print(out)
//	// Output:
//	// ok
func (c *Cmd) Pdeathsig(sig syscall.Signal) *Cmd {
	c.ensureSysProcAttr()
	c.sysProcAttr.Pdeathsig = sig
	return c
}

// ensureSysProcAttr allocates Linux process controls only when a caller opts into them.
func (c *Cmd) ensureSysProcAttr() {
	if c.sysProcAttr == nil {
		c.sysProcAttr = &syscall.SysProcAttr{}
	}
}
