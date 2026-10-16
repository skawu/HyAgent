//go:build windows

package desktopipc

import (
    "errors"
    "fmt"
    "os"
    "path/filepath"

    "golang.org/x/sys/windows"
)

// ErrViewerBusy identifies a transient workspace viewer handoff. No runtime
// session credentials or accepted Work authority are held by a viewer lease.
var ErrViewerBusy = errors.New("desktopipc: workspace viewer handoff in progress")

// ViewerLease records one desktop window's right to observe a workspace.
// Multiple windows hold shared OS byte-range locks. The last departing window
// may convert its lease to an exclusive lock before asking Runtime to stop.
// The OS releases every lock on process termination; no PID guessing, counter
// files, or client-authored accepted facts are used.
type ViewerLease struct {
    handle windows.Handle
    path string
    state uint8 // 0 closed, 1 shared, 2 exclusive
}

func viewerLeasePath(root string) string {
    return filepath.Join(filepath.Dir(EndpointPath(root)), "viewers.lock")
}

// AcquireViewerLease joins an existing set of workspace viewers. It never
// starts, adopts or owns hyagentd. A closing last viewer temporarily holds an
// exclusive lease, making new joins fail closed until its stop RPC finishes.
func AcquireViewerLease(root string) (*ViewerLease, error) {
    path := viewerLeasePath(root)
    if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
        return nil, fmt.Errorf("desktopipc: creating private viewer directory failed: %w", err)
    }
    if err := secureEndpointPath(filepath.Dir(path), true); err != nil {
        return nil, fmt.Errorf("desktopipc: secure viewer directory is required: %w", err)
    }
    if info, err := os.Lstat(path); err == nil {
        if !info.Mode().IsRegular() {
            return nil, fmt.Errorf("desktopipc: viewer lock must be a regular file: %s", path)
        }
    } else if !os.IsNotExist(err) {
        return nil, err
    }
    ptr, err := windows.UTF16PtrFromString(path)
    if err != nil {
        return nil, err
    }
    handle, err := windows.CreateFile(ptr, windows.GENERIC_READ|windows.GENERIC_WRITE,
        windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
        nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_NORMAL, 0)
    if err != nil {
        return nil, fmt.Errorf("desktopipc: opening viewer lease failed: %w", err)
    }
    lease := &ViewerLease{handle: handle, path: path}
    if err := secureEndpointPath(path, false); err != nil {
        _ = lease.Close()
        return nil, fmt.Errorf("desktopipc: securing viewer lease failed: %w", err)
    }
    var ov windows.Overlapped
    if err := windows.LockFileEx(handle, windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &ov); err != nil {
        _ = lease.Close()
        if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
            return nil, ErrViewerBusy
        }
        return nil, fmt.Errorf("desktopipc: joining workspace viewers failed: %w", err)
    }
    lease.state = 1
    return lease, nil
}

// ReleaseAndClaimLast releases this window's shared lock and tries to claim an
// exclusive stop lease. A true result means no other viewer is attached at
// the instant of the claim. Keep the returned lease open until GraceStop has
// answered: new viewers cannot attach during the stop decision.
func (l *ViewerLease) ReleaseAndClaimLast() (bool, error) {
    if l == nil || l.state != 1 {
        return false, errors.New("desktopipc: no shared viewer lease to release")
    }
    var ov windows.Overlapped
    if err := windows.UnlockFileEx(l.handle, 0, 1, 0, &ov); err != nil {
        _ = l.Close()
        return false, fmt.Errorf("desktopipc: releasing shared viewer lease failed: %w", err)
    }
    l.state = 0
    ov = windows.Overlapped{}
    if err := windows.LockFileEx(l.handle,
        windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
        0, 1, 0, &ov); err != nil {
        _ = l.Close()
        if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
            return false, nil // another window remains: do NOT request GraceStop
        }
        return false, fmt.Errorf("desktopipc: probing last viewer failed: %w", err)
    }
    l.state = 2
    return true, nil
}

// Close ends either a shared viewer lease or an exclusive stop lease.
// It is safe to call more than once and never removes the lock file (unlinking
// the inode could allow two distinct groups of viewers).
func (l *ViewerLease) Close() error {
    if l == nil || l.handle == 0 {
        return nil
    }
    var unlockErr error
    if l.state != 0 {
        var ov windows.Overlapped
        unlockErr = windows.UnlockFileEx(l.handle, 0, 1, 0, &ov)
    }
    closeErr := windows.CloseHandle(l.handle)
    l.handle = 0
    l.state = 0
    if unlockErr != nil { return unlockErr }
    return closeErr
}
