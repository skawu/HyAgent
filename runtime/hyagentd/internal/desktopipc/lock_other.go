//go:build !windows

package desktopipc

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// WorkspaceLock is the OS-level, cross-process ownership of one workspace's runtime. This is the POSIX
// implementation of the same contract as the Windows one: an advisory lock on a lock file, held for the whole
// lifetime of the runtime, released by the kernel when the process dies. The Windows build is the shipped
// target; this file only has to keep the package portable and behave the same way for tests on other platforms.
type WorkspaceLock struct {
	file *os.File
	path string
}

func lockPath(workspaceRoot string) string {
	return filepath.Join(filepath.Dir(EndpointPath(workspaceRoot)), "workspace.lock")
}

// AcquireWorkspaceLock takes the exclusive workspace ownership or fails with ErrAlreadyRunning.
func AcquireWorkspaceLock(workspaceRoot string) (*WorkspaceLock, error) {
	path := lockPath(workspaceRoot)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("desktopipc: creating the runtime directory failed: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("desktopipc: opening the workspace lock %s failed: %w", path, err)
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("%w: another runtime already holds the workspace lock %s", ErrAlreadyRunning,
				path)
		}
		return nil, fmt.Errorf("desktopipc: locking the workspace %s failed: %w", path, err)
	}
	return &WorkspaceLock{file: file, path: path}, nil
}

// Release drops the ownership; the kernel also drops it if the process dies.
func (l *WorkspaceLock) Release() error {
	if l == nil || l.file == nil {
		return nil
	}
	unlockErr := syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	closeErr := l.file.Close()
	l.file = nil
	if unlockErr != nil {
		return fmt.Errorf("desktopipc: releasing the workspace lock %s failed: %w", l.path, unlockErr)
	}
	if closeErr != nil {
		return fmt.Errorf("desktopipc: closing the workspace lock %s failed: %w", l.path, closeErr)
	}
	return nil
}

// Path reports the lock file location, for diagnostics only.
func (l *WorkspaceLock) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}
