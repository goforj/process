package process

// Done returns a channel that closes after all pipeline stages exit and their
// output is collected. Wait can then retrieve the immutable result without blocking.
// @group Process
//
// Example: wait for completion
//
//	proc := process.Command("go", "env", "GOOS").Start()
//	<-proc.Done()
//	result, err := proc.Wait()
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(result.OK())
//	// true
func (p *Process) Done() <-chan struct{} {
	return p.done
}

// Running reports whether a started pipeline is still collecting its result.
// It returns false for an unstarted handle and after Done closes.
// @group Process
//
// Example: inspect completion
//
//	proc := process.Command("go", "env", "GOOS").Start()
//	_, _ = proc.Wait()
//	fmt.Println(proc.Running())
//	// false
func (p *Process) Running() bool {
	if p.done == nil {
		return false
	}
	select {
	case <-p.done:
		return false
	default:
		return true
	}
}

// PID returns the first pipeline stage's assigned process ID, or zero if no
// stage started. The ID remains available after completion and can be reused by the OS.
// @group Process
//
// Example: inspect a process ID
//
//	proc := process.Command("go", "env", "GOOS").Start()
//	_, _ = proc.Wait()
//	fmt.Println(proc.PID() > 0)
//	// true
func (p *Process) PID() int {
	if len(p.pids) == 0 {
		return 0
	}
	return p.pids[0]
}

// PIDs returns an independent slice of assigned process IDs in pipeline order.
// IDs describe started stages, including stages that have already exited.
// @group Process
//
// Example: inspect pipeline IDs
//
//	proc := process.Command("go", "env", "GOOS").Start()
//	_, _ = proc.Wait()
//	fmt.Println(len(proc.PIDs()))
//	// 1
func (p *Process) PIDs() []int {
	return append([]int(nil), p.pids...)
}
