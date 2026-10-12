//go:build windows

package desktopipc

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// WorkspaceLock is the OS-level, cross-process ownership of one workspace's runtime.
//
// It exists because the endpoint record alone cannot make the takeover decision atomically: reading the record,
// judging the previous pid and then removing and recreating the file is a check-then-act sequence that two
// starting runtimes can interleave, letting the loser delete the winner's record. The lock is therefore taken
// BEFORE the endpoint is read, taken over or published, and it is held for the whole lifetime of the runtime,
// not merely for one file write. The kernel releases it when the handle closes, so a crash or a kill frees the
// workspace without leaving a lock that has to be guessed at from a pid.
type WorkspaceLock struct {
	handle windows.Handle
	path   string
}

// lockPath is the private lock file inside the workspace runtime directory. Its existence carries no meaning:
// only the byte-range lock taken on it does, which is what makes crash recovery correct.
func lockPath(workspaceRoot string) string {
	return filepath.Join(filepath.Dir(EndpointPath(workspaceRoot)), "workspace.lock")
}

// AcquireWorkspaceLock takes the exclusive workspace ownership or fails with ErrAlreadyRunning when another live
// runtime holds it. It never removes or displaces an existing holder's state.
func AcquireWorkspaceLock(workspaceRoot string) (*WorkspaceLock, error) {
	path := lockPath(workspaceRoot)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("desktopipc: creating the runtime directory failed: %w", err)
	}
	if err := secureEndpointPath(filepath.Dir(path), true); err != nil {
		return nil, fmt.Errorf("desktopipc: private runtime directory is required: %w", err)
	}
	pathPointer, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, fmt.Errorf("desktopipc: unusable lock path %q: %w", path, err)
	}
	// Normal sharing on purpose: exclusivity comes from the range lock below, not from denying the open, so a
	// reader, an indexer or an antivirus scan cannot be mistaken for an owner.
	handle, err := windows.CreateFile(pathPointer, windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, fmt.Errorf("desktopipc: opening the workspace lock %s failed: %w", path, err)
	}
	var overlapped windows.Overlapped
	err = windows.LockFileEx(handle, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0,
		&overlapped)
	if err != nil {
		_ = windows.CloseHandle(handle)
		if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			return nil, fmt.Errorf("%w: another runtime already holds the workspace lock %s", ErrAlreadyRunning,
				path)
		}
		return nil, fmt.Errorf("desktopipc: locking the workspace %s failed: %w", path, err)
	}
	return &WorkspaceLock{handle: handle, path: path}, nil
}

// Release drops the ownership. It is safe to call more than once and after a crash the kernel has already done
// this for us.
func (l *WorkspaceLock) Release() error {
	if l == nil || l.handle == 0 {
		return nil
	}
	var overlapped windows.Overlapped
	unlockErr := windows.UnlockFileEx(l.handle, 0, 1, 0, &overlapped)
	closeErr := windows.CloseHandle(l.handle)
	l.handle = 0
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
