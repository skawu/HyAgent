package desktopipc

import (
    "bufio"
    "bytes"
    "context"
    "errors"
    "fmt"
    "os"
    "os/exec"
    "strings"
    "testing"
    "time"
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

func TestViewerLeaseReopensWithoutUnlink(t *testing.T) {
    workspace := t.TempDir()
    valid, err := AcquireViewerLease(workspace)
    if err != nil { t.Fatal(err) }
    if err := valid.Close(); err != nil { t.Fatal(err) }
    // A lock file is never unlinked by Close; file identity must remain stable.
    joined, err := AcquireViewerLease(workspace)
    if err != nil { t.Fatal(err) }
    defer func() { _ = joined.Close() }()
}

// TestViewerLeaseChildHelper holds an OS shared lock in an independent process.
// It is invoked by TestViewerLeaseSurvivesAbruptWindowDeath and is not a test
// of an in-process mutex, a process registry, or a fake lease count.
func TestViewerLeaseChildHelper(t *testing.T) {
    root := os.Getenv("HYAGENT_TEST_VIEWER_CHILD_ROOT")
    if root == "" { return }
    lease, err := AcquireViewerLease(root)
    if err != nil { t.Fatalf("joining workspace viewer: %v", err) }
    defer func() { _ = lease.Close() }()
    fmt.Fprintln(os.Stdout, "VIEWER_LOCKED")
    _, _ = os.Stdin.Read(make([]byte, 1)) // parent keeps stdin open until termination
}

func TestViewerLeaseSurvivesAbruptWindowDeath(t *testing.T) {
    root := t.TempDir()
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()
    child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestViewerLeaseChildHelper$")
    child.Env = append(os.Environ(), "HYAGENT_TEST_VIEWER_CHILD_ROOT="+root)
    stdin, err := child.StdinPipe()
    if err != nil { t.Fatal(err) }
    stdout, err := child.StdoutPipe()
    if err != nil { t.Fatal(err) }
    var stderr bytes.Buffer
    child.Stderr = &stderr
    if err := child.Start(); err != nil { t.Fatal(err) }
    t.Cleanup(func() { _ = child.Process.Kill(); _ = stdin.Close() })
    ready := make(chan string, 1)
    go func() {
        line, _ := bufio.NewReader(stdout).ReadString('\n')
        ready <- line
    }()
    select {
    case line := <-ready:
        if strings.TrimSpace(line) != "VIEWER_LOCKED" {
            t.Fatalf("child did not obtain real shared lease: stdout=%q stderr=%q", line, stderr.String())
        }
    case <-ctx.Done():
        t.Fatalf("child never confirmed OS viewer lease: %v", ctx.Err())
    }
    // Parent can join alongside the separate process, but cannot request
    // runtime shutdown until the process releases its viewer lease.
    parent, err := AcquireViewerLease(root)
    if err != nil { t.Fatal(err) }
    last, err := parent.ReleaseAndClaimLast()
    if err != nil || last {
        t.Fatalf("a separate live window must block last-viewer stop: %v %v", last, err)
    }
    // Simulate an uncatchable desktop crash. The OS must release its lock
    // even though no Go defer/shutdown callback ran in that window.
    if err := child.Process.Kill(); err != nil { t.Fatal(err) }
    _ = child.Wait()
    _ = stdin.Close()
    next, err := AcquireViewerLease(root)
    if err != nil { t.Fatalf("OS did not release lease after killed window: %v", err) }
    defer func() { _ = next.Close() }()
    last, err = next.ReleaseAndClaimLast()
    if err != nil || !last {
        t.Fatalf("after crash, the next final viewer must claim the stop lease: %v %v", last, err)
    }
}
