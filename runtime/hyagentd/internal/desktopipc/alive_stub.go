//go:build !windows

package desktopipc

import (
	"errors"
	"os"
	"syscall"
)

// processAlive reports whether a pid is running, using the standard signal-0 probe on a non-Windows host.
func processAlive(process *os.Process) bool {
	if process == nil {
		return false
	}
	err := process.Signal(syscall.Signal(0))
	if err == nil {
		return true
	}
	return !errors.Is(err, os.ErrProcessDone)
}
