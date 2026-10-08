package agentloop

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/realization"
)

// Owner R2 rework proofs (#88). Each test names the finding it closes and asserts the fail-closed behaviour,
// including that a refusal leaves the world untouched and that a fenced action is never re-executed.

// fencedInvocation drives one work into an UNCERTAIN invocation through a real crash while a mutation was in
// flight, and returns the fixture, the work and the fenced invocation.
func fencedInvocation(t *testing.T) (*fixture, Work, ToolInvocation) {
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

// assertSameActionRefused proves the non-repeat fence is still closed for the same logical action: the retry
// is refused and the tool invocation count does not increase.
func assertSameActionRefused(t *testing.T, f *fixture, work Work, actionID string) {
	t.Helper()
	before := f.edit.Calls()
	f.provider.Script(work.WorkID, mutation(actionID, "repo.edit"), finalTurn("applied"))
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
}

func findInvocation(t *testing.T, f *fixture, workID, state string) ToolInvocation {
	t.Helper()
	history, err := f.loop.ExecutionHistory(ctx(), workID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	for _, execution := range history {
		for _, invocationID := range execution.InvocationIDs {
			invocation, err := f.loop.CurrentInvocation(ctx(), invocationID)
			if err == nil && string(invocation.State) == state {
				return invocation
			}
		}
	}
	t.Fatalf("no invocation in state %s for %s", state, workID)
	return ToolInvocation{}
}

// --- R2-P0-1: authority is not file existence ------------------------------------------------------------

// TestR2P01StrongestReconciliationIsRefused proves that even the best-formed request the loop can be given
// today — a real executed observation, an attributable decision bound to this exact action and a named gate —
// cannot release the fence, because no accepted authority for uncertain-effect reconciliation exists. The
// refusal names the missing authority path, and nothing is written.
func TestR2P01StrongestReconciliationIsRefused(t *testing.T) {
	f, work, invocation := fencedInvocation(t)
	observation := f.observeEffect(t, "work.observe-effect", "act-observe")

	before, err := f.loop.CurrentExecution(ctx(), invocation.ExecutionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	beforeChain := len(before.InvocationIDs)

	for _, gate := range []string{"", "authority.md", "AGENTS.md", "GOAL_GUARD", "REQUIREMENT_REALIZATION",
		"SELF_ASSERTED", "owner-engineering-acceptance"} {
		request := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, gate)
		if _, err := f.loop.ReconcileUncertainInvocation(ctx(), invocation.InvocationID, request); err == nil {
			t.Fatalf("gate %q must not release the fence", gate)
		} else if !errors.Is(err, ErrNoRetryAuthority) {
			t.Fatalf("gate %q: expected ErrNoRetryAuthority, got %v", gate, err)
		} else if !strings.Contains(err.Error(), "not an accepted authority") {
			t.Fatalf("the refusal must name the missing authority path: %v", err)
		}
		if _, err := f.loop.CurrentRecoveryDecision(ctx(), request.Decision.DecisionID); err == nil {
			t.Fatalf("gate %q: a refused reconciliation must not be recorded", gate)
		}
	}
	current, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if current.State != InvocationUncertain || current.RecoveryDecisionID != "" {
		t.Fatalf("the invocation must stay UNCERTAIN with no decision: %+v", current)
	}
	after, err := f.loop.CurrentExecution(ctx(), invocation.ExecutionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	if len(after.InvocationIDs) != beforeChain {
		t.Fatalf("a refusal must not add facts: %d -> %d", beforeChain, len(after.InvocationIDs))
	}
	assertSameActionRefused(t, f, work, "act-edit")
	if gates := RecognisedReconciliationGates(); len(gates) != 0 {
		t.Fatalf("no accepted gate exists in this repository, so the list must stay empty: %v", gates)
	}
}

// TestR2P01CounterexamplesRefused closes the Owner's R2 counterexamples (i)-(iv): a random authority file, an
// outside-workspace path, an unrelated accepted document, a textual claim, a never-executed observer and a
// non-action-scoped decision must all be refused.
func TestR2P01CounterexamplesRefused(t *testing.T) {
	f, work, invocation := fencedInvocation(t)
	observation := f.observeEffect(t, "work.observe-effect", "act-observe")

	// (i) a random local authority.md must not authorise anything; write one and show it changes nothing
	randomPath := filepath.Join(f.dir, "authority.md")
	if err := os.WriteFile(randomPath, []byte("# authority\nallow: retry\nresolved_by: local-executor\n"), 0o644); err != nil {
		t.Fatalf("write random authority: %v", err)
	}

	// (ii) an outside-workspace absolute path (and a traversal attempt) must not authorise anything
	outside := filepath.Join(os.TempDir(), "outside-authority.md")
	if err := os.WriteFile(outside, []byte("allow: retry\n"), 0o644); err != nil {
		t.Fatalf("write outside authority: %v", err)
	}
	defer os.Remove(outside)

	// (iv) a declared-but-never-run observer: a result of a not-started observation cannot be EffectObserved
	neverRun := ToolOutcome{Resolution: ResolutionNotFound, Started: false, ExitStatus: -1,
		Stderr: "observer binary missing"}
	f2 := newFixtureWithTools(t, func(fx *fixture) {
		fx.override("diag.read", &scriptedTool{
			spec: ToolSpec{ToolID: "diag.read", Capability: CapabilityReadOnly}, outcomes: []ToolOutcome{neverRun}})
	})
	observationWork := f2.registerWork(t, Work{WorkID: "work.observe-missing", Title: "observe",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", AdvancesEvidence: []string{testEvidence}})
	f2.provider.Script(observationWork.WorkID, mutation("act-observe", "diag.read"), finalTurn("observed"))
	if _, err := f2.loop.RunWork(ctx(), observationWork.WorkID, Budget{}); err != nil {
		t.Fatalf("run observation: %v", err)
	}
	notStartedInvocation := findInvocation(t, f2, observationWork.WorkID, string(InvocationFailed))
	notStartedResult, err := f2.loop.CurrentResult(ctx(), notStartedInvocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if notStartedResult.ProcessStarted {
		t.Fatalf("this counterexample needs an observation that never ran: %+v", notStartedResult)
	}

	current, err := f.guard.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("current goal: %v", err)
	}
	cases := map[string]ReconciliationRequest{}
	// (i)+(ii)+(iii): a gate that is not an accepted authority, whatever the caller calls it
	for name, gate := range map[string]string{
		"random local authority.md":   randomPath,
		"outside workspace path":      outside,
		"traversal path":              "../../../etc/passwd",
		"AGENTS.md by name":           "AGENTS.md",
		"unrelated accepted document": "docs/product/hyagent-product-requirements-v4.md",
		"textual claim":               "the operator says the effect did not happen",
		"self-authored fixture gate":  "TEST_FIXTURE_GATE",
	} {
		request := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, gate)
		cases[name] = request
	}
	// (iv) an observer that never ran
	neverRunRequest := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "")
	neverRunRequest.Observation = ReconciliationObservation{ObservationID: "observation-missing",
		ResultID: notStartedResult.ResultID, Observed: ReconciliationObservedNotApplied}
	cases["never-executed observer"] = neverRunRequest
	// (iv) a plan that names a result that does not exist
	missingResult := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "")
	missingResult.Observation = ReconciliationObservation{ObservationID: "observation-absent",
		ResultID: "inv:none:result:1", Observed: ReconciliationObservedNotApplied}
	cases["declared but absent observation result"] = missingResult
	// inconclusive observation
	inconclusive := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedInconclusive, "")
	cases["inconclusive observation"] = inconclusive
	// a mutating result is not an independent observation
	_, mutatingInvocation := firstInvocation(t, f, work.WorkID)
	if mutatingInvocation.ResultID != "" {
		notIndependent := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "")
		notIndependent.Observation = ReconciliationObservation{ObservationID: "observation-mutating",
			ResultID: mutatingInvocation.ResultID, Observed: ReconciliationObservedNotApplied}
		cases["mutating invocation as observation"] = notIndependent
	}
	// scoping failures: the decision is about something else
	notScopedInvocation := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "")
	notScopedInvocation.Decision.InvocationID = "inv:somewhere-else"
	cases["decision for another invocation"] = notScopedInvocation
	notScopedAction := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "")
	notScopedAction.Decision.ActionIdentity = "another-action-identity"
	cases["decision for another action identity"] = notScopedAction
	notScopedRevision := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "")
	notScopedRevision.Decision.GoalRevision = current.Revision + 5
	cases["decision for another goal revision"] = notScopedRevision
	unscoped := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "")
	unscoped.Decision.WorkID = ""
	unscoped.Decision.ExecutionID = ""
	cases["decision without action scope"] = unscoped
	// attributable-decider and effect-statement failures
	noDecider := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "")
	noDecider.Decision.DecidedBy = ""
	cases["decision without an attributable decider"] = noDecider
	noReason := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "")
	noReason.Decision.Reason = ""
	cases["decision without a reason"] = noReason
	appliedWithoutEffect := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedApplied, "")
	appliedWithoutEffect.Decision.AppliedEffect = ""
	cases["applied reconciliation without the applied effect"] = appliedWithoutEffect
	mismatch := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedApplied, "")
	mismatch.Observation.Observed = ReconciliationObservedNotApplied
	cases["decision and observation disagree"] = mismatch

	for name, request := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := f.loop.ReconcileUncertainInvocation(ctx(), invocation.InvocationID, request); err == nil {
				t.Fatalf("%s must not release the fence", name)
			}
		})
	}
	stillFenced, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if stillFenced.State != InvocationUncertain || stillFenced.RecoveryDecisionID != "" {
		t.Fatalf("the invocation must stay fenced: %+v", stillFenced)
	}
	assertSameActionRefused(t, f, work, "act-edit")
}

// TestR2P01NoOpRequiresAnAcceptedRequirement proves that a zero-evidence completion needs the accepted
// Requirement Realization decision for the Work's own requirement, not a documentation file.
func TestR2P01NoOpRequiresAnAcceptedRequirement(t *testing.T) {
	cases := map[string]Work{
		"no requirement declared": {WorkID: "work.noop-1", Title: "no-op without a requirement",
			WorkClass: "work.pipeline", ActionClass: "work.pipeline",
			ServesOutcome: "pipeline setup time reduced by 50%", MutatesWorkspace: true, NoOpCompletion: true},
		"requirement not accepted": {WorkID: "work.noop-2", Title: "no-op with a pending requirement",
			WorkClass: "work.pipeline", ActionClass: "work.pipeline",
			ServesOutcome: "pipeline setup time reduced by 50%", MutatesWorkspace: true, NoOpCompletion: true,
			RequirementID: "REQ-pending"},
		"documentation path as authority": {WorkID: "work.noop-3", Title: "no-op with a document as authority",
			WorkClass: "work.pipeline", ActionClass: "work.pipeline",
			ServesOutcome: "pipeline setup time reduced by 50%", MutatesWorkspace: true, NoOpCompletion: true,
			RequirementID: "docs/product/hyagent-product-requirements-v4.md"},
	}
	for name, work := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			if name == "requirement not accepted" {
				// a requirement that exists but has no accepted decision behind it
				if _, err := f.real.ReviseRequirement(ctx(), realization.RequirementRevision{
					RequirementID: "REQ-pending", Title: "pending requirement",
					Statement: "pending statement",
					Source: realization.RequirementSource{
						Document: "docs/product/hyagent-product-requirements-v4.md"}}); err != nil {
					t.Fatalf("revise requirement: %v", err)
				}
			}
			registered := f.registerWork(t, work)
			f.provider.Script(registered.WorkID, finalTurn("nothing to do"))
			outcome, err := f.loop.RunWork(ctx(), registered.WorkID, Budget{})
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			if outcome.WorkState != WorkFailed || outcome.CompletionBasis != "" {
				t.Fatalf("an unauthorized no-op must not complete the work: %+v", outcome)
			}
		})
	}
}

// TestR2P01NoOpWithAcceptedRequirementCompletes proves the one legitimate zero-evidence path: an accepted
// Requirement Realization decision for the Work's requirement, recorded and auditable.
func TestR2P01NoOpWithAcceptedRequirementCompletes(t *testing.T) {
	f := newFixture(t)
	const requirementID = "REQ-pipeline"
	f.acceptRequirement(t, requirementID)
	work := f.registerWork(t, Work{WorkID: "work.noop-accepted", Title: "authorized no-op",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", MutatesWorkspace: true, NoOpCompletion: true,
		RequirementID: requirementID})
	f.provider.Script(work.WorkID, finalTurn("nothing to do"))

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkSucceeded || outcome.CompletionBasis != CompletionAuthorizedNoOp {
		t.Fatalf("an accepted requirement must permit the no-op with its own basis: %+v", outcome)
	}
	reloaded, err := f.loop.CurrentWork(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("work: %v", err)
	}
	if reloaded.CompletionBasis != CompletionAuthorizedNoOp {
		t.Fatalf("the basis must be durable: %+v", reloaded)
	}
	joined := strings.Join(reloaded.CompletionFacts, " ")
	for _, want := range []string{"requirement=" + requirementID, "acceptance=acc." + requirementID,
		"authority_reference=ref." + requirementID} {
		if !strings.Contains(joined, want) {
			t.Fatalf("the completion facts must name %s: %s", want, joined)
		}
	}
	// a completion is still not acceptance of anything new
	accepted, err := f.loop.RequirementAccepted(ctx(), requirementID)
	if err != nil {
		t.Fatalf("requirement accepted: %v", err)
	}
	if !accepted {
		t.Fatal("the requirement was accepted through the real path, so the query must say so")
	}
}

// TestR2P01FenceCannotBeReleasedWithoutAnAcceptedGate proves the state cannot be rewritten by an
// unauthenticated caller, before and after a restart.
func TestR2P01FenceCannotBeReleasedWithoutAnAcceptedGate(t *testing.T) {
	f, work, invocation := fencedInvocation(t)
	observation := f.observeEffect(t, "work.observe-effect", "act-observe")
	request := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "AGENTS.md")
	if _, err := f.loop.ReconcileUncertainInvocation(ctx(), invocation.InvocationID, request); err == nil {
		t.Fatal("the fence must not be released")
	}
	f.restart()
	assertSameActionRefused(t, f, work, "act-edit")
	after, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
	if err != nil {
		t.Fatalf("invocation after restart: %v", err)
	}
	if after.State != InvocationUncertain || after.RecoveryDecisionID != "" {
		t.Fatalf("the fence must survive a restart: %+v", after)
	}
}

// --- R2-P0-2: applied does not mean not executed ---------------------------------------------------------

// writeHistoricalInvocation writes one invocation fact directly, so a test can construct durable state that
// production code can no longer produce (legacy or externally-migrated history). It never bypasses a
// production path in the tests that exercise production behaviour.
func writeHistoricalInvocation(t *testing.T, f *fixture, invocation ToolInvocation) ToolInvocation {
	t.Helper()
	err := f.loop.store.WithTx(ctx(), func(tx *factstore.Tx) error {
		prov, err := provenance(KindToolInvocation, map[string]any{
			"invocation_id": invocation.InvocationID, "state": string(invocation.State), "historical": true})
		if err != nil {
			return err
		}
		invocation.RecordedAt = time.Now().UTC()
		return tx.ResolveCurrentFact(ctx(), KindToolInvocation, invocation.InvocationID, f.loop.scope,
			factstore.Fact{ID: uniqueFactID("agent:invocation:" + invocation.InvocationID + ":historical"),
				Type: KindToolInvocation, Subject: invocation.InvocationID, Scope: f.loop.scope,
				Provenance: prov, Payload: mustJSON(invocation), RecordedAt: time.Now().UTC()}, nil)
	})
	if err != nil {
		t.Fatalf("write historical invocation: %v", err)
	}
	return invocation
}

// TestR2P02ReconciledAppliedIsNeverNotExecuted proves that an already-applied effect keeps a permanent
// non-repeat fence: the same action cannot run again, no matter how the attempt is started, and the durable
// state is never rewritten to NOT_EXECUTED.
func TestR2P02ReconciledAppliedIsNeverNotExecuted(t *testing.T) {
	f, work, invocation := fencedInvocation(t)
	// the effect happened and was reconciled: the durable state records exactly that
	invocation.State = InvocationReconciledApplied
	invocation.StateReason = "APPLIED_RECONCILED by an accepted gate: the effect happened and was reconciled"
	invocation.RecoveryDecisionID = "decision-applied"
	writeHistoricalInvocation(t, f, invocation)

	after, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if after.State != InvocationReconciledApplied {
		t.Fatalf("the applied state must be readable: %+v", after)
	}
	if after.State == InvocationNotRun {
		t.Fatal("an applied effect must never be presented as not executed")
	}

	// reconciliation refuses to reinterpret it, and the fence blocks the same logical action
	observation := f.observeEffect(t, "work.observe-effect", "act-observe")
	request := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "GATE")
	if _, err := f.loop.ReconcileUncertainInvocation(ctx(), invocation.InvocationID, request); err == nil {
		t.Fatal("a reconciled effect must not be re-reconciled into a retryable state")
	} else if !strings.Contains(err.Error(), "must never run again") {
		t.Fatalf("the refusal must say the action may never run again: %v", err)
	}
	assertSameActionRefused(t, f, work, "act-edit")

	// a restart does not change it
	f.restart()
	reloaded, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
	if err != nil {
		t.Fatalf("invocation after restart: %v", err)
	}
	if reloaded.State != InvocationReconciledApplied || reloaded.RecoveryDecisionID != "decision-applied" {
		t.Fatalf("the applied state must survive a restart: %+v", reloaded)
	}
	assertSameActionRefused(t, f, work, "act-edit")
}

// TestR2P02NotAppliedWithoutADecisionIsStillFenced proves the fail-closed reading of a bare NOT_APPLIED:
// without a durable retry-permitting decision the fence stays closed.
func TestR2P02NotAppliedWithoutADecisionIsStillFenced(t *testing.T) {
	f, work, invocation := fencedInvocation(t)
	invocation.State = InvocationNotApplied
	invocation.StateReason = "NOT_APPLIED recorded without a decision"
	invocation.RecoveryDecisionID = ""
	writeHistoricalInvocation(t, f, invocation)

	assertSameActionRefused(t, f, work, "act-edit")
}

// --- R2-P0-3: a non-zero exit does not prove the side effect was rolled back ------------------------------

// partialMutationTool writes a detectable side effect and exits non-zero: the command truthfully fails while
// the external state has already changed.
func partialMutationTool(t *testing.T, dir string) Tool {
	t.Helper()
	target := filepath.Join(dir, "partial-mutation.txt")
	var command string
	var args []string
	if runtime.GOOS == "windows" {
		command = "cmd.exe"
		args = []string{"/c", fmt.Sprintf("echo partial-change>>%s & exit 1", target)}
	} else {
		command = "/bin/sh"
		args = []string{"-c", fmt.Sprintf("echo partial-change >> %s; exit 1", target)}
	}
	return CommandTool{ToolSpec: ToolSpec{ToolID: "repo.edit", Capability: CapabilityMutation,
		MutationKind: "workspace.edit"}, Command: command, Args: args,
		AssertionName: "the action completed cleanly",
		Assert:        func(result ProcessResult) bool { return result.ExitStatus == 0 }}
}

// TestR2P03PartialMutationStaysFenced proves that a started mutation which exits non-zero keeps a truthful
// COMMAND_FAILED result while its side effect stays uncertain, and that a second attempt cannot write again.
func TestR2P03PartialMutationStaysFenced(t *testing.T) {
	f := newFixtureWithTools(t, func(f *fixture) { f.override("repo.edit", partialMutationTool(t, f.dir)) })
	target := filepath.Join(f.dir, "partial-mutation.txt")
	work := f.scriptRun(t, testWorkID, mutation("act-partial", "repo.edit"), finalTurn("applied"))

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState == WorkSucceeded {
		t.Fatalf("a failing command must not be a success: %+v", outcome)
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State != ResultCommandFailed {
		t.Fatalf("the command result must stay truthful: %+v", result)
	}
	if !result.ProcessStarted || result.SideEffect == SideEffectNotStarted {
		t.Fatalf("the started mutation must not be reported as side-effect-free: %+v", result)
	}
	if invocation.State != InvocationUncertain {
		t.Fatalf("a started mutation with a rejected exit status must stay uncertain: %+v", invocation)
	}
	execution, err := f.loop.CurrentExecution(ctx(), invocation.ExecutionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	if execution.State != ExecRecoveryRequired {
		t.Fatalf("the execution must require recovery: %+v", execution)
	}
	// the partial side effect is visible and is NOT rolled back silently
	first, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("the partial side effect must be visible: %v", err)
	}
	if strings.Count(string(first), "partial-change") != 1 {
		t.Fatalf("expected exactly one partial change: %q", first)
	}

	// a second attempt must not blindly write again
	assertSameActionRefused(t, f, work, "act-partial")
	second, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if strings.Count(string(second), "partial-change") != 1 {
		t.Fatalf("the fence must prevent a second write, got %q", second)
	}
	// a restart does not open the fence either
	f.restart()
	assertSameActionRefused(t, f, work, "act-partial")
	third, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if strings.Count(string(third), "partial-change") != 1 {
		t.Fatalf("a restart must not allow a second write, got %q", third)
	}
}

// TestR2P03NotStartedMutationIsNotFenced proves the other half: a mutation that provably never started stays
// a plain failure with no uncertainty, so ordinary work is not blocked by a missing binary.
func TestR2P03NotStartedMutationIsNotFenced(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(ToolOutcome{Resolution: ResolutionNotFound, Started: false, ExitStatus: -1,
		Stderr: "no such binary"})
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	if _, err := f.loop.RunWork(ctx(), work.WorkID, Budget{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	if invocation.State != InvocationFailed {
		t.Fatalf("a mutation that never started is a plain failure: %+v", invocation)
	}
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State != ResultToolNotFound || result.SideEffect != SideEffectNotStarted {
		t.Fatalf("expected TOOL_NOT_FOUND with no side effect: %+v", result)
	}
}

// --- R2-P1-4: legacy CANCELLED with an in-flight mutation ----------------------------------------------

// writeHistoricalCancelledExecution writes the exact durable state a pre-fix build could leave behind: a
// terminal CANCELLED execution carrying a STARTED mutating invocation.
func writeHistoricalCancelledExecution(t *testing.T, f *fixture, execution Execution, invocation ToolInvocation) {
	t.Helper()
	err := f.loop.store.WithTx(ctx(), func(tx *factstore.Tx) error {
		prov, err := provenance(KindExecution, map[string]any{"execution_id": execution.ExecutionID,
			"state": string(execution.State), "historical": true})
		if err != nil {
			return err
		}
		execution.RecordedAt = time.Now().UTC()
		if err := tx.ResolveCurrentFact(ctx(), KindExecution, execution.ExecutionID, f.loop.scope,
			factstore.Fact{ID: uniqueFactID("agent:execution:" + execution.ExecutionID + ":historical"),
				Type: KindExecution, Subject: execution.ExecutionID, Scope: f.loop.scope, Provenance: prov,
				Payload: mustJSON(execution), RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		invocation.RecordedAt = time.Now().UTC()
		invocationProv, err := provenance(KindToolInvocation, map[string]any{
			"invocation_id": invocation.InvocationID, "state": string(invocation.State), "historical": true})
		if err != nil {
			return err
		}
		return tx.ResolveCurrentFact(ctx(), KindToolInvocation, invocation.InvocationID, f.loop.scope,
			factstore.Fact{ID: uniqueFactID("agent:invocation:" + invocation.InvocationID + ":historical"),
				Type: KindToolInvocation, Subject: invocation.InvocationID, Scope: f.loop.scope,
				Provenance: invocationProv, Payload: mustJSON(invocation), RecordedAt: time.Now().UTC()}, nil)
	})
	if err != nil {
		t.Fatalf("write historical cancelled state: %v", err)
	}
}

// TestR2P14LegacyCancelledInFlightIsRejected proves recovery refuses the historical corruption before any
// write: no partial fact changes and no forbidden terminal transition.
func TestR2P14LegacyCancelledInFlightIsRejected(t *testing.T) {
	f := newFixture(t)
	// one real attempt so the work has a legitimately-shaped execution and invocation to rewrite
	work := f.scriptRun(t, testWorkID, mutation("act-legacy", "repo.edit"), finalTurn("applied"))
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		ProducedEvidence: []string{testEvidence}}))
	f.crashAt("invocation.complete")
	if !simulateCrash(t, func() { _, _ = f.loop.RunWork(ctx(), work.WorkID, Budget{}) }) {
		t.Fatal("the simulated crash did not happen")
	}
	f.loop.fault = nil
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 || len(history[0].InvocationIDs) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	execution := history[0]
	invocation, err := f.loop.CurrentInvocation(ctx(), execution.InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	// the legacy shape: terminal CANCELLED + STARTED mutation
	execution.State = ExecCancelled
	execution.StateReason = "legacy build marked the execution cancelled while the tool was running"
	execution.InvocationIDs = []string{invocation.InvocationID}
	invocation.State = InvocationStarted
	invocation.StateReason = "legacy build left the invocation started"
	writeHistoricalCancelledExecution(t, f, execution, invocation)

	beforeExecution, err := f.loop.CurrentExecution(ctx(), execution.ExecutionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	beforeInvocation, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}

	report, err := f.loop.RecoverWork(ctx(), work.WorkID)
	if err == nil {
		t.Fatal("recovery must refuse a legacy cancelled execution that still carries an in-flight mutation")
	}
	if !errors.Is(err, ErrLegacyCancelledInFlight) {
		t.Fatalf("expected ErrLegacyCancelledInFlight, got %v", err)
	}
	if len(report.LegacyConditions) != 1 || report.LegacyConditions[0] != execution.ExecutionID {
		t.Fatalf("the report must name the legacy condition: %+v", report)
	}
	// nothing was written: no forbidden terminal transition, no partial fact change
	afterExecution, err := f.loop.CurrentExecution(ctx(), execution.ExecutionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	if afterExecution.State != ExecCancelled || afterExecution.StateReason != beforeExecution.StateReason {
		t.Fatalf("the terminal state must not be rewritten: %+v", afterExecution)
	}
	afterInvocation, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if afterInvocation.State != InvocationStarted || afterInvocation.StateReason != beforeInvocation.StateReason {
		t.Fatalf("the in-flight invocation must not be rewritten: %+v", afterInvocation)
	}
	// the non-repeat fence is still closed, because a STARTED mutation blocks the same logical action
	assertSameActionRefused(t, f, work, "act-legacy")
	// and a restart reproduces the same refusal rather than a partial repair
	f.restart()
	if _, err := f.loop.RecoverWork(ctx(), work.WorkID); !errors.Is(err, ErrLegacyCancelledInFlight) {
		t.Fatalf("the refusal must be stable across restarts, got %v", err)
	}
}
