package agentloop

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/realization"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// Packet §29 negative proofs. Every refusal must be durable and must leave the workspace untouched.

// 1. A model proposal can never execute without admission: the only execution path is behind handleProposal,
// so a tool that is not declared cannot even be reached.
func TestNegative01_ProposalCannotExecuteWithoutAdmission(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID,
		ProviderResponse{Proposals: []ToolProposal{{ActionID: "act-unknown", ToolID: "undeclared.tool"}}},
		finalTurn("done"))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkFailed || f.edit.Calls() != 0 {
		t.Fatalf("an undeclared proposal must fail closed: %+v", outcome)
	}
	if !strings.Contains(outcome.Reasons[0], "not declared") {
		t.Fatalf("the reason must name the undeclared tool: %v", outcome.Reasons)
	}
	// there is no exported entry point that executes a proposal from a name and arguments alone
	typ := reflect.TypeOf(f.loop)
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		for _, forbidden := range []string{"Execute", "Invoke", "RunTool", "CallTool"} {
			if strings.Contains(name, forbidden) {
				t.Fatalf("the loop must not expose a direct execution entry point: %s", name)
			}
		}
	}
}

// 2. Authority taken at an older Goal revision is stale: the loop re-admits against current facts, so an
// execution can never run under a revision that has already been superseded.
func TestNegative02_StaleGoalRevisionAuthority(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("done"))

	// a decision made at revision 1
	stale, err := f.guard.Admit(ctx(), goalguard.AdmissionRequest{
		ActionID: "act-stale", GoalID: testGoalID, ExpectedRevision: 1,
		ServesOutcome: "pipeline setup time reduced by 50%", ActionClass: "work.pipeline",
		AdvancesEvidence: []string{testEvidence}, MutatesWorkspace: true})
	if err != nil {
		t.Fatalf("admit at r1: %v", err)
	}
	if stale.Revision != 1 || !stale.Allowed {
		t.Fatalf("expected an r1 decision: %+v", stale)
	}
	// the goal advances to revision 2
	revise := f.mutationGrant(t, "act-revise", goalguard.MutationGoalRevision)
	next := testContract()
	next.Why = next.Why + " (revision 2)"
	if _, err := f.guard.ReviseGoal(ctx(), revise, next); err != nil {
		t.Fatalf("revise goal: %v", err)
	}
	// a request still claiming revision 1 is refused instead of being executed
	staleRequest, err := f.guard.Admit(ctx(), goalguard.AdmissionRequest{
		ActionID: "act-stale-2", GoalID: testGoalID, ExpectedRevision: 1,
		ServesOutcome: "pipeline setup time reduced by 50%", ActionClass: "work.pipeline",
		AdvancesEvidence: []string{testEvidence}, MutatesWorkspace: true})
	if err != nil {
		t.Fatalf("admit stale: %v", err)
	}
	if staleRequest.Allowed || staleRequest.Outcome != goalguard.RequireFactRefresh {
		t.Fatalf("a stale revision must be refused: %+v", staleRequest)
	}
	// and the loop's own execution is admitted against current facts only
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkSucceeded {
		t.Fatalf("a fresh admission must be able to proceed: %+v", outcome)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	if history[0].GoalRevision != 2 {
		t.Fatalf("the execution must be bound to the current revision: %+v", history[0])
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	if invocation.GoalRevision != 2 {
		t.Fatalf("the invocation must be authorized at the current revision: %+v", invocation)
	}
	if invocation.AdmissionFactID == stale.FactID {
		t.Fatal("the loop must not reuse a decision taken at an older revision")
	}
}

// 3. A retry never reuses a previous grant: a new attempt is a new execution with a new admission, and a
// decision recorded for another execution cannot authorize this one.
func TestNegative03_RetryDoesNotReuseAuthority(t *testing.T) {
	f := newFixture(t)
	// the first attempt fails *without touching state* (the tool refused before its side effect), so the
	// failure is a plain failure and a retry is legitimate. A started mutation whose side effect is unknown
	// would be fenced instead (#88 R2-P0-3).
	f.edit.Push(ToolOutcome{Resolution: ResolutionResolved, Started: false, SideEffect: SideEffectNotStarted,
		ExitStatus: 1, Stderr: "the tool refused before touching state", Transport: "local",
		ResolvedExecutable: "/usr/bin/make", Assertion: "the action completed"})
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	if _, err := f.loop.RunWork(ctx(), work.WorkID, Budget{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	first := history[0]
	if first.State == ExecSucceeded {
		t.Fatalf("the first attempt was expected to fail: %+v", first)
	}
	_, firstInvocation := firstInvocation(t, f, work.WorkID)

	f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	outcome, err := f.loop.RetryWork(ctx(), work.WorkID, "second attempt", Budget{})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if outcome.Attempt != 2 || outcome.ExecutionID == first.ExecutionID {
		t.Fatalf("a retry is a new execution identity: %+v", outcome)
	}
	second, err := f.loop.CurrentExecution(ctx(), outcome.ExecutionID)
	if err != nil {
		t.Fatalf("second execution: %v", err)
	}
	secondInvocation, err := f.loop.CurrentInvocation(ctx(), second.InvocationIDs[0])
	if err != nil {
		t.Fatalf("second invocation: %v", err)
	}
	if secondInvocation.AdmissionFactID == firstInvocation.AdmissionFactID {
		t.Fatal("the retry reused the previous admission decision")
	}
	if secondInvocation.GoalRevision == 0 {
		t.Fatal("the retry must be authorized against current goal facts")
	}
}

// 4/5/6. BLOCK, REQUIRE_REPLAN and HUMAN_AUTHORITY_REQUIRED never invoke the tool.
func TestNegative04To06_NonAllowOutcomesNeverInvokeTheTool(t *testing.T) {
	t.Run("BLOCK", func(t *testing.T) {
		f := newFixture(t)
		f.setBlocker(t, goalguard.BlockingBoundary{
			BlockerID: "blk-1", BlockerType: "missing-evidence",
			BlockedOutcome: "pipeline setup time reduced by 50%", AffectedWork: []string{"work.pipeline"},
			StillAllowedWork: []string{"work.diagnostics"}, ForbiddenExpansion: []string{"unrelated.refactor"},
			SafetyAuthorityConsequence: "evidence unavailable", Freshness: "current",
			RecoveryCondition: "evidence available",
			Recovery:          &goalguard.RecoveryCondition{Kind: goalguard.RecoveryRequiredEvidence}})
		work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("done"))
		outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if f.edit.Calls() != 0 || outcome.StopReason != StopBlocked {
			t.Fatalf("BLOCK must never invoke the tool: %+v", outcome)
		}
	})
	t.Run("REQUIRE_REPLAN", func(t *testing.T) {
		f := newFixture(t)
		drifting := f.registerWork(t, Work{WorkID: "work.undeclared", Title: "unrequested",
			WorkClass: "unrelated.refactor", ActionClass: "unrelated.refactor", MutatesWorkspace: true})
		f.provider.Script(drifting.WorkID, mutation("act-drift", "shell.run"), finalTurn("done"))
		outcome, err := f.loop.RunWork(ctx(), drifting.WorkID, Budget{})
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if f.shell.Calls() != 0 || outcome.StopReason != StopFrozen {
			t.Fatalf("REQUIRE_REPLAN must never invoke the tool: %+v", outcome)
		}
	})
	t.Run("HUMAN_AUTHORITY_REQUIRED", func(t *testing.T) {
		f := newFixture(t)
		// a Work that declares it changes the acceptance boundary: the accepted guard answers with Human
		// authority, and the loop must not execute anything
		declaredScopeWork := f.registerWork(t, Work{WorkID: "work.scope-change-2",
			Title: "change the goal scope (declared)", WorkClass: "work.pipeline", ActionClass: "work.pipeline",
			ServesOutcome: "pipeline setup time reduced by 50%", MutatesWorkspace: true,
			ChangesScope: true})
		f.provider.Script(declaredScopeWork.WorkID, mutation("act-scope-2", "repo.edit"), finalTurn("done"))
		outcome, err := f.loop.RunWork(ctx(), declaredScopeWork.WorkID, Budget{})
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if f.edit.Calls() != 0 {
			t.Fatal("a scope-changing action must never execute")
		}
		if outcome.StopReason != StopHumanAuthority {
			t.Fatalf("expected HUMAN_AUTHORITY_REQUIRED: %+v", outcome)
		}
	})
}

// 7. Drift never executes the tool and freezes the guard.
func TestNegative07_DriftNeverExecutes(t *testing.T) {
	f := newFixture(t)
	drifting := f.registerWork(t, Work{WorkID: "work.outcome-drift", Title: "in-scope but unexplained",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline", MutatesWorkspace: true})
	f.provider.Script(drifting.WorkID, mutation("act-outcome", "shell.run"), finalTurn("done"))
	outcome, err := f.loop.RunWork(ctx(), drifting.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if f.shell.Calls() != 0 {
		t.Fatal("outcome drift must never execute")
	}
	if outcome.StopReason != StopFrozen || outcome.RetryClass == Retryable {
		t.Fatalf("drift is a freeze, not a retry: %+v", outcome)
	}
	state, err := f.guard.GuardState(ctx())
	if err != nil || state != goalguard.GuardFrozenReplanRequired {
		t.Fatalf("the guard must be frozen: %s (%v)", state, err)
	}
}

// 8. After a cancel request no new mutating tool starts, and history is not erased.
func TestNegative08_CancelStopsNewMutations(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("done"))
	var executionID string
	f.provider.OnTurn = func(_ context.Context, req ProviderRequest) error {
		executionID = req.ExecutionID
		_, err := f.loop.RequestCancel(ctx(), req.ExecutionID, "user cancelled")
		return err
	}
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	f.provider.OnTurn = nil
	if f.edit.Calls() != 0 {
		t.Fatal("no mutating tool may start after a cancel request")
	}
	if outcome.StopReason != StopCancelled || outcome.WorkState != WorkCancelled {
		t.Fatalf("expected a cancelled run: %+v", outcome)
	}
	execution, err := f.loop.CurrentExecution(ctx(), executionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	if execution.State != ExecCancelled || !execution.CancelRequested {
		t.Fatalf("cancel must be durable execution state: %+v", execution)
	}
	// history is preserved: the cancelled attempt is still listed
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 || history[0].ExecutionID != executionID {
		t.Fatalf("cancel must not erase history: %+v (%v)", history, err)
	}
}

// 9/10/24. Tool success and test PASS never create acceptance, and no Result can self-upgrade.
func TestNegative09To10And24_SuccessIsNotAcceptance(t *testing.T) {
	f := newFixture(t)
	if _, err := f.real.ReviseRequirement(ctx(), realization.RequirementRevision{
		RequirementID: "REQ-1", Title: "pipeline automation",
		Statement: "pipeline setup is automated",
		Source: realization.RequirementSource{Document: "docs/product/hyagent-product-requirements-v4.md",
			Section: "TPR-GOAL-006"}}); err != nil {
		t.Fatalf("register requirement: %v", err)
	}
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "pipeline automation applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkSucceeded {
		t.Fatalf("expected the work to succeed: %+v", outcome)
	}
	// the requirement is not accepted just because a tool (or a test) passed
	accepted, err := f.loop.RequirementAccepted(ctx(), "REQ-1")
	if err != nil {
		t.Fatalf("requirement accepted: %v", err)
	}
	if accepted {
		t.Fatal("a tool result must not create acceptance")
	}
	status, err := f.real.Status(ctx(), "REQ-1", 0)
	if err != nil {
		t.Fatalf("requirement status: %v", err)
	}
	if status.Acceptance == realization.AcceptedYes {
		t.Fatalf("no acceptance may exist: %+v", status)
	}
	// and the loop exposes no acceptance-writing capability at all
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	explanation, err := f.loop.ExplainExecution(ctx(), history[0].ExecutionID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.AcceptanceClaimed {
		t.Fatal("the loop may not claim acceptance")
	}
}

// 11. A provider that claims success without a Result cannot produce a success projection.
func TestNegative11_ProviderClaimWithoutResultIsNotSuccess(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, ProviderResponse{Final: true, Summary: "I already did it"})
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState == WorkSucceeded {
		t.Fatalf("a summary without a result must not succeed: %+v", outcome)
	}
	if outcome.StopReason != StopFailed || !strings.Contains(outcome.Reasons[0], "required evidence") {
		t.Fatalf("the missing evidence must be named: %+v", outcome)
	}
}

// 12. Missing required evidence never yields a false success.
func TestNegative12_MissingEvidenceIsNotSuccess(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	// the tool succeeds but produces no evidence at all
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true, Transport: "local"}))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkFailed {
		t.Fatalf("a work without its required evidence must fail: %+v", outcome)
	}
	if !strings.Contains(outcome.Reasons[0], testEvidence) {
		t.Fatalf("the reason must name the missing evidence: %v", outcome.Reasons)
	}
}

// 13/14/15. External localhost, UNKNOWN and CONFLICT responsibility all refuse a resource mutation.
func TestNegative13To15_ResponsibilityRefusals(t *testing.T) {
	f := newFixture(t)
	resource := responsibility.Resource{ResourceID: "local-model-runtime", Kind: "model_runtime",
		Locator: "http://127.0.0.1:11434", External: true}
	if _, err := f.resp.RegisterResource(ctx(), resource); err != nil {
		t.Fatalf("resource: %v", err)
	}
	if _, err := f.resp.RecordRelation(ctx(), responsibility.Relation{RelationID: "rel.local",
		Kind: responsibility.RelationConnectsTo, From: "hyagent-runtime",
		ResourceID: resource.ResourceID}); err != nil {
		t.Fatalf("relation: %v", err)
	}

	// 14: UNKNOWN
	unknownWork := f.registerWork(t, Work{WorkID: "work.unknown-resource", Title: "restart it",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", AdvancesEvidence: []string{testEvidence},
		MutatesWorkspace: true})
	f.provider.Script(unknownWork.WorkID, ProviderResponse{Proposals: []ToolProposal{{
		ActionID: "act-restart", ToolID: "runtime.lifecycle", TargetResourceID: resource.ResourceID}}},
		finalTurn("done"))
	outcome, err := f.loop.RunWork(ctx(), unknownWork.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if f.lifecycleTool.Calls() != 0 || outcome.WorkState != WorkFailed {
		t.Fatalf("UNKNOWN responsibility must refuse: %+v", outcome)
	}

	// 15: CONFLICT
	evidenceA, err := f.resp.RegisterResponsibilityEvidence(ctx(), responsibility.ResponsibilityEvidence{
		EvidenceID: "ev.a", Kind: responsibility.EvidenceProductAuthority, Locator: "doc#a",
		Basis: "authority says HyAgent"})
	if err != nil {
		t.Fatalf("evidence: %v", err)
	}
	evidenceB, err := f.resp.RegisterResponsibilityEvidence(ctx(), responsibility.ResponsibilityEvidence{
		EvidenceID: "ev.b", Kind: responsibility.EvidenceProductAuthority, Locator: "doc#b",
		Basis: "authority says the provider"})
	if err != nil {
		t.Fatalf("evidence: %v", err)
	}
	if _, err := f.resp.WriteResponsibilityClaim(ctx(), responsibility.WriteClaimInput{
		ClaimID: "claim.LIFECYCLE.a", ResourceID: resource.ResourceID,
		Dimension: responsibility.DimensionLifecycle, Party: responsibility.PartyHyAgent,
		EvidenceID: evidenceA.EvidenceID, Basis: evidenceA.Basis}); err != nil {
		t.Fatalf("claim: %v", err)
	}
	contested, err := f.resp.WriteResponsibilityClaim(ctx(), responsibility.WriteClaimInput{
		ClaimID: "claim.LIFECYCLE.b", ResourceID: resource.ResourceID,
		Dimension: responsibility.DimensionLifecycle, Party: responsibility.PartyProvider,
		EvidenceID: evidenceB.EvidenceID, Basis: evidenceB.Basis})
	if err != nil || !contested.Conflicting {
		t.Fatalf("expected a contested claim: %+v (%v)", contested, err)
	}
	conflictWork := f.registerWork(t, Work{WorkID: "work.conflicted-resource", Title: "restart it anyway",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", AdvancesEvidence: []string{testEvidence},
		MutatesWorkspace: true})
	f.provider.Script(conflictWork.WorkID, ProviderResponse{Proposals: []ToolProposal{{
		ActionID: "act-restart-2", ToolID: "runtime.lifecycle", TargetResourceID: resource.ResourceID}}},
		finalTurn("done"))
	outcome, err = f.loop.RunWork(ctx(), conflictWork.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if f.lifecycleTool.Calls() != 0 || outcome.WorkState != WorkFailed {
		t.Fatalf("CONFLICT responsibility must refuse: %+v", outcome)
	}
	_, invocation := firstInvocation(t, f, conflictWork.WorkID)
	if !strings.Contains(invocation.StateReason, "CONFLICT") {
		t.Fatalf("the refusal must name the conflict: %+v", invocation)
	}
	// 13: no ownership was inferred from the localhost relation
	entry, err := f.resp.WhoIsResponsible(ctx(), resource.ResourceID, responsibility.DimensionPackaging)
	if err != nil {
		t.Fatalf("who: %v", err)
	}
	if entry.State == responsibility.StateKnown {
		t.Fatalf("localhost must not produce packaging ownership: %+v", entry)
	}
}

// 16. A KNOWN lifecycle never implies DATA / AUTHORITY / PACKAGING.
func TestNegative16_KnownLifecycleDoesNotSpread(t *testing.T) {
	f := newFixture(t)
	child := responsibility.Resource{ResourceID: "hyagent-helper", Kind: "helper_process"}
	if _, err := f.resp.RegisterResource(ctx(), child); err != nil {
		t.Fatalf("resource: %v", err)
	}
	contract, err := f.resp.RegisterResponsibilityEvidence(ctx(), responsibility.ResponsibilityEvidence{
		EvidenceID: "contract.child", Kind: responsibility.EvidenceManagedResourceContract,
		Locator: "runtime/managed/child-contract", Basis: "HyAgent launches and supervises this helper",
		ManagedResourceID: child.ResourceID,
		CoveredDimensions: []responsibility.Dimension{responsibility.DimensionLifecycle}})
	if err != nil {
		t.Fatalf("contract: %v", err)
	}
	if _, err := f.resp.WriteResponsibilityClaim(ctx(), responsibility.WriteClaimInput{
		ClaimID: "claim.LIFECYCLE", ResourceID: child.ResourceID,
		Dimension: responsibility.DimensionLifecycle, Party: responsibility.PartyHyAgent,
		EvidenceID: contract.EvidenceID, Basis: contract.Basis}); err != nil {
		t.Fatalf("claim: %v", err)
	}
	work := f.registerWork(t, Work{WorkID: "work.data-mutation", Title: "delete helper data",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", AdvancesEvidence: []string{testEvidence},
		MutatesWorkspace: true})
	f.provider.Script(work.WorkID, ProviderResponse{Proposals: []ToolProposal{{
		ActionID: "act-data", ToolID: "resource.data.mutate", TargetResourceID: child.ResourceID}}},
		finalTurn("done"))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if f.dataTool.Calls() != 0 || outcome.WorkState != WorkFailed {
		t.Fatalf("DATA must stay closed: %+v", outcome)
	}
	for _, dimension := range []responsibility.Dimension{responsibility.DimensionData,
		responsibility.DimensionAuthority, responsibility.DimensionPackaging} {
		entry, err := f.resp.WhoIsResponsible(ctx(), child.ResourceID, dimension)
		if err != nil || entry.State != responsibility.StateUnknown {
			t.Fatalf("%s must stay UNKNOWN: %+v (%v)", dimension, entry, err)
		}
	}
}

// 17/18. A restart never marks an unexecuted or uncertain action as done, and never blind-retries it.
// (Covered structurally in TP-12 B/C2; this asserts the loop-side invariants again through the query API.)
func TestNegative17To18_RestartNeverFakesExecution(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("done"))
	f.crashAt("invocation.start")
	if !simulateCrash(t, func() { _, _ = f.loop.RunWork(ctx(), work.WorkID, Budget{}) }) {
		t.Fatal("crash not simulated")
	}
	f.loop.fault = nil
	f.restart()
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	explanation, err := f.loop.ExplainExecution(ctx(), history[0].ExecutionID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if len(explanation.Invocations) != 0 {
		t.Fatalf("no invocation may be reported: %+v", explanation.Invocations)
	}
	if explanation.Execution.StopReason == StopCompleted {
		t.Fatalf("the interrupted run must not look completed: %+v", explanation.Execution)
	}
}

// 19. A duplicate proposal inside one execution uses the invocation identity and is not executed twice.
func TestNegative19_DuplicateProposalIsDeduped(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(
		attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true, Transport: "local",
			ProducedEvidence: []string{testEvidence}}),
		attested(ToolOutcome{ExitStatus: 0, Assertion: "applied again", AssertionSatisfied: true, Transport: "local",
			ProducedEvidence: []string{testEvidence}}))
	work := f.scriptRun(t, testWorkID,
		mutation("act-edit", "repo.edit"),
		mutation("act-edit", "repo.edit"),
		finalTurn("applied"))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if f.edit.Calls() != 1 {
		t.Fatalf("an identical repeated proposal must not execute twice: %d", f.edit.Calls())
	}
	if outcome.WorkState != WorkSucceeded {
		t.Fatalf("the run must still complete: %+v", outcome)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history[0].InvocationIDs) != 1 || history[0].InvocationCount != 1 {
		t.Fatalf("the duplicate must not create a second invocation: %+v", history[0])
	}
}

// 20. An illegal execution state transition fails closed.
func TestNegative20_IllegalTransitionFailsClosed(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	if _, err := f.loop.RunWork(ctx(), work.WorkID, Budget{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	execution := history[0]
	if execution.State != ExecSucceeded {
		t.Fatalf("expected a terminal execution: %+v", execution)
	}
	err = f.loop.store.WithTx(ctx(), func(tx *factstore.Tx) error {
		current, err := f.loop.currentExecution(ctx(), tx, execution.ExecutionID)
		if err != nil {
			return err
		}
		_, err = f.loop.updateExecution(ctx(), tx, current, ExecRunning, "rewind an attempt", "illegal")
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "illegal execution state transition") {
		t.Fatalf("an illegal transition must fail closed, got %v", err)
	}
	after, err := f.loop.CurrentExecution(ctx(), execution.ExecutionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	if after.State != ExecSucceeded {
		t.Fatalf("the failed transition must not change state: %+v", after)
	}
}

// 21. Bounded turn and invocation budgets prevent an infinite loop.
func TestNegative21_BudgetStopsInfiniteLoops(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true, Transport: "local"}))
	// an endless plan: every turn proposes another action
	responses := make([]ProviderResponse, 0, 12)
	for i := 0; i < 12; i++ {
		responses = append(responses, mutation("act-"+string(rune('a'+i)), "repo.edit"))
	}
	work := f.registerWork(t, f.standardWork(testWorkID))
	f.provider.Script(work.WorkID, responses...)

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{MaxTurns: 3, MaxToolInvocations: 2})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.StopReason != StopBudget || outcome.RetryClass != Retryable {
		t.Fatalf("a bounded run must stop on its budget: %+v", outcome)
	}
	if f.edit.Calls() > 2 {
		t.Fatalf("the invocation budget must bound real executions: %d", f.edit.Calls())
	}
}

// 22. Session loss never loses Goal/Work/Execution (proved structurally in TP-12 A) — asserted again here
// through the query surface after a restart.
func TestNegative22_SessionLossDoesNotLoseWork(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("done"))
	f.provider.LoseSession()
	if _, err := f.loop.RunWork(ctx(), work.WorkID, Budget{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	f.restart()
	reloaded, err := f.loop.CurrentWork(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("work after restart: %v", err)
	}
	if reloaded.WorkID != work.WorkID || len(reloaded.ExecutionIDs) != 1 {
		t.Fatalf("session loss must not lose work or history: %+v", reloaded)
	}
	if _, err := f.guard.CurrentGoal(ctx()); err != nil {
		t.Fatalf("goal must survive: %v", err)
	}
}

// 23. An execution failure does not automatically fail the Goal.
func TestNegative23_ExecutionFailureDoesNotFailGoal(t *testing.T) {
	f := newFixture(t)
	f.shell.Push(attested(ToolOutcome{ExitStatus: 1, Stderr: "boom", Transport: "local",
		ResolvedExecutable: "/bin/sh"}))
	work := f.scriptRun(t, testWorkID, mutation("act-shell", "shell.run"), finalTurn("done"))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkFailed {
		t.Fatalf("the work must record its failure: %+v", outcome)
	}
	goal, err := f.guard.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("goal: %v", err)
	}
	if goal.Revision != 1 || goal.Contract.ExpectedOutcome == "" {
		t.Fatalf("a failed execution must not change the Goal: %+v", goal)
	}
	state, err := f.guard.GuardState(ctx())
	if err != nil || state != goalguard.GuardActive {
		t.Fatalf("a failed execution must not freeze the guard: %s (%v)", state, err)
	}
}
