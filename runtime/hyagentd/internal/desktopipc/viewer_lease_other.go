//go:build !windows

package desktopipc

import (
    "errors"
    "fmt"
    "os"
    "path/filepath"
    "syscall"
)

var ErrViewerBusy = errors.New("desktopipc: workspace viewer handoff in progress")

// ViewerLease is an OS-managed shared flock on one workspace's private viewer
// file. A last viewer holds an exclusive flock during the Runtime stop RPC.
type ViewerLease struct {
    file *os.File
    state uint8 // 0 closed, 1 shared, 2 exclusive
}

func viewerLeasePath(root string) string {
    return filepath.Join(filepath.Dir(EndpointPath(root)), "viewers.lock")
}

func AcquireViewerLease(root string) (*ViewerLease, error) {
    path := viewerLeasePath(root)
    if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
        return nil, err
    }
    if info, err := os.Lstat(path); err == nil {
        if !info.Mode().IsRegular() { return nil, fmt.Errorf("desktopipc: viewer lock is not a regular file") }
    } else if !os.IsNotExist(err) {
        return nil, err
    }
    file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
    if err != nil { return nil, err }
    if err := file.Chmod(0o600); err != nil { _ = file.Close(); return nil, err }
    if err := syscall.Flock(int(file.Fd()), syscall.LOCK_SH|syscall.LOCK_NB); err != nil {
        _ = file.Close()
        if errors.Is(err, syscall.EWOULDBLOCK) { return nil, ErrViewerBusy }
        return nil, fmt.Errorf("desktopipc: joining workspace viewers failed: %w", err)
    }
    return &ViewerLease{file: file, state: 1}, nil
}

func (l *ViewerLease) ReleaseAndClaimLast() (bool, error) {
    if l == nil || l.file == nil || l.state != 1 {
        return false, errors.New("desktopipc: no shared viewer lease to release")
    }
    if err := syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN); err != nil {
        _ = l.Close()
        return false, err
    }
    l.state = 0
    if err := syscall.Flock(int(l.file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
        _ = l.Close()
        if errors.Is(err, syscall.EWOULDBLOCK) { return false, nil }
        return false, fmt.Errorf("desktopipc: probing last viewer failed: %w", err)
    }
    l.state = 2
    return true, nil
}

func (l *ViewerLease) Close() error {
    if l == nil || l.file == nil { return nil }
    var unlockErr error
    if l.state != 0 { unlockErr = syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN) }
    closeErr := l.file.Close()
    l.file = nil
    l.state = 0
    if unlockErr != nil { return unlockErr }
    return closeErr
}
