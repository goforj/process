//go:build windows

package process

import "syscall"

// Setpgid is a no-op on Windows; on Unix it places the child in a new process group.
// @group OS Controls
func (c *Cmd) Setpgid(_ bool) *Cmd {
	return c
}

// Setsid is a no-op on Windows; on Unix it starts a new session.
// @group OS Controls
func (c *Cmd) Setsid(_ bool) *Cmd {
	return c
}

// Pdeathsig signals the child when its creating OS thread exits on Linux.
// It is a no-op on other platforms.
// @group OS Controls
func (c *Cmd) Pdeathsig(_ syscall.Signal) *Cmd {
	return c
}

// CreationFlags sets Windows process creation flags (for example, create a new process group).
// @group OS Controls
//
// Common flags: process.CreateNewProcessGroup, process.CreateNewConsole, process.CreateNoWindow.
//
// Example: creation flags
//
//	result, err := process.Command("go", "version").CreationFlags(process.CreateNewProcessGroup).Run()
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func (c *Cmd) CreationFlags(flags uint32) *Cmd {
	c.ensureSysProcAttr()
	c.sysProcAttr.CreationFlags = flags
	return c
}

// HideWindow hides console windows and sets CREATE_NO_WINDOW for console apps.
// @group OS Controls
//
// Example: hide window
//
//	result, err := process.Command("go", "version").HideWindow(true).Run()
//	if err != nil {
//		return err
//	}
//	fmt.Println(result.OK())
//	// Output:
//	// true
func (c *Cmd) HideWindow(on bool) *Cmd {
	c.ensureSysProcAttr()
	c.sysProcAttr.HideWindow = on
	if on {
		c.sysProcAttr.CreationFlags |= CreateNoWindow
	}
	return c
}

// ensureSysProcAttr allocates Windows process controls only when a caller opts into them.
func (c *Cmd) ensureSysProcAttr() {
	if c.sysProcAttr == nil {
		c.sysProcAttr = &syscall.SysProcAttr{}
	}
}
