package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc"
)

// buildRealDaemon compiles the runtime this test drives, so the ownership proof runs against two independent
// operating-system processes rather than against in-process state.
func buildRealDaemon(t *testing.T) string {
	t.Helper()
	output := filepath.Join(t.TempDir(), "hyagentd.exe")
	command := exec.Command("go", "build", "-o", output, ".")
	if combined, err := command.CombinedOutput(); err != nil {
		t.Fatalf("building the runtime under test: %v: %s", err, combined)
	}
	return output
}

// daemonProcess is a real running runtime with its exit status observed asynchronously, which avoids relying on
// a Windows liveness probe to distinguish "still serving" from "already refused".
type daemonProcess struct {
	command *exec.Cmd
	stderr  *bytes.Buffer
	stdout  *bytes.Buffer
	pid     int
	done    chan error
	// finished/exitErr cache the single exit observation: the exit status is delivered exactly once on the
	// channel, so a second non-blocking read would otherwise report "still running" for a process that has
	// already gone.
	finished bool
	exitErr  error
}

// killOnCleanup guarantees that no runtime this test started outlives it. Without it an early failure (a failed
// assertion, or the race detector aborting the test) leaves a live hyagentd holding the workspace and the lock:
// that is exactly what happened while this test was being brought up, and a leaked runtime is a real defect.
func killOnCleanup(t *testing.T, process *daemonProcess) {
	t.Helper()
	t.Cleanup(func() {
		if exited, _ := process.exited(); exited {
			return
		}
		_ = process.command.Process.Kill()
		settle := time.Now().Add(15 * time.Second)
		for time.Now().Before(settle) {
			if exited, _ := process.exited(); exited {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Logf("the runtime started by this test did not exit after a kill: %q", process.stderr.String())
	})
}

func launchDaemon(t *testing.T, binary, workspace string) *daemonProcess {
	t.Helper()
	process, err := startDaemonProcess(binary, workspace, nil)
	if err != nil {
		t.Fatalf("starting a runtime: %v", err)
	}
	killOnCleanup(t, process)
	return process
}

// startDaemonProcess builds and starts a real runtime, optionally parking on a barrier first so that two
// processes can be released into the contention at the same instant. It returns errors instead of failing the
// test so it is safe to call from a goroutine.
func startDaemonProcess(binary, workspace string, release <-chan struct{}) (*daemonProcess, error) {
	command := exec.Command(binary, "--workspace", workspace)
	command.Dir = workspace
	stderr := &bytes.Buffer{}
	stdout := &bytes.Buffer{}
	command.Stderr = stderr
	command.Stdout = stdout
	process := &daemonProcess{command: command, stderr: stderr, stdout: stdout, done: make(chan error, 1)}
	if release != nil {
		<-release
	}
	if err := command.Start(); err != nil {
		return nil, err
	}
	process.pid = command.Process.Pid
	go func() { process.done <- command.Wait() }()
	return process, nil
}

func (d *daemonProcess) exited() (bool, error) {
	if d.finished {
		return true, d.exitErr
	}
	select {
	case err := <-d.done:
		d.finished = true
		d.exitErr = err
		return true, err
	default:
		return false, nil
	}
}

// deadPID returns a pid that has certainly been used and released, so the endpoint record written for it is
// genuinely stale. The point of the test is that the ownership decision must not depend on this pid anyway.
func deadPID(t *testing.T) int {
	t.Helper()
	binary, err := exec.LookPath("cmd.exe")
	if err != nil {
		t.Skipf("TOOL_NOT_FOUND: cmd.exe is required for the stale-pid fixture: %v", err)
	}
	command := exec.Command(binary, "/c", "exit", "0")
	if err := command.Run(); err != nil {
		t.Fatalf("running the stale-pid fixture: %v", err)
	}
	return command.Process.Pid
}

// TestWorkspaceOwnershipIsExclusiveAcrossProcesses is the R3-A1 proof: two real Windows processes compete for a
// workspace that holds a stale endpoint record. Exactly one must become the owner, the other must fail clearly,
// the loser must not delete the winner's record, and a killed owner must release the workspace so a later runtime
// can take over.
func TestWorkspaceOwnershipIsExclusiveAcrossProcesses(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the cross-process ownership proof targets the shipped Windows runtime")
	}
	binary := buildRealDaemon(t)
	workspace := t.TempDir()

	stale := desktopipc.Endpoint{ProtocolVersion: desktopipc.ProtocolVersion,
		AppVersion: desktopipc.ApplicationVersion, RuntimeInstanceID: "rt-stale-owner", PID: deadPID(t),
		Port: 1, WorkspaceID: "ws-stale", SessionToken: "stale-bearer-value", FactsSchemaVersion: 11,
		StartedUnixMS: time.Now().Add(-time.Hour).UnixMilli()}
	stalePath, err := desktopipc.WriteEndpoint(workspace, stale)
	if err != nil {
		t.Fatalf("writing the stale endpoint fixture: %v", err)
	}

	// Release both processes at the same instant so they really contend for the stale record.
	release := make(chan struct{})
	started := make(chan *daemonProcess, 2)
	startErrs := make(chan error, 2)
	var waiting sync.WaitGroup
	for index := 0; index < 2; index++ {
		waiting.Add(1)
		go func() {
			defer waiting.Done()
			process, err := startDaemonProcess(binary, workspace, release)
			if err != nil {
				startErrs <- err
				return
			}
			started <- process
		}()
	}
	time.Sleep(150 * time.Millisecond) // both goroutines are now parked on the barrier
	close(release)
	waiting.Wait()
	if len(startErrs) > 0 {
		t.Fatalf("starting the competing runtimes: %v", <-startErrs)
	}
	first := <-started
	second := <-started
	// registered on the test goroutine, which owns the exit observations
	killOnCleanup(t, first)
	killOnCleanup(t, second)

	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		firstExited, _ := first.exited()
		secondExited, _ := second.exited()
		if firstExited || secondExited {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}

	// Settle: a loser must terminate on its own; the winner keeps serving.
	settled := time.Now().Add(20 * time.Second)
	var losers []*daemonProcess
	var winner *daemonProcess
	for time.Now().Before(settled) {
		losers = nil
		winner = nil
		for _, candidate := range []*daemonProcess{first, second} {
			if exited, _ := candidate.exited(); exited {
				losers = append(losers, candidate)
			} else {
				winner = candidate
			}
		}
		if len(losers) == 1 && winner != nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if winner == nil || len(losers) != 1 {
		t.Fatalf("exactly one runtime must own the workspace; winner=%v losers=%d", winner != nil, len(losers))
	}
	for _, loser := range losers {
		_, waitErr := loser.exited()
		if waitErr == nil {
			t.Fatalf("the losing runtime must refuse the workspace and exit non-zero, got a clean exit")
		}
		if !strings.Contains(loser.stderr.String(), "already has a live runtime") {
			t.Fatalf("the loser must report the honest classification, stderr was: %q", loser.stderr.String())
		}
	}

	// The winner published its own record, replacing the stale one, and the losers did not delete it.
	record, err := desktopipc.ReadEndpoint(workspace)
	if err != nil {
		t.Fatalf("the winner must have a published endpoint record: %v", err)
	}
	if record.PID != winner.pid {
		t.Fatalf("the endpoint must name the owning process: record pid=%d winner pid=%d", record.PID, winner.pid)
	}
	if record.RuntimeInstanceID == stale.RuntimeInstanceID {
		t.Fatal("the stale record must have been taken over, not left in place")
	}
	if _, err := os.Stat(stalePath); err != nil {
		t.Fatalf("the winner's record must still exist after the losers exited: %v", err)
	}

	// Kill the owner: the kernel releases the lock with the process, so the workspace becomes takeable again
	// without anyone having to trust a pid from a file.
	if err := winner.command.Process.Kill(); err != nil {
		t.Fatalf("killing the owner: %v", err)
	}
	// The single Wait belongs to the goroutine that started this process: waiting here as well would race with
	// it (and the race detector says so). The exit is observed through the cached helper instead.
	awaitExit(t, winner, 20*time.Second, "the killed owner must be reaped")
	after := launchDaemon(t, binary, workspace)
	recovered := time.Now().Add(25 * time.Second)
	tookOver := false
	for time.Now().Before(recovered) {
		if exited, _ := after.exited(); exited {
			_, waitErr := after.exited()
			t.Fatalf("a fresh runtime must take over the killed owner's workspace, it exited instead: %v (%q)",
				waitErr, after.stderr.String())
		}
		record, err := desktopipc.ReadEndpoint(workspace)
		if err == nil && record.PID == after.pid {
			tookOver = true
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if !tookOver {
		t.Fatalf("the fresh runtime never published its own record after the crash: %q", after.stderr.String())
	}
	_ = after.command.Process.Kill()
	awaitExit(t, after, 20*time.Second, "the recovery runtime must be reaped")
}

// awaitExit observes the single exit of a started process through its cached result, so a test never calls
// Wait a second time and never races with the goroutine that owns it.
func awaitExit(t *testing.T, process *daemonProcess, timeout time.Duration, message string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if exited, _ := process.exited(); exited {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("%s (%q)", message, process.stderr.String())
}
