//go:build windows

package desktopipc

import (
	"os"
	"syscall"
)

const stillActive = 259

// processAlive reports whether a pid is running. It opens the process and reads its exit code: a process whose
// exit code is still STILL_ACTIVE has not terminated. Only the single-instance and stale-record decisions use
// this; no control operation targets a pid.
func processAlive(process *os.Process) bool {
	if process == nil {
		return false
	}
	handle, err := syscall.OpenProcess(syscall.PROCESS_QUERY_INFORMATION, false, uint32(process.Pid))
	if err != nil {
		return false
	}
	defer func() { _ = syscall.CloseHandle(handle) }()
	var code uint32
	if err := syscall.GetExitCodeProcess(handle, &code); err != nil {
		return false
	}
	return code == stillActive
}
