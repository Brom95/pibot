//go:build !windows

package pi

import (
	"os/exec"
	"syscall"
	"time"
)

// setChildProcessGroup makes the child the leader of a group that contains exactly the adapter's
// subtree. An agent that spawns a tool or a server of its own leaves those descendants in the child's
// group, and a daemon that kills only the direct child hands them to the supervisor: measured live, a
// ripwire process outlived the session process that started it and was killed by systemd at the end of
// the stop job rather than by the process that created it.
//
// Setpgid is what makes a signal to the group safe - it cannot reach the daemon, because the daemon is
// not in it - and what makes Cancel reach everything the child started. Without it the child sits in
// the daemon's own group, and a group signal would be a self-kill.
func setChildProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// cancelChild asks the child's process group to end with SIGTERM. It is the Cmd.Cancel the adapter
// gives the child: os/exec runs it when the command context is done, and os.Process.Kill follows a
// child that ignores the ask after WaitDelay.
func cancelChild(pid int) error {
	return syscall.Kill(-pid, syscall.SIGTERM)
}

// childProcessAlive says whether the process still exists, the way a signal to it would answer: a
// signal nobody may receive (ESRCH) is the dead one.
func childProcessAlive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// killGroup asks the group to end, and a child with no group of its own gets the direct signal.
func killGroup(pid int, sig syscall.Signal) {
	if err := syscall.Kill(-pid, sig); err != nil {
		_ = syscall.Kill(pid, sig)
	}
}

// endChildGroup ends a started child and asks its group to end with it, giving the child the grace it
// needs to close the processes it spawned. A child that ignores the ask gets the hard signal, and a
// child with no group of its own gets the direct kill. The grace is a parameter rather than a constant
// because the two callers mean different things by it: a retiring client gives the child its measured
// window (retireChildGrace), while a cut that is out of options has only the room it took back from its
// own ceiling (cutValveEscalation).
func endChildGroup(pid int, grace time.Duration) {
	killGroup(pid, syscall.SIGTERM)
	const poll = 100 * time.Millisecond
	for waited := time.Duration(0); waited < grace; waited += poll {
		if !childProcessAlive(pid) {
			return
		}
		time.Sleep(poll)
	}
	if !childProcessAlive(pid) {
		return
	}
	killGroup(pid, syscall.SIGKILL)
}
