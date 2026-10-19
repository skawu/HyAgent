package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// probeTool is the minimal accepted tool the seeded loop needs; the bridge tests never invoke it.
type probeTool struct{}

func (probeTool) Spec() agentloop.ToolSpec {
	return agentloop.ToolSpec{ToolID: "tool.workbench.probe", Capability: agentloop.CapabilityReadOnly,
		Summary: "read-only probe used by the workbench bridge test"}
}

func (probeTool) Invoke(_ context.Context, _ agentloop.ToolRequest) agentloop.ToolOutcome {
	return agentloop.ToolOutcome{Resolution: agentloop.ResolutionResolved, Started: true,
		ResolvedExecutable: "in-process fixture", Transport: "in-process",
		Assertion: "the probe ran", AssertionSatisfied: true, SideEffect: agentloop.SideEffectNotStarted,
		Summary: "probe ran"}
}

// seedAcceptedWorkspace writes genuine accepted facts (a Goal and one Work) through the accepted APIs, so the
// bridge tests exercise the real Runtime projection instead of a hand-made JSON fixture.
func seedAcceptedWorkspace(t *testing.T, workID string) string {
	t.Helper()
	workspace := t.TempDir()
	guard, err := goalguard.Open(context.Background(), workspace)
	if err != nil {
		t.Fatalf("opening the accepted goal guard: %v", err)
	}
	contract := goalguard.GoalContract{
		Why:              "ship a governed desktop workbench",
		StateChange:      "the workbench reflects accepted runtime truth",
		ExpectedOutcome:  "a real Workbench connected to a real runtime",
		Scope:            []string{"work.desktop"},
		OutOfScope:       []string{"work.unrelated"},
		Invariants:       []string{"the renderer never holds the bearer"},
		RequiredEvidence: []string{"ev.workbench"},
		Acceptance:       []string{"owner review"},
		StopConditions:   []string{"STOP_IF_CANCELLED"},
		BlockingBoundary: "blocked only when the runtime cannot be reached",
		HumanDecisions:   []string{"scope change"},
	}
	if _, err := guard.BootstrapGoal(context.Background(), "goal.p0a08", contract); err != nil {
		t.Fatalf("bootstrapping the accepted goal: %v", err)
	}
	if err := guard.Close(); err != nil {
		t.Fatalf("closing the goal guard: %v", err)
	}
	registry, err := agentloop.NewToolRegistry(probeTool{})
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	loop, err := agentloop.Open(context.Background(), workspace, agentloop.Options{
		Provider: agentloop.NewScriptedProvider(), Tools: registry})
	if err != nil {
		t.Fatalf("opening the accepted loop: %v", err)
	}
	defer func() { _ = loop.Close() }()
	if _, err := loop.RegisterWork(context.Background(), agentloop.Work{WorkID: workID,
		Title: "serve the desktop workbench", WorkClass: "work.desktop", ActionClass: "work.desktop",
		ServesOutcome: contract.ExpectedOutcome}); err != nil {
		t.Fatalf("registering the accepted work: %v", err)
	}
	publishAllowedWork(t, workspace, workID)
	return workspace
}

// publishAllowedWork publishes a genuine Goal Guard allowed-work set through the accepted admission flow, so the
// bridge is tested against a real Guard exposure rather than an invented one. The boundary is recorded as already
// cleared, which is the accepted shape for "recovery satisfied, this work is still allowed".
func publishAllowedWork(t *testing.T, workspace, workID string) {
	t.Helper()
	guard, err := goalguard.Open(context.Background(), workspace)
	if err != nil {
		t.Fatalf("reopening the accepted goal guard: %v", err)
	}
	defer func() { _ = guard.Close() }()
	current, err := guard.CurrentGoal(context.Background())
	if err != nil {
		t.Fatalf("reading the accepted goal: %v", err)
	}
	decision, err := guard.Admit(context.Background(), goalguard.AdmissionRequest{
		ActionID:         "act.boundary.workbench",
		GoalID:           current.GoalID,
		ExpectedRevision: current.Revision,
		ServesOutcome:    current.Contract.ExpectedOutcome,
		AdvancesEvidence: append([]string{}, current.Contract.RequiredEvidence...),
		ActionClass:      "work.desktop",
		MutationClass:    goalguard.MutationBlockingBoundary,
	})
	if err != nil {
		t.Fatalf("admitting the boundary mutation: %v", err)
	}
	if !decision.Allowed || decision.Grant == nil {
		t.Fatalf("the accepted guard refused a legitimate boundary admission: %+v", decision)
	}
	if _, err := guard.SetBlockingBoundary(context.Background(), decision.Grant, goalguard.BlockingBoundary{
		BlockerID:      "blocker.workbench.fixture",
		BlockerType:    "VERIFICATION_PENDING",
		BlockedOutcome: current.Contract.ExpectedOutcome,
		AffectedWork:   []string{},
		StillAllowedWork: []string{
			workID,
		},
		ForbiddenExpansion:         []string{"work.unrelated"},
		SafetyAuthorityConsequence: "unrelated work stays closed",
		Freshness:                  "current",
		RecoveryCondition:          "the accepted review completes",
		Cleared:                    true,
	}); err != nil {
		t.Fatalf("publishing the allowed work set: %v", err)
	}
}

// buildDaemon builds the real standalone runtime that the packaged Workbench starts.
func buildDaemon(t *testing.T) string {
	t.Helper()
	output := filepath.Join(t.TempDir(), "hyagentd.exe")
	command := exec.Command("go", "build", "-o", output, "../cmd/hyagentd")
	if combined, err := command.CombinedOutput(); err != nil {
		t.Fatalf("building the real daemon: %v: %s", err, combined)
	}
	return output
}

// installDaemonBesideTestBinary reproduces the packaged layout: the daemon sits next to the application binary,
// which is the only place StartRuntime will look.
func installDaemonBesideTestBinary(t *testing.T, built string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatalf("resolving the test binary: %v", err)
	}
	payload, err := os.ReadFile(built)
	if err != nil {
		t.Fatalf("reading the built daemon: %v", err)
	}
	destination := filepath.Join(filepath.Dir(self), "hyagentd.exe")
	if err := os.WriteFile(destination, payload, 0o755); err != nil {
		t.Fatalf("installing the daemon beside the application: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(destination) })
}

// TestBridgeWithoutWorkspaceRefusesEveryOperation proves the UI cannot reach the Runtime before a real
// workspace was chosen: no dial, no spawn, no projection.
func TestBridgeWithoutWorkspaceRefusesEveryOperation(t *testing.T) {
	bridge := &Bridge{}
	if snapshot := bridge.Snapshot(); snapshot.Connection != "NO_WORKSPACE" ||
		!strings.Contains(snapshot.Detail, "请先选择本地工作区") {
		t.Fatalf("an unselected workbench must not project anything: %+v", snapshot)
	}
	if snapshot := bridge.FocusWork("work.desktop.anything"); snapshot.Connection != "NO_WORKSPACE" {
		t.Fatalf("focus must be refused before a workspace exists: %+v", snapshot)
	}
	if snapshot := bridge.StartRuntime(); snapshot.Connection != "NO_WORKSPACE" {
		t.Fatalf("the runtime must not be started before a workspace exists: %+v", snapshot)
	}
}

// TestBridgeReportsViolatedEndpointsHonestly proves the UI is told the truth for an absent runtime, a
// foreign-workspace endpoint and an incompatible protocol version, and that no such endpoint is displaced.
func TestBridgeReportsViolatedEndpointsHonestly(t *testing.T) {
	absent := seedAcceptedWorkspace(t, "work.desktop.absent")
	absentBridge := &Bridge{root: absent}
	defer absentBridge.shutdown(context.Background())
	snapshot := absentBridge.Snapshot()
	if snapshot.Connection != "DISCONNECTED" || !strings.Contains(snapshot.Detail, "尚未连接到真实 hyagentd") {
		t.Fatalf("an absent runtime must be reported as disconnected: %+v", snapshot)
	}

	for name, endpoint := range map[string]desktopipc.Endpoint{
		"foreign workspace": {ProtocolVersion: desktopipc.ProtocolVersion, AppVersion: desktopipc.ApplicationVersion,
			RuntimeInstanceID: "rt-foreign", PID: os.Getpid(), Port: 65001, WorkspaceID: "ws-foreign",
			SessionToken: "foreign-token", FactsSchemaVersion: 11, StartedUnixMS: time.Now().UnixMilli()},
		"incompatible protocol": {ProtocolVersion: 99, AppVersion: desktopipc.ApplicationVersion,
			RuntimeInstanceID: "rt-protocol", PID: os.Getpid(), Port: 65002, WorkspaceID: "ws-foreign",
			SessionToken: "protocol-token", FactsSchemaVersion: 11, StartedUnixMS: time.Now().UnixMilli()},
	} {
		t.Run(name, func(t *testing.T) {
			workspace := seedAcceptedWorkspace(t, "work.desktop."+strings.ReplaceAll(name, " ", "."))
			path, err := desktopipc.WriteEndpoint(workspace, endpoint)
			if err != nil {
				t.Fatalf("writing the endpoint record: %v", err)
			}
			bridge := &Bridge{root: workspace}
			t.Cleanup(func() { bridge.shutdown(context.Background()) })
			result := bridge.Snapshot()
			if result.Connection != "DISCONNECTED" {
				t.Fatalf("%s must be refused, not projected: %+v", name, result)
			}
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("a refused endpoint must never be displaced: %v", err)
			}
		})
	}
}

// TestBridgeStartRuntimeConnectsProjectsAcceptedTruthAndStopsIdleRuntime is the real end-to-end path the
// renderer drives: start the packaged sibling daemon, project accepted truth, refuse a non-allowed Work,
// never carry the bearer, and ask an idle runtime to stop when the window closes.
func TestBridgeStartRuntimeConnectsProjectsAcceptedTruthAndStopsIdleRuntime(t *testing.T) {
	if goruntime.GOOS != "windows" {
		t.Skip("the packaged sibling daemon layout is a Windows layout")
	}
	const workID = "work.desktop.bridge"
	workspace := seedAcceptedWorkspace(t, workID)
	installDaemonBesideTestBinary(t, buildDaemon(t))

	bridge := &Bridge{root: workspace}
	t.Cleanup(func() { bridge.shutdown(context.Background()) })
	snapshot := bridge.StartRuntime()
	if snapshot.Connection != "CONNECTED" {
		t.Fatalf("the packaged daemon must really connect: %+v", snapshot)
	}
	if snapshot.Goal.ID != "goal.p0a08" || snapshot.Goal.State == "" || snapshot.Goal.Outcome == "" {
		t.Fatalf("the connected snapshot must carry the real accepted goal: %+v", snapshot.Goal)
	}
	if len(snapshot.AllowedWork) == 0 {
		t.Fatalf("the connected snapshot must carry the real Goal Guard allowed work set: %+v", snapshot)
	}
	allowed := false
	for _, candidate := range snapshot.AllowedWork {
		if candidate == workID {
			allowed = true
		}
	}
	if !allowed {
		t.Fatalf("the registered accepted work must be allowed: %v", snapshot.AllowedWork)
	}

	// The bearer lives only in the private endpoint record; it must never reach the renderer.
	endpoint, err := desktopipc.ReadEndpoint(workspace)
	if err != nil {
		t.Fatalf("reading the private endpoint record: %v", err)
	}
	if endpoint.SessionToken == "" {
		t.Fatal("this end-to-end proof needs a real session token to look for")
	}
	if endpoint.LaunchMode != desktopipc.LaunchModeWorkbench {
		t.Fatalf("the sibling daemon must attest its explicit Workbench lifecycle policy: %q", endpoint.LaunchMode)
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("encoding the renderer snapshot: %v", err)
	}
	if strings.Contains(string(encoded), endpoint.SessionToken) || strings.Contains(string(encoded), "sessionToken") ||
		strings.Contains(strings.ToLower(string(encoded)), "token") {
		t.Fatalf("the renderer snapshot must never carry bearer metadata: %s", encoded)
	}

	focused := bridge.FocusWork(workID)
	if !focused.Work.Present || focused.Work.ID != workID || focused.Work.State == "" {
		t.Fatalf("a Goal Guard allowed work must be focusable with its real state: %+v", focused.Work)
	}
	refused := bridge.FocusWork("work.desktop.not-allowed")
	if refused.Work.Present || !strings.Contains(refused.Detail, "不在当前 Goal Guard 允许查看") {
		t.Fatalf("a work outside the allowed set must be refused: %+v", refused)
	}

	// Closing the window asks the idle runtime to stop through its own fact-based decision.
	bridge.shutdown(context.Background())
	waitUntil(t, 15*time.Second, func() bool {
		_, err := desktopipc.DialWorkspace(context.Background(), workspace)
		return errors.Is(err, desktopipc.ErrNoEndpoint)
	}, "the idle runtime must exit and remove its endpoint after the window closed")
}

// processAlive reports whether a pid is a live process on this host, and is deliberately strict: an unreadable
// probe answer is reported as alive rather than silently turning into a PASS.
func processAlive(t *testing.T, pid int) bool {
	t.Helper()
	output, err := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/FO", "CSV", "/NH").CombinedOutput()
	if err != nil {
		t.Logf("the process probe could not be answered for pid %d: %v", pid, err)
		return true
	}
	line := strings.TrimSpace(string(output))
	if !strings.HasPrefix(line, "\"") {
		return false // the "no tasks match" answer is not a CSV row
	}
	fields := strings.Split(line, ",")
	if len(fields) < 2 {
		return false
	}
	return strings.Trim(fields[0], "\"") == "hyagentd.exe" && strings.Trim(fields[1], "\"") == fmt.Sprintf("%d", pid)
}

// TestTwoWindowsShareOneRuntimeAndCoordinateWindowClose is the multi-window case the R3 report left NOT_RUN: two
// Workbench windows on one workspace must share a single runtime instead of racing to spawn a second one; closing
// the window that started that runtime must not displace the other window's observation beyond the runtime's own
// accepted fact-based stop decision; and the remaining window must recover the same accepted truth afterwards.
//
// Two Bridge values model two windows exactly as two installed Workbench instances do, because the window close
// hook (main.go OnShutdown -> Bridge.shutdown) and the join decision (StartRuntime refusing to displace a live
// endpoint) are the whole of the coordination logic, and both are exercised here against a real daemon process.
func TestTwoWindowsShareOneRuntimeAndCoordinateWindowClose(t *testing.T) {
	if goruntime.GOOS != "windows" {
		t.Skip("the packaged sibling daemon layout is a Windows layout")
	}
	const workID = "work.desktop.two.windows"
	workspace := seedAcceptedWorkspace(t, workID)
	installDaemonBesideTestBinary(t, buildDaemon(t))

	// The window that starts the runtime, and a second window opened on the same workspace.
	starter := &Bridge{root: workspace}
	second := &Bridge{root: workspace}
	t.Cleanup(func() { second.shutdown(context.Background()); starter.shutdown(context.Background()) })

	first := starter.StartRuntime()
	if first.Connection != "CONNECTED" {
		t.Fatalf("the first window must really connect to the packaged daemon: %+v", first)
	}
	owned, err := desktopipc.ReadEndpoint(workspace)
	if err != nil {
		t.Fatalf("reading the endpoint the first window created: %v", err)
	}
	if !processAlive(t, owned.PID) {
		t.Fatalf("the runtime the first window started must be a live process: pid %d", owned.PID)
	}

	// The second window must join that runtime, not spawn a competing daemon for the same workspace.
	joined := second.StartRuntime()
	if joined.Connection != "CONNECTED" {
		t.Fatalf("the second window must join the running runtime: %+v", joined)
	}
	shared, err := desktopipc.ReadEndpoint(workspace)
	if err != nil {
		t.Fatalf("reading the endpoint after the second window connected: %v", err)
	}
	if shared.PID != owned.PID || shared.RuntimeInstanceID != owned.RuntimeInstanceID {
		t.Fatalf("two windows on one workspace must share one runtime: owned=%d/%s shared=%d/%s",
			owned.PID, owned.RuntimeInstanceID, shared.PID, shared.RuntimeInstanceID)
	}
	if joined.Goal.ID != first.Goal.ID || len(joined.AllowedWork) != len(first.AllowedWork) {
		t.Fatalf("both windows must observe the same accepted truth: %+v vs %+v", first.Goal, joined.Goal)
	}

	// Closing the starter must NOT stop a daemon while another window is
	// actively viewing the same workspace. This is an OS viewer lease rule,
	// separate from the Runtime's fact-based Work shutdown decision.
	starter.shutdown(context.Background())
	stillConnected := second.Snapshot()
	if stillConnected.Connection != "CONNECTED" || stillConnected.Goal.ID != first.Goal.ID {
		t.Fatalf("closing one of two workspace viewers must not disconnect the survivor: %+v", stillConnected)
	}
	if !processAlive(t, owned.PID) {
		t.Fatalf("the runtime must remain alive for its second viewer: pid %d", owned.PID)
	}
	unchanged, err := desktopipc.ReadEndpoint(workspace)
	if err != nil || unchanged.PID != owned.PID || unchanged.RuntimeInstanceID != owned.RuntimeInstanceID {
		t.Fatalf("the surviving window must observe the same runtime instance: %+v %v", unchanged, err)
	}

	// Only the final window may request graceful shutdown. The daemon itself
	// still owns the decision whether its accepted Work can be stopped.
	second.shutdown(context.Background())
	waitUntil(t, 20*time.Second, func() bool {
		_, err := desktopipc.DialWorkspace(context.Background(), workspace)
		return errors.Is(err, desktopipc.ErrNoEndpoint)
	}, "the idle runtime must exit after its last window closes")
	if processAlive(t, owned.PID) {
		t.Fatalf("the idle runtime must exit after the last viewer: pid %d", owned.PID)
	}
}

func waitUntil(t *testing.T, timeout time.Duration, condition func() bool, message string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Fatal(message)
}

func TestShutdownWaitsForInflightLaunchAndRejectsLateStart(t *testing.T) {
	workspace := t.TempDir()
	viewer, err := desktopipc.AcquireViewerLease(workspace)
	if err != nil {
		t.Fatal(err)
	}
	launchDone := make(chan struct{})
	bridge := &Bridge{root: workspace, viewer: viewer, launching: true, launchDone: launchDone}
	shutdownDone := make(chan struct{})
	go func() {
		bridge.shutdown(context.Background())
		close(shutdownDone)
	}()
	t.Cleanup(func() {
		bridge.mu.Lock()
		if bridge.launchDone != nil {
			close(bridge.launchDone)
			bridge.launchDone = nil
		}
		bridge.mu.Unlock()
		select {
		case <-shutdownDone:
		case <-time.After(5 * time.Second):
			t.Error("simulated window shutdown did not complete")
		}
	})
	// Closing a window must fence new starts immediately and wait for a
	// launch already in flight before releasing the last viewer lease.
	waitUntil(t, 5*time.Second, func() bool {
		bridge.mu.RLock()
		defer bridge.mu.RUnlock()
		return bridge.closing
	}, "shutdown never marked the window as closing")
	select {
	case <-shutdownDone:
		t.Fatal("shutdown detached the viewer before the pending launch settled")
	default:
	}
	if result := bridge.StartRuntime(); result.Connection != "UNAVAILABLE" {
		t.Fatalf("a closing window must not start another daemon: %+v", result)
	}
	bridge.mu.Lock()
	bridge.launching = false
	bridge.launchDone = nil
	close(launchDone) // simulate the deferred completion of StartRuntime
	bridge.mu.Unlock()
	select {
	case <-shutdownDone:
	case <-time.After(5 * time.Second):
		t.Fatal("shutdown did not finish after the launch settled")
	}
	bridge.mu.RLock()
	root, attached := bridge.root, bridge.viewer
	bridge.mu.RUnlock()
	if root != "" || attached != nil {
		t.Fatal("shutdown retained workspace state or a viewer lease")
	}
	again, err := desktopipc.AcquireViewerLease(workspace)
	if err != nil {
		t.Fatalf("shutdown left its OS viewer lease held: %v", err)
	}
	defer func() { _ = again.Close() }()
}

// TestAnExternalRuntimeSurvivesTheLastWorkbenchViewer enforces the
// responsibility boundary: access to a valid workspace, accepted Goal, and
// session-authenticated IPC does NOT mean Workbench owns the daemon process.
func TestAnExternalRuntimeSurvivesTheLastWorkbenchViewer(t *testing.T) {
	if goruntime.GOOS != "windows" {
		t.Skip("the actual packaged Windows daemon lifecycle is the target")
	}
	workspace := seedAcceptedWorkspace(t, "work.desktop.external.daemon")
	daemon := buildDaemon(t)
	command := exec.Command(daemon, "--workspace", workspace)
	command.Dir = workspace
	if err := command.Start(); err != nil {
		t.Fatalf("launching an independent CLI daemon: %v", err)
	}
	t.Cleanup(func() {
		_ = command.Process.Kill()
		_ = command.Wait()
	})
	waitUntil(t, 20*time.Second, func() bool {
		endpoint, err := desktopipc.ReadEndpoint(workspace)
		return err == nil && endpoint.PID == command.Process.Pid
	}, "the independently started daemon never published an endpoint")
	original, err := desktopipc.ReadEndpoint(workspace)
	if err != nil {
		t.Fatal(err)
	}
	if original.LaunchMode != "" {
		t.Fatalf("external CLI runtimes must not silently opt into Workbench shutdown: %q", original.LaunchMode)
	}
	bridge := &Bridge{root: workspace}
	view := bridge.Snapshot()
	if view.Connection != "CONNECTED" {
		t.Fatalf("an independent daemon must remain viewable over authentic IPC: %+v", view)
	}
	bridge.shutdown(context.Background())
	if !processAlive(t, original.PID) {
		t.Fatalf("closing the final viewer killed an independently started daemon: pid %d", original.PID)
	}
	still, err := desktopipc.DialWorkspace(context.Background(), workspace)
	if err != nil {
		t.Fatalf("external Runtime must retain its own lifecycle after the last viewer closes: %v", err)
	}
	defer func() { _ = still.Close() }()
	if still.Endpoint().RuntimeInstanceID != original.RuntimeInstanceID {
		t.Fatal("closing a viewer must never replace an independently owned Runtime instance")
	}
}

// TestWorkspaceSwitchIsFencedDuringRuntimeLaunch covers the in-flight
// StartRuntime / directory-picker interleaving without pretending an actual
// native Windows chooser appeared. A refused switch must keep the old root
// and must NOT leak a viewer lease into the rejected workspace.
func TestWorkspaceSwitchIsFencedDuringRuntimeLaunch(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	bridge := &Bridge{root: from, launching: true}
	result := bridge.attachWorkspace(to)
	if result.Connection != "STARTING" {
		t.Fatalf("an in-flight daemon launch must refuse workspace replacement: %+v", result)
	}
	bridge.mu.RLock()
	actual := bridge.root
	bridge.mu.RUnlock()
	if actual != from {
		t.Fatalf("switch changed the active launch workspace: got %q want %q", actual, from)
	}
	// Rejected selection must have closed its provisional lease.
	lease, err := desktopipc.AcquireViewerLease(to)
	if err != nil {
		t.Fatalf("a refused switch leaked a viewer lease: %v", err)
	}
	last, err := lease.ReleaseAndClaimLast()
	if err != nil || !last {
		t.Fatalf("a rejected switch must not leave a viewer on the new workspace: last=%v err=%v", last, err)
	}
	if err := lease.Close(); err != nil {
		t.Fatal(err)
	}
	bridge.mu.Lock()
	bridge.launching = false
	bridge.mu.Unlock()
	// Once launch is settled, an actual selection may safely enter the
	// workspace; without a Runtime it honestly reports disconnected.
	accepted := bridge.attachWorkspace(to)
	if accepted.Workspace != to || accepted.Connection != "DISCONNECTED" {
		t.Fatalf("completed launch must allow selecting the new workspace: %+v", accepted)
	}
	bridge.shutdown(context.Background())
}

// TestClosingWorkbenchRejectsLateViewerAndRuntimeTruth ensures no network
// status poll can recreate a viewer after native shutdown started, nor
// publish a stale CONNECTED/allowed-Work projection from an earlier RPC.
func TestClosingWorkbenchRejectsLateViewerAndRuntimeTruth(t *testing.T) {
	root := t.TempDir()
	bridge := &Bridge{root: root, closing: true}
	if err := bridge.ensureViewerLease(root); err == nil {
		t.Fatal("a closing window acquired a new OS viewer lease")
	}
	if snapshot := bridge.Snapshot(); snapshot.Connection != "UNAVAILABLE" {
		t.Fatalf("closed window projected Runtime facts: %+v", snapshot)
	}
	if snapshot := bridge.FocusWork("work.secret"); snapshot.Connection != "UNAVAILABLE" {
		t.Fatalf("closed window focused accepted Work: %+v", snapshot)
	}
	late := Snapshot{Connection: "CONNECTED", Workspace: root, AllowedWork: []string{"work.secret"},
		Goal: GoalView{ID: "goal.outdated"}, Work: WorkView{Present: true, ID: "work.secret"}}
	result := bridge.acceptCurrentProjection(root, "", late, true)
	if result.Connection != "UNAVAILABLE" || len(result.AllowedWork) != 0 ||
		result.Work.Present || result.Goal.ID != "" {
		t.Fatalf("late successful RPC leaked accepted truth into a closed window: %+v", result)
	}
	// The verifier must be able to claim LAST immediately: closing state
	// must not have leaked a shared viewer lease.
	viewer, err := desktopipc.AcquireViewerLease(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = viewer.Close() }()
	last, err := viewer.ReleaseAndClaimLast()
	if err != nil || !last {
		t.Fatalf("closing window retained a phantom viewer: last=%v err=%v", last, err)
	}
}

// TestWorkbenchRejectsOutdatedWorkspaceAndFocusProjections pins the actual
// post-RPC guard without requiring a mock gRPC transport or a Wails window.
func TestWorkbenchRejectsOutdatedWorkspaceAndFocusProjections(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	stale := Snapshot{Connection: "CONNECTED", Workspace: root, Goal: GoalView{ID: "goal.old"},
		AllowedWork: []string{"work.old"}}
	bridge := &Bridge{root: other}
	if result := bridge.acceptCurrentProjection(root, "", stale, true); result.Connection != "UNAVAILABLE" ||
		result.Goal.ID != "" || len(result.AllowedWork) != 0 {
		t.Fatalf("switched workspace displayed a late old goal: %+v", result)
	}
	bridge = &Bridge{root: root, focus: "work.new"}
	if result := bridge.acceptCurrentProjection(root, "work.old", stale, true); result.Connection != "UNAVAILABLE" ||
		result.Goal.ID != "" || len(result.AllowedWork) != 0 {
		t.Fatalf("changed Work focus displayed a previous allowed work: %+v", result)
	}
	fresh := Snapshot{Connection: "CONNECTED", Workspace: root, AllowedWork: []string{"work.new"}}
	if result := bridge.acceptCurrentProjection(root, "work.new", fresh, false); result.Connection != "CONNECTED" {
		t.Fatalf("current authorized response should remain viewable: %+v", result)
	}
	bridge.mu.RLock()
	focus := bridge.focus
	bridge.mu.RUnlock()
	if focus != "" {
		t.Fatalf("revoked Work focus was retained after Goal Guard revoked permission: %q", focus)
	}
}

// TestAFailedLaunchReapsTheDaemonItStarted covers the other half of the launch
// lifecycle: when the sibling daemon starts but never publishes an endpoint
// inside the bounded window, the window must reap the child it created instead
// of leaving an unowned Runtime behind. A foreign endpoint is never killed, so
// this uses a stand-in that simply never publishes.
func TestAFailedLaunchReapsTheDaemonItStarted(t *testing.T) {
	if goruntime.GOOS != "windows" {
		t.Skip("the packaged sibling layout is a Windows layout")
	}
	output := filepath.Join(t.TempDir(), "hyagentd.exe")
	build := exec.Command("go", "build", "-o", output, "./testdata/sleeper")
	if combined, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the non-publishing daemon stand-in: %v: %s", err, combined)
	}
	installDaemonBesideTestBinary(t, output)

	bridge := &Bridge{root: t.TempDir()}
	started := time.Now()
	result := bridge.StartRuntime()
	if result.Connection != "ERROR" || !strings.Contains(result.Detail, "已回收") {
		t.Fatalf("a launch that never publishes an endpoint must be reaped and reported: %+v", result)
	}
	if elapsed := time.Since(started); elapsed < 5*time.Second {
		t.Fatalf("the bounded launch window must elapse before reaping, took %s", elapsed)
	}
}
