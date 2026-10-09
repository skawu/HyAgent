//go:build windows

package resourcegov

import (
	"os"
	"syscall"
)

const stillActiveForTest = 259

// processAliveForTest is the test-side liveness probe. The governor itself never looks a process up by pid; this
// exists so a test can prove that the owned process really terminated.
func processAliveForTest(process *os.Process) bool {
	handle, err := syscall.OpenProcess(syscall.PROCESS_QUERY_INFORMATION, false, uint32(process.Pid))
	if err != nil {
		return false
	}
	defer func() { _ = syscall.CloseHandle(handle) }()
	var code uint32
	if err := syscall.GetExitCodeProcess(handle, &code); err != nil {
		return false
	}
	return code == stillActiveForTest
}
