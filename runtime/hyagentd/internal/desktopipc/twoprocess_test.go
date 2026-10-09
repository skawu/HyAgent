package desktopipc

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// TestTwoCoreProcessLifecycle proves TP02-01/TP02-02 with real OS processes: the actual hyagentd executable is
// started, the desktop-side client connects over the typed local contract, a second runtime for the same
// workspace is refused, the admitted graceful stop ends the runtime, and a restart reads the accepted facts.
func TestTwoCoreProcessLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("the two-process lifecycle test builds and starts the real runtime")
	}
	binary := buildRuntime(t)

	workspace := t.TempDir()
	guard, err := goalguard.Open(context.Background(), workspace)
	if err != nil {
		t.Fatalf("opening the accepted goal guard: %v", err)
	}
	if _, err := guard.BootstrapGoal(context.Background(), "goal.p0a08", testContract()); err != nil {
		t.Fatalf("bootstrapping the goal: %v", err)
	}
	if err := guard.Close(); err != nil {
		t.Fatalf("closing the goal guard fixture: %v", err)
	}

	reportPath := filepath.Join(t.TempDir(), "runtime-report.json")
	first := startRuntime(t, binary, workspace, reportPath)
	firstPID := first.Process.Pid
	if firstPID == os.Getpid() {
		t.Fatal("the runtime must be a separate core process")
	}

	client, err := waitForRuntime(t, workspace)
	if err != nil {
		t.Fatalf("connecting to the started runtime: %v", err)
	}
	defer func() { _ = client.Close() }()
	if client.Endpoint().PID != firstPID {
		t.Fatalf("the endpoint record must name the started runtime: record=%d process=%d", client.Endpoint().PID,
			firstPID)
	}

	// the projection is derived from the accepted facts the fixture wrote before the runtime started
	status, err := client.Status(context.Background(), "")
	if err != nil {
		t.Fatalf("status from the real runtime: %v", err)
	}
	if status.GetGoal().GetGoalId() != "goal.p0a08" || status.GetFactsSchemaVersion() != 11 {
		t.Fatalf("the real runtime must project the accepted facts: %+v", status.GetGoal())
	}

	// a second runtime for the same workspace must be refused: no daemon per window, no competing writer
	second := exec.Command(binary, "--workspace", workspace)
	second.Dir = workspace
	output, err := second.CombinedOutput()
	if err == nil {
		t.Fatalf("a second runtime for the same workspace must be refused, got output %q", string(output))
	}
	if !contains(string(output), ErrAlreadyRunning.Error()) {
		t.Fatalf("the refusal must name the live runtime, got %q", string(output))
	}

	// the admitted graceful stop ends an idle runtime in a bounded time
	stop, err := client.GraceStop(context.Background(), "test: idle close")
	if err != nil {
		t.Fatalf("grace stop: %v", err)
	}
	if !stop.GetAccepted() || !stop.GetRuntimeWillExit() {
		t.Fatalf("an idle runtime must accept a grace stop: %+v", stop)
	}
	if err := waitForExit(first, 15*time.Second); err != nil {
		t.Fatalf("the runtime did not exit after the admitted stop: %v", err)
	}
	if _, err := os.Stat(EndpointPath(workspace)); err == nil {
		t.Fatal("a stopped runtime must remove its endpoint record")
	}

	// a restart reads the accepted facts again: durable truth survived the process boundary
	restarted := startRuntime(t, binary, workspace, "")
	defer func() {
		_ = restarted.Process.Kill()
		_, _ = restarted.Process.Wait()
	}()
	reconnected, err := waitForRuntime(t, workspace)
	if err != nil {
		t.Fatalf("reconnecting after the restart: %v", err)
	}
	defer func() { _ = reconnected.Close() }()
	if reconnected.Endpoint().PID == firstPID {
		t.Fatal("the restart must be a new runtime instance")
	}
	after, err := reconnected.Status(context.Background(), "")
	if err != nil {
		t.Fatalf("status after the restart: %v", err)
	}
	if after.GetGoal().GetGoalId() != status.GetGoal().GetGoalId() ||
		after.GetGoal().GetRevision() != status.GetGoal().GetRevision() {
		t.Fatalf("a restart must project the same accepted goal: before=%+v after=%+v", status.GetGoal(),
			after.GetGoal())
	}
}

// buildRuntime builds the real runtime executable into a temporary directory.
func buildRuntime(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "hyagentd")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	command := exec.Command("go", "build", "-o", binary, "./cmd/hyagentd")
	// the test runs with its own package as the working directory, so the build is anchored at the module root
	command.Dir = filepath.Join("..", "..")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("building the runtime executable failed: %v\n%s", err, string(output))
	}
	if _, err := os.Stat(binary); err != nil {
		t.Fatalf("the built runtime executable is missing: %v", err)
	}
	return binary
}

func startRuntime(t *testing.T, binary, workspace, reportPath string) *exec.Cmd {
	t.Helper()
	args := []string{"--workspace", workspace, "--global-limit", "2", "--project-limit", "1"}
	if reportPath != "" {
		args = append(args, "--report", reportPath)
	}
	command := exec.Command(binary, args...)
	command.Dir = workspace
	command.Stdout = os.Stderr
	command.Stderr = os.Stderr
	if err := command.Start(); err != nil {
		t.Fatalf("starting the runtime: %v", err)
	}
	return command
}

func waitForRuntime(t *testing.T, workspace string) (*Client, error) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		client, err := DialWorkspace(context.Background(), workspace)
		if err == nil {
			return client, nil
		}
		lastErr = err
		time.Sleep(200 * time.Millisecond)
	}
	return nil, fmt.Errorf("the runtime endpoint never became usable: %w", lastErr)
}

func waitForExit(command *exec.Cmd, timeout time.Duration) error {
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			var exitError *exec.ExitError
			if errors.As(err, &exitError) {
				return nil
			}
			return err
		}
		return nil
	case <-time.After(timeout):
		return fmt.Errorf("the runtime did not exit within %s", timeout)
	}
}

func contains(haystack, needle string) bool {
	if needle == "" {
		return true
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
