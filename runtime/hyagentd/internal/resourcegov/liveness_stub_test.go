//go:build !windows

package resourcegov

import (
	"errors"
	"os"
	"syscall"
)

// processAliveForTest is the test-side liveness probe on a non-Windows host.
func processAliveForTest(process *os.Process) bool {
	err := process.Signal(syscall.Signal(0))
	if err == nil {
		return true
	}
	return !errors.Is(err, os.ErrProcessDone)
}
