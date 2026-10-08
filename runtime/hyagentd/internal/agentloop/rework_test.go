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

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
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

// --- B2: uncertain recovery authority --------------------------------------------------------------------

// uncertainInvocation drives one work into the uncertain state through a real crash while a mutation was in
// flight, and returns the fixture, the work and the uncertain invocation.
func uncertainInvocation(t *testing.T) (*fixture, Work, ToolInvocation) {
	t.Helper()
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		ProducedEvidence: []string{testEvidence}}))
	f.crashAt("invocation.complete")
	if !simulateCrash(t, func() { _, _ = f.loop.RunWork(ctx(), work.WorkID, Budget{}) }) {
		t.Fatal("the simulated crash did not happen")
	}
	f.loop.fault = nil
	f.restart()
	if _, err := f.loop.RecoverWork(ctx(), work.WorkID); err != nil {
		t.Fatalf("recover: %v", err)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) == 0 || len(history[0].InvocationIDs) == 0 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	invocation, err := f.loop.CurrentInvocation(ctx(), history[0].InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if invocation.State != InvocationUncertain {
		t.Fatalf("expected an uncertain invocation, got %+v", invocation)
	}
	return f, work, invocation
}

// assertFenceStillClosed proves the retry fence is still enforcing: the same action is refused and the tool
// does not run again.
func assertFenceStillClosed(t *testing.T, f *fixture, work Work) {
	t.Helper()
	before := f.edit.Calls()
	f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		ProducedEvidence: []string{testEvidence}}))
	outcome, err := f.loop.RetryWork(ctx(), work.WorkID, "should be fenced", Budget{})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if outcome.StopReason != StopRecovery || outcome.WorkState != WorkFailed {
		t.Fatalf("the fence must still refuse the action: %+v", outcome)
	}
	if f.edit.Calls() != before {
		t.Fatalf("the tool must not run while the fence is closed: %d -> %d", before, f.edit.Calls())
	}
	invocation, err := f.loop.CurrentInvocation(ctx(), currentUncertainInvocationID(t, f, work))
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if invocation.State != InvocationUncertain {
		t.Fatalf("the invocation must stay uncertain: %+v", invocation)
	}
}

func currentUncertainInvocationID(t *testing.T, f *fixture, work Work) string {
	t.Helper()
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	for _, execution := range history {
		for _, invocationID := range execution.InvocationIDs {
			invocation, err := f.loop.CurrentInvocation(ctx(), invocationID)
			if err == nil && invocation.State == InvocationUncertain {
				return invocationID
			}
		}
	}
	t.Fatal("no uncertain invocation found")
	return ""
}

// TestB2ArbitraryTextCannotReleaseFence proves that neither free text nor a malformed decision can open the
// fence (the exact B2 defect).
func TestB2ArbitraryTextCannotReleaseFence(t *testing.T) {
	f, work, invocation := uncertainInvocation(t)
	authority := f.writeAuthority(t, "docs/implementation/authority.md", "an accepted authority artifact")

	cases := map[string]RecoveryDecision{
		"not attributable": {DecisionID: "d1", Outcome: RecoveryNotApplied, AuthorizationRef: authority,
			Reason: "trust me", Evidence: []RecoveryEvidence{{EvidenceID: "e1",
				Kind: RecoveryEvidenceAcceptedAuthority, Locator: authority}}},
		"no authorization": {DecisionID: "d2", ResolvedBy: "operator", Outcome: RecoveryNotApplied,
			Reason: "trust me", Evidence: []RecoveryEvidence{{EvidenceID: "e1",
				Kind: RecoveryEvidenceAcceptedAuthority, Locator: authority}}},
		"authorization does not resolve": {DecisionID: "d3", ResolvedBy: "operator",
			Outcome: RecoveryNotApplied, AuthorizationRef: "docs/does-not-exist.md", Reason: "trust me",
			Evidence: []RecoveryEvidence{{EvidenceID: "e1", Kind: RecoveryEvidenceAcceptedAuthority,
				Locator: authority}}},
		"no evidence": {DecisionID: "d4", ResolvedBy: "operator", Outcome: RecoveryNotApplied,
			AuthorizationRef: authority, Reason: "trust me"},
		"fabricated evidence": {DecisionID: "d5", ResolvedBy: "operator", Outcome: RecoveryNotApplied,
			AuthorizationRef: authority, Reason: "trust me",
			Evidence: []RecoveryEvidence{{EvidenceID: "e1", Kind: RecoveryEvidenceAcceptedAuthority,
				Locator: "docs/invented-evidence.md"}}},
		"undeclared observing tool": {DecisionID: "d6", ResolvedBy: "operator", Outcome: RecoveryNotApplied,
			AuthorizationRef: authority, Reason: "inspected with a tool that does not exist",
			Evidence: []RecoveryEvidence{{EvidenceID: "e1", Kind: RecoveryEvidenceToolObservation,
				Locator: "not.a.declared.tool"}}},
		"unproven not-started claim": {DecisionID: "d7", ResolvedBy: "operator", Outcome: RecoveryNotApplied,
			AuthorizationRef: authority, Reason: "assume it never ran",
			Evidence: []RecoveryEvidence{{EvidenceID: "e1", Kind: RecoveryEvidenceInvocationNotStarted,
				Locator: invocation.InvocationID}}},
		"unknown outcome": {DecisionID: "d8", ResolvedBy: "operator", Outcome: "PROBABLY_FINE",
			AuthorizationRef: authority, Reason: "trust me",
			Evidence: []RecoveryEvidence{{EvidenceID: "e1", Kind: RecoveryEvidenceAcceptedAuthority,
				Locator: authority}}},
		"applied without effect": {DecisionID: "d9", ResolvedBy: "operator",
			Outcome: RecoveryAppliedReconciled, AuthorizationRef: authority, Reason: "it happened",
			Evidence: []RecoveryEvidence{{EvidenceID: "e1", Kind: RecoveryEvidenceAcceptedAuthority,
				Locator: authority}}},
		"no reason": {DecisionID: "d10", ResolvedBy: "operator", Outcome: RecoveryNotApplied,
			AuthorizationRef: authority, Evidence: []RecoveryEvidence{{EvidenceID: "e1",
				Kind: RecoveryEvidenceAcceptedAuthority, Locator: authority}}},
	}
	for name, decision := range cases {
		t.Run(name, func(t *testing.T) {
			if _, _, err := f.loop.ReconcileUncertainInvocation(ctx(), invocation.InvocationID, decision); err == nil {
				t.Fatalf("the decision %q must not release the fence", name)
			}
			current, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
			if err != nil {
				t.Fatalf("invocation: %v", err)
			}
			if current.State != InvocationUncertain || current.RecoveryDecisionID != "" {
				t.Fatalf("the invocation must stay uncertain with no decision: %+v", current)
			}
		})
	}
	if _, err := f.loop.CurrentRecoveryDecision(ctx(), "d1"); err == nil {
		t.Fatal("a refused decision must not be recorded")
	}
	assertFenceStillClosed(t, f, work)
}

// TestB2AuthorizedReconciliationReleasesFence proves the positive path: a resolvable authority plus verified
// evidence releases the fence and records the decision durably.
func TestB2AuthorizedReconciliationReleasesFence(t *testing.T) {
	f, work, invocation := uncertainInvocation(t)
	authority := f.writeAuthority(t, "docs/implementation/authority.md",
		"accepted decision: the assistant may retry the edit once the effect is reconciled")

	decision := f.reconcileDecision(t, invocation.InvocationID, authority)
	reconciled, stored, err := f.loop.ReconcileUncertainInvocation(ctx(), invocation.InvocationID, decision)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if reconciled.State != InvocationNotRun || reconciled.RecoveryDecisionID != decision.DecisionID {
		t.Fatalf("the reconciled invocation must record its decision: %+v", reconciled)
	}
	if stored.AuthorizationPath == "" || stored.Outcome != RecoveryNotApplied || len(stored.Evidence) != 1 ||
		stored.Evidence[0].ResolvedDigest == "" {
		t.Fatalf("the decision must record the verified authority and evidence: %+v", stored)
	}

	// the fence is now open, but only through a new attempt with a new admission
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		ProducedEvidence: []string{testEvidence}}))
	f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	outcome, err := f.loop.RetryWork(ctx(), work.WorkID, "after authorized reconciliation", Budget{})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if outcome.WorkState != WorkSucceeded {
		t.Fatalf("after a verified reconciliation the action may run again: %+v", outcome)
	}
}

// TestB2FenceStateSurvivesRestart proves that neither an unreleased nor a released fence can be bypassed by
// restarting.
func TestB2FenceStateSurvivesRestart(t *testing.T) {
	f, work, invocation := uncertainInvocation(t)
	f.restart()
	assertFenceStillClosed(t, f, work)

	authority := f.writeAuthority(t, "docs/implementation/authority.md", "accepted reconciliation authority")
	decision := f.reconcileDecision(t, invocation.InvocationID, authority)
	if _, _, err := f.loop.ReconcileUncertainInvocation(ctx(), invocation.InvocationID, decision); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	f.restart()

	after, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
	if err != nil {
		t.Fatalf("invocation after restart: %v", err)
	}
	if after.State != InvocationNotRun || after.RecoveryDecisionID != decision.DecisionID {
		t.Fatalf("the released fence must survive a restart: %+v", after)
	}
	stored, err := f.loop.CurrentRecoveryDecision(ctx(), decision.DecisionID)
	if err != nil {
		t.Fatalf("decision after restart: %v", err)
	}
	if stored.AuthorizationRef != authority || stored.ResolvedBy == "" || len(stored.Evidence) != 1 {
		t.Fatalf("the durable decision must survive a restart: %+v", stored)
	}
	// the decision is append-only: it cannot be rewritten to release something else
	if _, _, err := f.loop.ReconcileUncertainInvocation(ctx(), invocation.InvocationID, decision); err == nil {
		t.Fatal("an already reconciled invocation must not be reconciled twice")
	}
}

// TestB2NotStartedEvidenceIsVerifiedByDurableFacts proves that a "never started" claim is accepted only when
// the recorded result proves it.
func TestB2NotStartedEvidenceIsVerifiedByDurableFacts(t *testing.T) {
	f, work, invocation := uncertainInvocation(t)
	authority := f.writeAuthority(t, "docs/implementation/authority.md", "accepted reconciliation authority")

	decision := f.reconcileDecision(t, invocation.InvocationID, authority)
	decision.Outcome = RecoveryNotApplied
	decision.Evidence = []RecoveryEvidence{{EvidenceID: "e-not-started",
		Kind: RecoveryEvidenceInvocationNotStarted, Locator: invocation.InvocationID}}
	if _, _, err := f.loop.ReconcileUncertainInvocation(ctx(), invocation.InvocationID, decision); err == nil {
		t.Fatal("an unproven not-started claim must be refused")
	}
	assertFenceStillClosed(t, f, work)

	// a committed result that proves the process never started is the verified form of that claim
	f2 := newFixture(t)
	work2 := f2.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f2.edit.Push(attested(ToolOutcome{Resolution: ResolutionNotFound, Started: false, ExitStatus: -1,
		Stderr: "no such binary"}))
	if _, err := f2.loop.RunWork(ctx(), work2.WorkID, Budget{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	_, notStarted := firstInvocation(t, f2, work2.WorkID)
	if notStarted.State == InvocationUncertain {
		t.Fatalf("a mutation that never started is not uncertain: %+v", notStarted)
	}
	if _, err := f2.loop.CurrentResult(ctx(), notStarted.ResultID); err != nil {
		t.Fatalf("result: %v", err)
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

// --- B4: no evidence cannot be closed by a provider's word -----------------------------------------------

// TestB4ProviderFinalAloneCannotCompleteWork is the exact B4 regression.
func TestB4ProviderFinalAloneCannotCompleteWork(t *testing.T) {
	f := newFixture(t)
	work := f.registerWork(t, Work{WorkID: "work.no-evidence", Title: "work that declares no evidence",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", MutatesWorkspace: true})
	f.provider.Script(work.WorkID, finalTurn("everything is done, trust me"))

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkSucceeded {
		// expected: the provider's own claim cannot close the work
		if outcome.WorkState != WorkFailed {
			t.Fatalf("unexpected work state: %+v", outcome)
		}
		if !strings.Contains(outcome.Reasons[0], "completion basis") {
			t.Fatalf("the refusal must name the missing basis: %v", outcome.Reasons)
		}
	} else {
		t.Fatalf("a provider turn must not complete a work with no evidence and no action: %+v", outcome)
	}
	reloaded, err := f.loop.CurrentWork(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("work: %v", err)
	}
	if reloaded.State == WorkSucceeded || reloaded.CompletionBasis != "" {
		t.Fatalf("no completion basis may be recorded: %+v", reloaded)
	}
	explanation, err := f.loop.ExplainExecution(ctx(), outcome.ExecutionID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.AcceptanceClaimed {
		t.Fatal("the loop may never claim acceptance")
	}
}

// TestB4UnauthorizedNoOpIsRefused proves that a declared no-op needs a resolvable authorization and a reason.
func TestB4UnauthorizedNoOpIsRefused(t *testing.T) {
	cases := map[string]NoOpAuthorization{
		"unresolvable authority": {Authority: "docs/no-such-authority.md", Reason: "declared no-op"},
		"no authority":           {Reason: "declared no-op"},
		"no reason":              {Authority: "docs/implementation/p0a-native-agent-loop-contract-v1.md"},
	}
	for name, declaration := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			work := f.registerWork(t, Work{WorkID: "work.noop", Title: "declared no-op",
				WorkClass: "work.pipeline", ActionClass: "work.pipeline",
				ServesOutcome: "pipeline setup time reduced by 50%", MutatesWorkspace: true,
				NoOpCompletion: &declaration})
			f.provider.Script(work.WorkID, finalTurn("nothing to do"))
			outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			if outcome.WorkState != WorkFailed || outcome.CompletionBasis != "" {
				t.Fatalf("an unauthorized no-op must not complete the work: %+v", outcome)
			}
			if !strings.Contains(outcome.Reasons[0], "no-op") {
				t.Fatalf("the refusal must explain the no-op gap: %v", outcome.Reasons)
			}
		})
	}
}

// TestB4AuthorizedNoOpCompletes proves the one legitimate zero-evidence path.
func TestB4AuthorizedNoOpCompletes(t *testing.T) {
	f := newFixture(t)
	authority := f.writeAuthority(t, "docs/implementation/no-op-authority.md",
		"accepted decision: this work is satisfied by an existing artifact, no new action is required")
	work := f.registerWork(t, Work{WorkID: "work.noop-ok", Title: "authorized no-op",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", MutatesWorkspace: true,
		NoOpCompletion: &NoOpAuthorization{Authority: authority, Reason: "already satisfied by an accepted artifact"}})
	f.provider.Script(work.WorkID, finalTurn("nothing to do"))

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkSucceeded || outcome.CompletionBasis != CompletionAuthorizedNoOp {
		t.Fatalf("an authorized no-op must complete with its own basis: %+v", outcome)
	}
	reloaded, err := f.loop.CurrentWork(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("work: %v", err)
	}
	if reloaded.CompletionBasis != CompletionAuthorizedNoOp || reloaded.CompletionAuthority != authority {
		t.Fatalf("the basis and its authority must be durable: %+v", reloaded)
	}
	if len(reloaded.CompletionFacts) == 0 {
		t.Fatalf("the completion facts must be auditable: %+v", reloaded)
	}
	// an authorized no-op is still not acceptance
	// the loop has no acceptance capability at all: the query either refuses or reports "not accepted"
	accepted, err := f.loop.RequirementAccepted(ctx(), "REQ-none")
	if err == nil && accepted {
		t.Fatal("a no-op must not create acceptance")
	}
}

// TestB4ActionBackedCompletion proves that real action facts may close a work that declares no evidence, and
// that the basis is recorded.
func TestB4ActionBackedCompletion(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true}))
	work := f.registerWork(t, Work{WorkID: "work.action-backed", Title: "delivery with no declared evidence",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", MutatesWorkspace: true})
	f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkSucceeded || outcome.CompletionBasis != CompletionActionBacked {
		t.Fatalf("a real passing action may close the work: %+v", outcome)
	}
	if len(outcome.CompletionFacts) == 0 {
		t.Fatalf("the action facts must be recorded: %+v", outcome)
	}
}

// TestB4EvidenceBackedBasisIsRecorded proves the ordinary evidence path records its own basis and still fails
// when the evidence is missing.
func TestB4EvidenceBackedBasisIsRecorded(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		ProducedEvidence: []string{testEvidence}}))
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkSucceeded || outcome.CompletionBasis != CompletionEvidenceBacked {
		t.Fatalf("expected evidence-backed completion: %+v", outcome)
	}
	if len(outcome.CompletionFacts) != 1 || !strings.Contains(outcome.CompletionFacts[0], testEvidence) {
		t.Fatalf("the evidence fact must name the evidence and its fact id: %+v", outcome.CompletionFacts)
	}

	// the same work without its evidence fails, and no basis is recorded
	f2 := newFixture(t)
	f2.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true}))
	work2 := f2.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	outcome2, err := f2.loop.RunWork(ctx(), work2.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome2.WorkState != WorkFailed || outcome2.CompletionBasis != "" {
		t.Fatalf("a work with declared evidence must not complete without it: %+v", outcome2)
	}
	if !strings.Contains(outcome2.Reasons[0], testEvidence) {
		t.Fatalf("the missing evidence must be named: %v", outcome2.Reasons)
	}
}

// TestB4GoalStopConditionStillStops proves the stop-condition path is unaffected by the completion basis.
func TestB4GoalStopConditionStillStops(t *testing.T) {
	f := newFixture(t)
	contract := testContract()
	contract.StopConditions = []string{"STOP_IF_BUDGET_EXHAUSTED"}
	grant := f.mutationGrant(t, "act-revise-contract", goalguard.MutationGoalRevision)
	current, err := f.guard.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("current goal: %v", err)
	}
	if _, err := f.guard.ReviseGoal(ctx(), grant, contract); err != nil {
		t.Fatalf("revise contract: %v", err)
	}
	_ = current
	work := f.registerWork(t, f.standardWork(testWorkID))
	// a provider that never finishes forces the bounded loop to stop
	f.provider.Script(work.WorkID, mutation("act-read", "diag.read"))
	f.diagnostics.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "inspected", AssertionSatisfied: true}))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{MaxTurns: 1})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.StopReason != StopBudget && outcome.StopReason != StopConditionHit {
		t.Fatalf("a bounded run must stop: %+v", outcome)
	}
	if outcome.WorkState == WorkSucceeded && outcome.CompletionBasis == "" {
		t.Fatalf("a success must never appear without a basis: %+v", outcome)
	}
}
