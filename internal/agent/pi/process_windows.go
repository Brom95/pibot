//go:build windows

package pi

import (
	"errors"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

// The Windows side of the child-process seam. Windows has no process groups in the POSIX sense and no
// SIGTERM: the nearest shape is the child leading its own process group (CREATE_NEW_PROCESS_GROUP),
// which a console control event can then address without touching the daemon, and a graceful ask that
// a console child may ignore. The escalation is taskkill /T /F, which ends the child and every process
// it started. This half is measured by compilation and by the Linux suite; a Windows host has not
// exercised it, and the bridge's systemd-shaped doors (/restart, the drain) have no Windows service
// manager behind them.

// createNewProcessGroup is the CREATE_NEW_PROCESS_GROUP creation flag: the child leads its own process
// group, so a control event sent to it reaches exactly the adapter's subtree.
const createNewProcessGroup = 0x00000200

// stillActive is the exit code a running process reports (STILL_ACTIVE).
const stillActive = 259

// processQueryLimitedInformation is the PROCESS_QUERY_LIMITED_INFORMATION access right: enough to read
// the exit code of a process of the same user, and the right that survives processes the plain query
// right refuses.
const processQueryLimitedInformation = 0x1000

var (
	modkernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procGenerateConsoleCtrlEvent = modkernel32.NewProc("GenerateConsoleCtrlEvent")
)

func setChildProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup}
}

// cancelChild asks the child's process group to end with a console break. A child that installed no
// handler for it survives the ask; endChildGroup's escalation is what ends it.
func cancelChild(pid int) error {
	ret, _, err := procGenerateConsoleCtrlEvent.Call(uintptr(syscall.CTRL_BREAK_EVENT), uintptr(pid))
	if ret == 0 {
		if err != nil {
			return err
		}
		return errors.New("GenerateConsoleCtrlEvent failed with no error reported")
	}
	return nil
}

// childProcessAlive says whether the process still exists: a handle it can still be opened with, and
// an exit code that has not been written yet.
func childProcessAlive(pid int) bool {
	handle, err := syscall.OpenProcess(processQueryLimitedInformation, false, uint32(pid))
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(handle)
	var exitCode uint32
	if err := syscall.GetExitCodeProcess(handle, &exitCode); err != nil {
		return false
	}
	return exitCode == stillActive
}

// endChildGroup ends a started child and everything it started, giving the child the grace it needs
// to close its own processes before the hard end. The grace is a parameter rather than a constant
// because the two callers mean different things by it, exactly as on the unix side.
func endChildGroup(pid int, grace time.Duration) {
	_ = cancelChild(pid)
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
	_ = exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T", "/F").Run()
}
