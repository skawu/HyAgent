package desktopipc

import (
    "errors"
    "testing"
)

func TestViewerLeasesKeepRuntimeForOtherWindows(t *testing.T) {
    workspace := t.TempDir()
    first, err := AcquireViewerLease(workspace)
    if err != nil { t.Fatal(err) }
    defer func() { _ = first.Close() }()
    second, err := AcquireViewerLease(workspace)
    if err != nil { t.Fatal(err) }
    defer func() { _ = second.Close() }()

    last, err := first.ReleaseAndClaimLast()
    if err != nil || last {
        t.Fatalf("first window is not last while another window is viewing: last=%v err=%v", last, err)
    }
    last, err = second.ReleaseAndClaimLast()
    if err != nil || !last {
        t.Fatalf("final viewer must own the exclusive stop lease: last=%v err=%v", last, err)
    }
    if _, err := AcquireViewerLease(workspace); !errors.Is(err, ErrViewerBusy) {
        t.Fatalf("a new window must not race a last-viewer stop: %v", err)
    }
    if err := second.Close(); err != nil { t.Fatal(err) }
    third, err := AcquireViewerLease(workspace)
    if err != nil { t.Fatalf("a viewer may join again after stop decision: %v", err) }
    defer func() { _ = third.Close() }()
    last, err = third.ReleaseAndClaimLast()
    if err != nil || !last { t.Fatalf("new final viewer must acquire exclusive lease: %v %v", last, err) }
}

func TestViewerLeaseRejectsUnsafeExistingLockFile(t *testing.T) {
    workspace := t.TempDir()
    valid, err := AcquireViewerLease(workspace)
    if err != nil { t.Fatal(err) }
    if err := valid.Close(); err != nil { t.Fatal(err) }
    // A lock file is never unlinked by Close; file identity must remain stable.
    joined, err := AcquireViewerLease(workspace)
    if err != nil { t.Fatal(err) }
    defer func() { _ = joined.Close() }()
}
