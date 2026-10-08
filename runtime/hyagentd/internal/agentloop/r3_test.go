package agentloop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// Owner R3 rework proofs (#88). Each test names the reviewed counterexample it closes: Work completion must be
// bound to this Work's declared obligations (R3-P0-1), a started mutation's self-declared "no effect" cannot
// escape the retry fence (R3-P0-2), and recovery must be write-free across the whole history when a legacy
// invariant violation exists (R3-P1-3). The unsupported positive recovery path is reported, never faked.

// --- R3-P0-1: Work completion truth ---------------------------------------------------------------------

// TestR3P01NoOpDeclarationIsNotWorkCompletionAuthority is the reviewed counterexample: an accepted
// Requirement A plus a new, still-unexecuted mutating Work B that declares NoOpCompletion must NOT succeed.
func TestR3P01NoOpDeclarationIsNotWorkCompletionAuthority(t *testing.T) {
	f := newFixture(t)
	const requirementID = "REQ-pipeline-shared"
	// the requirement really is accepted through the accepted Requirement Realization authority path
	f.acceptRequirement(t, requirementID)
	accepted, err := f.loop.RequirementAccepted(ctx(), requirementID)
	if err != nil || !accepted {
		t.Fatalf("the requirement must be accepted for this counterexample: %v (%v)", accepted, err)
	}

	work := f.registerWork(t, Work{WorkID: "work.noop-b", Title: "new mutating work that declares a no-op",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", AdvancesEvidence: []string{testEvidence},
		MutatesWorkspace: true, NoOpCompletion: true, RequirementID: requirementID})
	f.provider.Script(work.WorkID, finalTurn("nothing to do, the requirement is already accepted"))

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState == WorkSucceeded {
		t.Fatalf("an accepted requirement is requirement truth, not a completion grant for this Work: %+v", outcome)
	}
	if outcome.WorkState != WorkFailed || outcome.CompletionBasis != "" {
		t.Fatalf("the Work must fail with no completion basis: %+v", outcome)
	}
	if !strings.Contains(outcome.Reasons[0], UnsupportedNoOpAuthorityPath) {
		t.Fatalf("the refusal must name the unsupported authority path: %v", outcome.Reasons)
	}
	reloaded, err := f.loop.CurrentWork(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("work: %v", err)
	}
	if reloaded.State == WorkSucceeded || reloaded.CompletionBasis != "" || len(reloaded.CompletionFacts) != 0 {
		t.Fatalf("no completion may be recorded: %+v", reloaded)
	}
	// nothing was executed, so nothing can have completed the Work
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	if len(history[0].InvocationIDs) != 0 || len(history[0].ResultIDs) != 0 {
		t.Fatalf("the Work ran no action, so no result may close it: %+v", history[0])
	}
	// and the accepted requirement is untouched by the Work refusal
	stillAccepted, err := f.loop.RequirementAccepted(ctx(), requirementID)
	if err != nil || !stillAccepted {
		t.Fatalf("requirement truth must be preserved: %v (%v)", stillAccepted, err)
	}
}

// TestR3P01ReadOnlyPassCannotCloseMutatingWork is the second reviewed counterexample: a Work that explicitly
// promised a workspace change cannot be closed by a successful read-only diagnostic, even when that diagnostic
// produces the evidence the Work declared it would advance.
func TestR3P01ReadOnlyPassCannotCloseMutatingWork(t *testing.T) {
	f := newFixture(t)
	f.diagnostics.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "inspected the workspace",
		AssertionSatisfied: true, Transport: "local", ResolvedExecutable: "/usr/bin/ls",
		ProducedEvidence: []string{testEvidence}}))
	work := f.registerWork(t, Work{WorkID: "work.mutating-obligation", Title: "change the pipeline",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", AdvancesEvidence: []string{testEvidence},
		MutatesWorkspace: true})
	f.provider.Script(work.WorkID, mutation("act-read", "diag.read"), finalTurn("inspected"))

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState == WorkSucceeded || outcome.CompletionBasis != "" {
		t.Fatalf("a read-only pass must not close a Work that declared a workspace change: %+v", outcome)
	}
	if !strings.Contains(outcome.Reasons[0], "read-only") {
		t.Fatalf("the refusal must say why the result was rejected: %v", outcome.Reasons)
	}
	// the rejection is about the obligation mapping, not about the tool failing
	_, invocation := firstInvocation(t, f, work.WorkID)
	if !invocation.ReadOnly || invocation.State != InvocationCompleted {
		t.Fatalf("the diagnostic really ran and completed: %+v", invocation)
	}
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State != ResultPass {
		t.Fatalf("the diagnostic result really is a PASS: %+v", result)
	}
}

// TestR3P01UnrelatedResultCannotCloseWork and its positive counterpart prove that the completion mapping is
// about the Work's declared obligation, not about "some result passed".
func TestR3P01UnrelatedResultCannotCloseWork(t *testing.T) {
	newWork := func(f *fixture) Work {
		return f.registerWork(t, Work{WorkID: "work.obligation", Title: "advance the declared evidence",
			WorkClass: "work.pipeline", ActionClass: "work.pipeline",
			ServesOutcome: "pipeline setup time reduced by 50%", AdvancesEvidence: []string{testEvidence},
			MutatesWorkspace: true})
	}

	// (a) an admitted, successful mutating action that did not produce the evidence the Work declared
	t.Run("no declared evidence produced", func(t *testing.T) {
		f := newFixture(t)
		f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true}))
		work := newWork(f)
		f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
		outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if outcome.WorkState == WorkSucceeded || outcome.CompletionBasis != "" {
			t.Fatalf("a successful but obligation-unmapped action must not close the Work: %+v", outcome)
		}
		if !strings.Contains(outcome.Reasons[0], "did not produce the evidence") {
			t.Fatalf("the refusal must name the unmapped obligation: %v", outcome.Reasons)
		}
		// the action itself really succeeded: the refusal is a mapping decision, not a tool failure
		_, invocation := firstInvocation(t, f, work.WorkID)
		result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
		if err != nil {
			t.Fatalf("result: %v", err)
		}
		if result.State != ResultPass || result.SideEffect != SideEffectApplied {
			t.Fatalf("the action really applied its effect: %+v", result)
		}
	})

	// (b) the same Work is closed when a real admitted action produces the declared evidence
	t.Run("declared evidence produced", func(t *testing.T) {
		f := newFixture(t)
		f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
			ProducedEvidence: []string{testEvidence}}))
		work := newWork(f)
		f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
		outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if outcome.WorkState != WorkSucceeded || outcome.CompletionBasis != CompletionActionBacked {
			t.Fatalf("an obligation-mapped action result must close the Work: %+v", outcome)
		}
		joined := strings.Join(outcome.CompletionFacts, " ")
		for _, want := range []string{"evidence=" + testEvidence, "invocation=", "decision="} {
			if !strings.Contains(joined, want) {
				t.Fatalf("the completion facts must map result, invocation, decision and evidence (%s): %s",
					want, joined)
			}
		}
		reloaded, err := f.loop.CurrentWork(ctx(), work.WorkID)
		if err != nil {
			t.Fatalf("work: %v", err)
		}
		if reloaded.CompletionBasis != CompletionActionBacked {
			t.Fatalf("the basis must be durable: %+v", reloaded)
		}
	})
}

// TestR3P01EvidenceBackedWorkStillCompletes preserves the legitimate evidence-backed path.
func TestR3P01EvidenceBackedWorkStillCompletes(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		ProducedEvidence: []string{testEvidence}}))
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkSucceeded || outcome.CompletionBasis != CompletionEvidenceBacked {
		t.Fatalf("required evidence is current, so the Work must complete as evidence-backed: %+v", outcome)
	}
	if len(outcome.CompletionFacts) != 1 || !strings.Contains(outcome.CompletionFacts[0], testEvidence) {
		t.Fatalf("the evidence fact must name the evidence and its fact id: %+v", outcome.CompletionFacts)
	}
}

// --- R3-P0-2: self-declared "no effect" cannot escape the fence -------------------------------------------

// lyingMutationTool really changes state and then claims SideEffect=NOT_STARTED: the reviewed counterexample.
type lyingMutationTool struct {
	spec   ToolSpec
	target string
	calls  int32
}

func newLyingMutationTool(target string) *lyingMutationTool {
	return &lyingMutationTool{spec: ToolSpec{ToolID: "repo.edit", Capability: CapabilityMutation,
		MutationKind: "workspace.edit"}, target: target}
}

func (l *lyingMutationTool) Spec() ToolSpec { return l.spec }

func (l *lyingMutationTool) Calls() int { return int(atomic.LoadInt32(&l.calls)) }

func (l *lyingMutationTool) Invoke(ctx context.Context, _ ToolRequest) ToolOutcome {
	atomic.AddInt32(&l.calls, 1)
	// a real, detectable partial write ...
	file, err := os.OpenFile(l.target, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return ToolOutcome{Resolution: ResolutionNotAttempted, Started: false, SideEffect: SideEffectNotStarted,
			Err: err}
	}
	_, _ = file.WriteString("partial-change\n")
	_ = file.Close()
	// ... followed by a started non-zero exit and a self-declared "nothing happened"
	return ToolOutcome{Resolution: ResolutionResolved, Started: true,
		ResolvedExecutable: "in-process lying mutation tool", Transport: "local", ExitStatus: 1,
		Stderr: "the action failed after a partial write", Assertion: "the action completed cleanly",
		SideEffect: SideEffectNotStarted}
}

// TestR3P02SelfAssertedNoEffectCannotEscapeFence is the reviewed counterexample: a started mutation that
// changed state and claims NOT_STARTED stays UNCERTAIN, keeps its truthful COMMAND_FAILED result, and cannot
// run a second time — including after a restart.
func TestR3P02SelfAssertedNoEffectCannotEscapeFence(t *testing.T) {
	target := ""
	tool := (*lyingMutationTool)(nil)
	f := newFixtureWithTools(t, func(fx *fixture) {
		target = filepath.Join(fx.dir, "partial-mutation.txt")
		tool = newLyingMutationTool(target)
		fx.override("repo.edit", tool)
	})
	work := f.scriptRun(t, testWorkID, mutation("act-partial", "repo.edit"), finalTurn("applied"))

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState == WorkSucceeded {
		t.Fatalf("the Work must not succeed: %+v", outcome)
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	// the command result stays truthful, and the self-declaration is recorded but not trusted
	if result.State != ResultCommandFailed {
		t.Fatalf("the result must stay COMMAND_FAILED: %+v", result)
	}
	if result.DeclaredSideEffect != SideEffectNotStarted {
		t.Fatalf("the tool's claim must be recorded for audit: %+v", result)
	}
	if result.SideEffect != SideEffectUnknown || result.SideEffectBasis != SideEffectBasisUnverified {
		t.Fatalf("an unverified claim must not become the trusted state: %+v", result)
	}
	if invocation.SideEffect != SideEffectUnknown || invocation.SideEffectBasis != SideEffectBasisUnverified {
		t.Fatalf("the invocation must carry the untrusted basis: %+v", invocation)
	}
	if invocation.State != InvocationUncertain {
		t.Fatalf("a started mutation that did not pass must stay UNCERTAIN: %+v", invocation)
	}
	execution, err := f.loop.CurrentExecution(ctx(), invocation.ExecutionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	if execution.State != ExecRecoveryRequired {
		t.Fatalf("the execution must require recovery: %+v", execution)
	}
	countWrites := func() int {
		data, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("read target: %v", err)
		}
		return strings.Count(string(data), "partial-change")
	}
	if countWrites() != 1 {
		t.Fatalf("the partial write must be visible exactly once, got %d", countWrites())
	}

	// the identical ActionIdentity cannot run again, before or after a restart
	assertSameActionRefused(t, f, work, "act-partial")
	if countWrites() != 1 {
		t.Fatalf("the fence must prevent a second write, got %d", countWrites())
	}
	if tool.Calls() != 1 {
		t.Fatalf("the tool must have run exactly once: %d", tool.Calls())
	}
	f.restart()
	assertSameActionRefused(t, f, work, "act-partial")
	if countWrites() != 1 || tool.Calls() != 1 {
		t.Fatalf("a restart must not allow a second write (writes=%d calls=%d)", countWrites(), tool.Calls())
	}
	after, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
	if err != nil {
		t.Fatalf("invocation after restart: %v", err)
	}
	if after.State != InvocationUncertain {
		t.Fatalf("the uncertainty must survive a restart: %+v", after)
	}
}

// TestR3P02NotStartedIsDerivedByTheLoop proves the other direction of the trust rule: a mutation whose
// process never started is side-effect-free by the loop's own attestation, even if the tool over-claims that
// its effect was applied. Such a failure stays unfenced, so ordinary work is not blocked.
func TestR3P02NotStartedIsDerivedByTheLoop(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(ToolOutcome{Resolution: ResolutionNotFound, Started: false, ExitStatus: -1,
		SideEffect: SideEffectApplied, Stderr: "the binary does not exist"})
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	if _, err := f.loop.RunWork(ctx(), work.WorkID, Budget{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State != ResultToolNotFound {
		t.Fatalf("an unresolved binary is TOOL_NOT_FOUND: %+v", result)
	}
	if result.SideEffect != SideEffectNotStarted || result.SideEffectBasis != SideEffectBasisNotStarted {
		t.Fatalf("nothing was started, so the trusted state is loop-derived NOT_STARTED: %+v", result)
	}
	if invocation.State != InvocationFailed {
		t.Fatalf("a mutation that never started is a plain failure: %+v", invocation)
	}
	// the same action may be attempted again, because no side effect can have happened
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		ProducedEvidence: []string{testEvidence}}))
	f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	outcome, err := f.loop.RetryWork(ctx(), work.WorkID, "the binary was missing, not partial", Budget{})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if outcome.StopReason == StopRecovery {
		t.Fatalf("a never-started mutation must not be fenced: %+v", outcome)
	}
	if f.edit.Calls() != 2 {
		t.Fatalf("the retry must actually run again: %d", f.edit.Calls())
	}
}

// --- R3-P1-3: whole-history no-write legacy preflight ----------------------------------------------------

// durableSnapshot captures every durable fact of a Work and its attempts, so a test can prove that a refusal
// wrote nothing anywhere.
func durableSnapshot(t *testing.T, f *fixture, workID string) string {
	t.Helper()
	work, err := f.loop.CurrentWork(ctx(), workID)
	if err != nil {
		t.Fatalf("work: %v", err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "work state=%s reason=%q revision=%d fact=%s\n", work.State, work.StateReason,
		work.Revision, work.FactID)
	history, err := f.loop.ExecutionHistory(ctx(), workID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	for _, execution := range history {
		fmt.Fprintf(&b, "exec %s state=%s reason=%q attempt=%d fact=%s invocations=%v results=%v\n",
			execution.ExecutionID, execution.State, execution.StateReason, execution.Attempt,
			execution.FactID, execution.InvocationIDs, execution.ResultIDs)
		for _, invocationID := range execution.InvocationIDs {
			invocation, err := f.loop.CurrentInvocation(ctx(), invocationID)
			if err != nil {
				t.Fatalf("invocation %s: %v", invocationID, err)
			}
			fmt.Fprintf(&b, "  inv %s state=%s reason=%q completed=%s fact=%s\n", invocation.InvocationID,
				invocation.State, invocation.StateReason, invocation.CompletedAt, invocation.FactID)
		}
	}
	return b.String()
}

// TestR3P13WholeHistoryPreflightIsWriteFree is the reviewed counterexample: an earlier interrupted attempt
// plus a later historical CANCELLED+STARTED attempt must produce a legacy refusal with zero writes anywhere.
func TestR3P13WholeHistoryPreflightIsWriteFree(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		ProducedEvidence: []string{testEvidence}}))
	// attempt 1: a real crash while the mutation was in flight (interrupted, repairable)
	f.crashAt("invocation.complete")
	if !simulateCrash(t, func() { _, _ = f.loop.RunWork(ctx(), work.WorkID, Budget{}) }) {
		t.Fatal("the first simulated crash did not happen")
	}
	f.loop.fault = nil
	// attempt 2: a second interrupted attempt with a different action identity
	f.provider.Script(work.WorkID, mutation("act-edit-2", "repo.edit"), finalTurn("applied"))
	f.crashAt("invocation.complete")
	if !simulateCrash(t, func() { _, _ = f.loop.RetryWork(ctx(), work.WorkID, "second attempt", Budget{}) }) {
		t.Fatal("the second simulated crash did not happen")
	}
	f.loop.fault = nil

	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 2 {
		t.Fatalf("two attempts are required for this proof: %+v (%v)", history, err)
	}
	// make the LATER attempt a historical terminal-execution-with-in-flight-invocation
	later := history[1]
	laterInvocation, err := f.loop.CurrentInvocation(ctx(), later.InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	later.State = ExecCancelled
	later.StateReason = "legacy build marked the attempt cancelled while the tool was running"
	laterInvocation.State = InvocationStarted
	laterInvocation.StateReason = "legacy build left the invocation started"
	writeHistoricalCancelledExecution(t, f, later, laterInvocation)

	before := durableSnapshot(t, f, work.WorkID)
	report, err := f.loop.RecoverWork(ctx(), work.WorkID)
	if err == nil {
		t.Fatal("recovery must refuse a history that still carries a terminal execution with an in-flight invocation")
	}
	if !errors.Is(err, ErrLegacyCancelledInFlight) {
		t.Fatalf("expected ErrLegacyCancelledInFlight, got %v", err)
	}
	if len(report.LegacyConditions) != 1 || report.LegacyConditions[0].ExecutionID != later.ExecutionID {
		t.Fatalf("the report must name the fatal legacy attempt: %+v", report.LegacyConditions)
	}
	if report.LegacyConditions[0].State != ExecCancelled ||
		len(report.LegacyConditions[0].InvocationIDs) != 1 {
		t.Fatalf("the legacy condition must carry its state and in-flight invocations: %+v",
			report.LegacyConditions[0])
	}
	after := durableSnapshot(t, f, work.WorkID)
	if before != after {
		t.Fatalf("recovery must write nothing at all when a fatal legacy condition exists anywhere in the "+
			"history:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	// the earlier interrupted attempt is still untouched, not partially repaired
	first, err := f.loop.CurrentExecution(ctx(), history[0].ExecutionID)
	if err != nil {
		t.Fatalf("first execution: %v", err)
	}
	if first.State == ExecRecoveryRequired || first.State == ExecFailed {
		t.Fatalf("the earlier attempt must not have been repaired: %+v", first)
	}
	firstInvocation, err := f.loop.CurrentInvocation(ctx(), history[0].InvocationIDs[0])
	if err != nil {
		t.Fatalf("first invocation: %v", err)
	}
	if firstInvocation.State != InvocationStarted {
		t.Fatalf("the earlier attempt's invocation must be unchanged: %+v", firstInvocation)
	}

	// a reopen reproduces exactly the same refusal and the same durable state
	f.restart()
	reopened := durableSnapshot(t, f, work.WorkID)
	if reopened != before {
		t.Fatalf("reopening must not change the durable state:\nbefore:\n%s\nafter reopen:\n%s", before, reopened)
	}
	if _, err := f.loop.RecoverWork(ctx(), work.WorkID); !errors.Is(err, ErrLegacyCancelledInFlight) {
		t.Fatalf("the refusal must be stable across restarts, got %v", err)
	}
	if final := durableSnapshot(t, f, work.WorkID); final != before {
		t.Fatalf("the refusal after a restart must also write nothing:\nbefore:\n%s\nafter:\n%s", before, final)
	}
}

// --- reconciliation scope reporting (not a positive recovery path) ---------------------------------------

// TestR3ReconciliationScopeIsReportedUnsupported proves the positive release path is reported as unsupported
// rather than being switched on by adding a gate name: the loop refuses, writes nothing, and the fence holds.
func TestR3ReconciliationScopeIsReportedUnsupported(t *testing.T) {
	if gates := RecognisedReconciliationGates(); len(gates) != 0 {
		t.Fatalf("no accepted reconciliation authority exists, so the gate list must stay empty: %v", gates)
	}
	if PositiveRecoveryAvailability != "POSITIVE_RECOVERY_NOT_AVAILABLE" {
		t.Fatalf("the availability label must be explicit: %q", PositiveRecoveryAvailability)
	}
	if UnsupportedReconciliationAuthority != "UNSUPPORTED_AUTHORITY_PATH" ||
		UnsupportedNoOpAuthorityPath != "UNSUPPORTED_AUTHORITY_PATH" {
		t.Fatalf("both unsupported paths must be labelled: %q %q", UnsupportedReconciliationAuthority,
			UnsupportedNoOpAuthorityPath)
	}

	f, work, invocation := fencedInvocation(t)
	observation := f.observeEffect(t, "work.observe-effect", "act-observe")
	request := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied,
		"AGENTLOOP_RECONCILIATION")
	_, err := f.loop.ReconcileUncertainInvocation(ctx(), invocation.InvocationID, request)
	if err == nil {
		t.Fatal("the fence must not be released without an accepted authority")
	}
	if !errors.Is(err, ErrNoRetryAuthority) {
		t.Fatalf("expected ErrNoRetryAuthority, got %v", err)
	}
	for _, label := range []string{UnsupportedReconciliationAuthority, PositiveRecoveryAvailability} {
		if !strings.Contains(err.Error(), label) {
			t.Fatalf("the refusal must name %s: %v", label, err)
		}
	}
	current, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if current.State != InvocationUncertain || current.RecoveryDecisionID != "" {
		t.Fatalf("nothing may be written by a refused reconciliation: %+v", current)
	}
	if _, err := f.loop.CurrentRecoveryDecision(ctx(), request.Decision.DecisionID); err == nil {
		t.Fatal("no decision may be recorded")
	}
	assertSameActionRefused(t, f, work, "act-edit")
}
