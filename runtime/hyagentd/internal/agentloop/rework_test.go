package agentloop

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Owner rework #88 regressions, one group per blocker (B1–B4). Each group proves the fail-closed behaviour
// the Owner review asked for, not merely that the tests still pass.

// --- B1: command result truthfulness (#104/#105) --------------------------------------------------------

// realCommand returns a command that certainly exists on this platform and exits with the given status.
func realCommand(code int) (string, []string) {
	if runtime.GOOS == "windows" {
		return "cmd.exe", []string{"/c", fmt.Sprintf("exit %d", code)}
	}
	return "/bin/sh", []string{"-c", fmt.Sprintf("exit %d", code)}
}

func stdoutCommand(text string) (string, []string) {
	if runtime.GOOS == "windows" {
		return "cmd.exe", []string{"/c", "echo " + text}
	}
	return "/bin/sh", []string{"-c", "echo " + text}
}

// TestB1RealProcessAttestation runs the real OSProcessRunner: resolution, process start, exit status and the
// semantic assertion are all real observations on this machine, not tool self-reports.
func TestB1RealProcessAttestation(t *testing.T) {
	executable, args := realCommand(0)
	tool := CommandTool{ToolSpec: ToolSpec{ToolID: "cmd.ok", Capability: CapabilityReadOnly},
		Command: executable, Args: args, AssertionName: "the command exits zero",
		Assert: func(result ProcessResult) bool { return result.ExitStatus == 0 }}

	outcome := tool.Invoke(ctx(), ToolRequest{})
	if outcome.Resolution != ResolutionResolved || !outcome.Started {
		t.Fatalf("a real command must attest resolution and start: %+v", outcome)
	}
	if outcome.ResolvedExecutable == "" || outcome.ResolvedExecutable == executable {
		// LookPath resolves to an absolute path; an unresolved name would mean no real resolution happened
		t.Fatalf("the resolved executable must be the resolved path: %+v", outcome)
	}
	if outcome.Err != nil {
		t.Fatalf("a completed command must not report an incomplete execution: %v", outcome.Err)
	}
	if state := classifyResult(outcome); state != ResultPass {
		t.Fatalf("expected PASS for a resolved, started, zero-exit asserted command, got %s (%+v)", state, outcome)
	}

	// a completed process with a rejected exit status is COMMAND_FAILED, not PASS and not uncertain
	failing := CommandTool{ToolSpec: ToolSpec{ToolID: "cmd.fail", Capability: CapabilityReadOnly},
		Command: executable, Args: func() []string { _, a := realCommand(3); return a }(),
		AssertionName: "the command exits zero",
		Assert:        func(result ProcessResult) bool { return result.ExitStatus == 0 }}
	failedOutcome := failing.Invoke(ctx(), ToolRequest{})
	if failedOutcome.Err != nil {
		t.Fatalf("a completed failing process is not an incomplete execution: %v", failedOutcome.Err)
	}
	if state := classifyResult(failedOutcome); state != ResultCommandFailed {
		t.Fatalf("expected COMMAND_FAILED for a rejected exit status, got %s", state)
	}

	// a missing binary is TOOL_NOT_FOUND: never COMMAND_FAILED and never PASS
	missing := CommandTool{ToolSpec: ToolSpec{ToolID: "cmd.missing", Capability: CapabilityReadOnly},
		Command: "hyagent-binary-that-certainly-does-not-exist-7f3a", AssertionName: "runs",
		Assert: func(ProcessResult) bool { return true }}
	missingOutcome := missing.Invoke(ctx(), ToolRequest{})
	if missingOutcome.Resolution != ResolutionNotFound || missingOutcome.Started {
		t.Fatalf("an unresolvable binary must not be started: %+v", missingOutcome)
	}
	if state := classifyResult(missingOutcome); state != ResultToolNotFound {
		t.Fatalf("expected TOOL_NOT_FOUND, got %s", state)
	}
}

// TestB1EmptyOutputIsNotAbsenceOfExecution proves both halves of the accepted rule: a satisfied assertion
// with empty output after a real invocation is PASS, while an unsatisfied assertion is ASSERTION_FAILED.
func TestB1EmptyOutputIsNotAbsenceOfExecution(t *testing.T) {
	executable, args := realCommand(0)
	passing := CommandTool{ToolSpec: ToolSpec{ToolID: "cmd.silent", Capability: CapabilityReadOnly},
		Command: executable, Args: args, AssertionName: "the exit status is accepted",
		Assert: func(result ProcessResult) bool { return result.ExitStatus == 0 }}
	outcome := passing.Invoke(ctx(), ToolRequest{})
	if strings.TrimSpace(outcome.Stdout) != "" {
		t.Fatalf("this fixture is meant to produce empty output: %q", outcome.Stdout)
	}
	if state := classifyResult(outcome); state != ResultPass {
		t.Fatalf("empty output after a real invocation with a satisfied assertion is PASS, got %s", state)
	}

	failing := CommandTool{ToolSpec: ToolSpec{ToolID: "cmd.silent-fail", Capability: CapabilityReadOnly},
		Command: executable, Args: args, AssertionName: "the expected file is listed",
		Assert: func(result ProcessResult) bool { return strings.Contains(result.Stdout, "expected-file") }}
	if state := classifyResult(failing.Invoke(ctx(), ToolRequest{})); state != ResultAssertionFailed {
		t.Fatalf("an unsatisfied assertion must be ASSERTION_FAILED, got %s", state)
	}
}

// TestB1UnattestedOutcomeCannotPass is the exact regression the Owner found: zero exit plus a satisfied
// assertion, with no resolution and no invocation attestation, must never be PASS.
func TestB1UnattestedOutcomeCannotPass(t *testing.T) {
	selfReported := ToolOutcome{ExitStatus: 0, Assertion: "everything is fine", AssertionSatisfied: true,
		Transport: "local", Stdout: "looks good"}
	if state := classifyResult(selfReported); state == ResultPass {
		t.Fatal("an outcome without resolution and start attestation must never be PASS")
	}
	if state := classifyResult(selfReported); state != ResultCommandFailed {
		t.Fatalf("expected COMMAND_FAILED for an unproven invocation, got %s", state)
	}

	unresolvedButAsserted := ToolOutcome{Resolution: ResolutionNotAttempted, Started: false, ExitStatus: 0,
		AssertionSatisfied: true, ResolvedExecutable: ""}
	if state := classifyResult(unresolvedButAsserted); state != ResultCommandFailed {
		t.Fatalf("expected COMMAND_FAILED for a not-attempted resolution, got %s", state)
	}

	resolvedButNotStarted := ToolOutcome{Resolution: ResolutionResolved, Started: false, ExitStatus: 0,
		AssertionSatisfied: true, ResolvedExecutable: "/usr/bin/true"}
	if state := classifyResult(resolvedButNotStarted); state != ResultCommandFailed {
		t.Fatalf("expected COMMAND_FAILED when no process was started, got %s", state)
	}

	// and the loop must reach the same verdict end to end
	unattested := &scriptedTool{spec: ToolSpec{ToolID: "repo.edit", Capability: CapabilityMutation,
		MutationKind: "workspace.edit"}}
	unattested.Push(ToolOutcome{ExitStatus: 0, Assertion: "asserted success", AssertionSatisfied: true})
	f := newFixtureWithTools(t, func(f *fixture) { f.override("repo.edit", unattested) })
	work := f.scriptRun(t, testWorkID, mutation("act-self-report", "repo.edit"), finalTurn("done"))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState == WorkSucceeded {
		t.Fatalf("a self-reported success must not complete the work: %+v", outcome)
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State == ResultPass {
		t.Fatalf("the durable result must not be PASS: %+v", result)
	}
	if result.ProcessStarted || result.Resolution == ResolutionResolved {
		t.Fatalf("the durable result must record the missing attestation: %+v", result)
	}
}

// TestB1NilRunnerAndNilProbeFailClosed proves that a tool with no execution route, and a probe with no
// transport, fail closed instead of fabricating success.
func TestB1NilRunnerAndNilProbeFailClosed(t *testing.T) {
	commandless := CommandTool{ToolSpec: ToolSpec{ToolID: "cmd.none", Capability: CapabilityReadOnly},
		AssertionName: "never evaluated"}
	outcome := commandless.Invoke(ctx(), ToolRequest{})
	if outcome.Resolution == ResolutionNotFound {
		t.Fatal("a missing runner is not a missing binary")
	}
	if state := classifyResult(outcome); state == ResultPass || state == ResultToolNotFound {
		t.Fatalf("a tool with no runner must fail closed as COMMAND_FAILED, got %s (%+v)", state, outcome)
	}
	if outcome.Err == nil {
		t.Fatalf("a tool with no runner must report why it could not run: %+v", outcome)
	}

	probe := HTTPProbeTool{ToolSpec: ToolSpec{ToolID: "runtime.probe", Capability: CapabilityReadOnly}}
	probeOutcome := probe.Invoke(ctx(), ToolRequest{Args: map[string]string{"endpoint": "http://127.0.0.1:9"}})
	if state := classifyResult(probeOutcome); state == ResultPass {
		t.Fatal("a probe without a transport must never report a reachable PASS")
	}
	if probeOutcome.Started {
		t.Fatalf("no exchange was performed, so nothing may claim a start: %+v", probeOutcome)
	}
	if probeOutcome.Err == nil {
		t.Fatalf("the missing transport must be reported: %+v", probeOutcome)
	}
}

// TestB1LoopRefusesUnconfiguredProbe is the loop-level form of the fabricated-probe defect: a probe tool
// without a transport must not let a work succeed.
func TestB1LoopRefusesUnconfiguredProbe(t *testing.T) {
	f := newFixtureWithTools(t, func(f *fixture) {
		f.override("runtime.probe", HTTPProbeTool{ToolSpec: ToolSpec{ToolID: "runtime.probe",
			Capability: CapabilityReadOnly}})
	})
	work := f.registerWork(t, Work{WorkID: "work.probe-unconfigured", Title: "probe without a transport",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", AdvancesEvidence: []string{testEvidence}})
	f.provider.Script(work.WorkID, ProviderResponse{Proposals: []ToolProposal{{
		ActionID: "act-probe", ToolID: "runtime.probe",
		Args: map[string]string{"endpoint": "http://127.0.0.1:11434"}}}}, finalTurn("probe complete"))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState == WorkSucceeded {
		t.Fatalf("a probe without a transport must not produce a successful work: %+v", outcome)
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State == ResultPass {
		t.Fatalf("the durable result must not be PASS: %+v", result)
	}
	if result.ProcessStarted {
		t.Fatalf("no exchange happened, so nothing may claim a start: %+v", result)
	}
}

// TestB1RealHTTPProbeAttestation performs a real exchange against a local server.
func TestB1RealHTTPProbeAttestation(t *testing.T) {
	reachable := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer reachable.Close()
	refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer refusing.Close()

	probe := func(ctx context.Context, endpoint string) (bool, error) {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return false, err
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return false, err
		}
		defer response.Body.Close()
		return response.StatusCode == http.StatusOK, nil
	}
	tool := HTTPProbeTool{ToolSpec: ToolSpec{ToolID: "runtime.probe", Capability: CapabilityReadOnly},
		Probe: probe}

	pass := tool.Invoke(ctx(), ToolRequest{Args: map[string]string{"endpoint": reachable.URL}})
	if pass.Resolution != ResolutionResolved || !pass.Started {
		t.Fatalf("a real exchange must attest resolution and start: %+v", pass)
	}
	if state := classifyResult(pass); state != ResultPass {
		t.Fatalf("an answering endpoint must be PASS, got %s", state)
	}

	// the exchange happened but the endpoint did not answer as required: ASSERTION_FAILED
	refused := tool.Invoke(ctx(), ToolRequest{Args: map[string]string{"endpoint": refusing.URL}})
	if refused.Started != true || refused.Err != nil {
		t.Fatalf("a refused exchange completed: %+v", refused)
	}
	if state := classifyResult(refused); state != ResultAssertionFailed {
		t.Fatalf("expected ASSERTION_FAILED for a non-answering endpoint, got %s", state)
	}

	// a dead endpoint: the exchange could not complete → COMMAND_FAILED
	dead := tool.Invoke(ctx(), ToolRequest{Args: map[string]string{"endpoint": "http://127.0.0.1:1"}})
	if state := classifyResult(dead); state != ResultCommandFailed {
		t.Fatalf("expected COMMAND_FAILED for an unreachable endpoint, got %s (%+v)", state, dead)
	}
}

// TestB1LoopRunsARealCommand proves the whole chain end to end with a real process, and that the durable
// Result carries the attestation facts.
func TestB1LoopRunsARealCommand(t *testing.T) {
	executable, args := stdoutCommand("pipeline-automation-applied")
	realTool := CommandTool{ToolSpec: ToolSpec{ToolID: "repo.edit", Capability: CapabilityMutation,
		MutationKind: "workspace.edit", Summary: "real command"},
		Command: executable, Args: args, AssertionName: "the command reports the applied change",
		Assert: func(result ProcessResult) bool {
			return result.ExitStatus == 0 && strings.Contains(result.Stdout, "pipeline-automation-applied")
		}}
	f := newFixtureWithTools(t, func(f *fixture) { f.override("repo.edit", realTool) })
	work := f.scriptRun(t, testWorkID, mutation("act-real", "repo.edit"), finalTurn("applied"))
	// the real command cannot produce the goal evidence, so the work must not be claimed successful
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State != ResultPass {
		t.Fatalf("the real command satisfied its assertion, so the result is PASS: %+v", result)
	}
	if result.Resolution != ResolutionResolved || !result.ProcessStarted || !result.AssertionSatisfied {
		t.Fatalf("the durable result must carry the attestation chain: %+v", result)
	}
	if result.ResolvedExecutable == "" || result.ExitStatus != 0 {
		t.Fatalf("the resolved executable and exit status must be durable: %+v", result)
	}
	if outcome.WorkState != WorkFailed || !strings.Contains(outcome.Reasons[0], testEvidence) {
		t.Fatalf("without the required evidence the work must fail and name it: %+v", outcome)
	}
}

// --- B3: cancellation must not hide in-flight mutations --------------------------------------------------

// blockingTool is a declared tool whose invocation blocks until it is released, so a cancel can be requested
// while the external side effect is genuinely in flight.
type blockingTool struct {
	spec    ToolSpec
	gate    chan struct{}
	started chan struct{}
	calls   int32
	outcome ToolOutcome
}

func (b *blockingTool) Spec() ToolSpec { return b.spec }

func (b *blockingTool) Invoke(ctx context.Context, _ ToolRequest) ToolOutcome {
	atomic.AddInt32(&b.calls, 1)
	close(b.started)
	select {
	case <-b.gate:
	case <-ctx.Done():
	}
	return b.outcome
}

func (b *blockingTool) Calls() int { return int(atomic.LoadInt32(&b.calls)) }

// TestB3CancelDuringInFlightMutation proves that a cancel cannot present a running mutation as a safe,
// terminal CANCELLED, and that the late result is still committed.
func TestB3CancelDuringInFlightMutation(t *testing.T) {
	blocking := &blockingTool{
		spec: ToolSpec{ToolID: "repo.edit", Capability: CapabilityMutation, MutationKind: "workspace.edit"},
		gate: make(chan struct{}), started: make(chan struct{}),
		outcome: attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
			ProducedEvidence: []string{testEvidence}}),
	}
	f := newFixtureWithTools(t, func(f *fixture) { f.override("repo.edit", blocking) })
	work := f.scriptRun(t, testWorkID, mutation("act-blocking", "repo.edit"), finalTurn("applied"))

	type runResult struct {
		outcome RunOutcome
		err     error
	}
	done := make(chan runResult, 1)
	go func() {
		outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
		done <- runResult{outcome: outcome, err: err}
	}()
	select {
	case <-blocking.started:
	case <-time.After(10 * time.Second):
		t.Fatal("the tool never started; the test cannot exercise an in-flight cancel")
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) == 0 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	executionID := history[0].ExecutionID

	if _, err := f.loop.RequestCancel(ctx(), executionID, "user cancelled while the tool was running"); err != nil {
		t.Fatalf("request cancel: %v", err)
	}
	_, err = f.loop.CancelExecution(ctx(), executionID, "user cancelled while the tool was running")
	if err == nil {
		t.Fatal("cancelling an execution with an in-flight mutation must not report plain success")
	}
	cancelled, err := f.loop.CurrentExecution(ctx(), executionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	if cancelled.State == ExecCancelled {
		t.Fatalf("an in-flight mutation must not be hidden behind terminal CANCELLED: %+v", cancelled)
	}
	if cancelled.State != ExecRecoveryRequired {
		t.Fatalf("expected RECOVERY_REQUIRED, got %+v", cancelled)
	}
	invocation, err := f.loop.CurrentInvocation(ctx(), cancelled.InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if invocation.State != InvocationUncertain {
		t.Fatalf("the in-flight mutation must be uncertain, not safely cancelled: %+v", invocation)
	}

	// the tool now finishes: the real result must still be committed
	close(blocking.gate)
	select {
	case result := <-done:
		if result.err != nil {
			t.Fatalf("run: %v", result.err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the run did not finish after the tool was released")
	}
	final, err := f.loop.CurrentExecution(ctx(), executionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	if final.State == ExecSucceeded {
		t.Fatalf("a cancelled run must not become successful: %+v", final)
	}
	if len(final.ResultIDs) != 1 {
		t.Fatalf("the late result must be committed, not lost: %+v", final)
	}
	result, err := f.loop.CurrentResult(ctx(), final.ResultIDs[0])
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State == "" || !result.ProcessStarted {
		t.Fatalf("the committed result must carry its real attestation: %+v", result)
	}
}

// TestB3CancelAfterCompletedResultIsTerminal proves that a cancel with nothing in flight still reaches
// CANCELLED, is idempotent, and keeps the already committed result.
func TestB3CancelAfterCompletedResultIsTerminal(t *testing.T) {
	f := newFixture(t)
	work := f.registerWork(t, Work{WorkID: "work.diagnostics", Title: "inspect", WorkClass: "work.pipeline",
		ActionClass: "work.pipeline", ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{testEvidence}})
	f.diagnostics.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "inspected", AssertionSatisfied: true}))
	f.provider.Script(work.WorkID, mutation("act-read", "diag.read"))
	// the read-only action completes and commits its result; the next provider turn then fails transiently,
	// so the attempt ends RETRY_PENDING with nothing in flight
	f.provider.FailTurn(work.WorkID, 1, fmt.Errorf("%w: session lost after the tool completed",
		ErrProviderUnavailable))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.StopReason != StopRetryPending {
		t.Fatalf("expected a retryable stop: %+v", outcome)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 || len(history[0].ResultIDs) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	resultID := history[0].ResultIDs[0]

	// nothing is in flight, so the cancel is terminal and idempotent
	cancelled, err := f.loop.CancelExecution(ctx(), history[0].ExecutionID, "cancel after the tool finished")
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if cancelled.State != ExecCancelled {
		t.Fatalf("expected CANCELLED when nothing is in flight: %+v", cancelled)
	}
	again, err := f.loop.CancelExecution(ctx(), history[0].ExecutionID, "cancel again")
	if err != nil {
		t.Fatalf("repeat cancel: %v", err)
	}
	if again.State != ExecCancelled {
		t.Fatalf("a repeated cancel must be idempotent: %+v", again)
	}
	if _, err := f.loop.CurrentResult(ctx(), resultID); err != nil {
		t.Fatalf("cancel must not erase the committed result: %v", err)
	}
	invocation, err := f.loop.CurrentInvocation(ctx(), history[0].InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if invocation.State != InvocationCompleted {
		t.Fatalf("a completed invocation must stay completed: %+v", invocation)
	}
}

// TestB3CrashAndRestartAfterInFlightCancel proves the crash path keeps the uncertainty visible.
func TestB3CrashAndRestartAfterInFlightCancel(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		ProducedEvidence: []string{testEvidence}}))
	f.crashAt("invocation.complete")
	if !simulateCrash(t, func() { _, _ = f.loop.RunWork(ctx(), work.WorkID, Budget{}) }) {
		t.Fatal("the simulated crash did not happen")
	}
	f.loop.fault = nil
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) == 0 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	executionID := history[0].ExecutionID

	// the cancel arrives while the crash left the invocation unfinished
	if _, err := f.loop.RequestCancel(ctx(), executionID, "cancel after the crash"); err != nil {
		t.Fatalf("request cancel: %v", err)
	}
	if _, err := f.loop.CancelExecution(ctx(), executionID, "cancel after the crash"); err == nil {
		t.Fatal("the cancel must not be reported as a clean cancellation")
	}
	f.restart()

	recovered, err := f.loop.CurrentExecution(ctx(), executionID)
	if err != nil {
		t.Fatalf("execution after restart: %v", err)
	}
	if recovered.State == ExecCancelled || recovered.State == ExecSucceeded {
		t.Fatalf("a crashed in-flight mutation must not be terminal: %+v", recovered)
	}
	report, err := f.loop.RecoverWork(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	invocation, err := f.loop.CurrentInvocation(ctx(), recovered.InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if invocation.State != InvocationUncertain {
		t.Fatalf("the unfinished mutation must stay uncertain across the restart: %+v (report %+v)",
			invocation, report)
	}
}

// The R2 rework replaced the previous "file proves authority" helpers (writeAuthority /
// reconcileDecision) and their test groups: uncertain-effect reconciliation now needs an accepted
// authority gate, and the R2 proofs live in r2_test.go.
