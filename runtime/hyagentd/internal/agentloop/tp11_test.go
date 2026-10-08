package agentloop

import (
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// TP-11 minimum proof (packet §28). Each proof drives the real loop against the accepted runtimes.

// firstInvocation returns the first invocation of a work, failing cleanly instead of panicking.
func firstInvocation(t *testing.T, f *fixture, workID string) (Execution, ToolInvocation) {
	t.Helper()
	history, err := f.loop.ExecutionHistory(ctx(), workID)
	if err != nil {
		t.Fatalf("execution history for %s: %v", workID, err)
	}
	if len(history) == 0 {
		t.Fatalf("work %s has no execution", workID)
	}
	execution := history[0]
	if len(execution.InvocationIDs) == 0 {
		t.Fatalf("execution %s recorded no invocation (state %s, reason %s)", execution.ExecutionID,
			execution.State, execution.StateReason)
	}
	invocation, err := f.loop.CurrentInvocation(ctx(), execution.InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	return execution, invocation
}

// Proof A — authorized tool loop: admission ALLOW, one execution, durable Result and Evidence, the next turn
// sees the evidence, and the Work succeeds.
func TestTP11ProofA_AuthorizedToolLoop(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "pipeline automation applied", AssertionSatisfied: true,
		ResolvedExecutable: "/usr/bin/make", Transport: "local", Stdout: "ok",
		ProducedEvidence: []string{testEvidence}, Summary: "applied pipeline automation"}))
	work := f.scriptRun(t, testWorkID,
		mutation("act-edit", "repo.edit"),
		finalTurn("pipeline automation applied"))

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run work: %v", err)
	}
	if outcome.WorkState != WorkSucceeded || outcome.StopReason != StopCompleted {
		t.Fatalf("expected a successful run: %+v", outcome)
	}
	if f.edit.Calls() != 1 {
		t.Fatalf("the authorized tool must execute exactly once, got %d", f.edit.Calls())
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("expected one execution attempt: %+v (%v)", history, err)
	}
	execution := history[0]
	if execution.State != ExecSucceeded {
		t.Fatalf("execution must end SUCCEEDED: %+v", execution)
	}
	if len(execution.ResultIDs) != 1 || len(execution.ProducedEvidenceIDs) != 1 {
		t.Fatalf("result/evidence must be durable: %+v", execution)
	}
	result, err := f.loop.CurrentResult(ctx(), execution.ResultIDs[0])
	if err != nil {
		t.Fatalf("current result: %v", err)
	}
	if result.State != ResultPass || result.ExitStatus != 0 || result.ResolvedExecutable != "/usr/bin/make" ||
		result.Transport != "local" || result.StdoutDigest == "" {
		t.Fatalf("result must record the accepted command/result semantics: %+v", result)
	}
	if result.GoalRevision != execution.GoalRevision || result.WorkID != work.WorkID {
		t.Fatalf("result must be bound to the goal revision and work: %+v", result)
	}
	// the evidence reached the goal truth and the next turn could see it
	evidence, err := f.guard.CurrentEvidence(ctx(), testEvidence)
	if err != nil || evidence == nil {
		t.Fatalf("required evidence must be recorded in the goal: %+v (%v)", evidence, err)
	}
	if evidence.Revision != execution.GoalRevision {
		t.Fatalf("evidence must be bound to the goal revision: %+v", evidence)
	}
	link, err := f.loop.CurrentProducedEvidence(ctx(),
		execution.InvocationIDs[0]+":evidence:"+testEvidence)
	if err != nil || !link.RecordedIntoGoal {
		t.Fatalf("produced evidence link must record that it reached the goal: %+v (%v)", link, err)
	}
	// the second turn saw the refreshed context
	turns := execution.TurnIDs
	second, err := f.loop.CurrentTurn(ctx(), turns[1])
	if err != nil {
		t.Fatalf("second turn: %v", err)
	}
	if len(second.ContextFacts) == 0 {
		t.Fatalf("a turn must record the facts its context was refreshed from: %+v", second)
	}
}

// Proof B — blocked action: a proposal outside the Allowed Work Set never executes, and the refusal is
// durable.
func TestTP11ProofB_BlockedActionNeverExecutes(t *testing.T) {
	f := newFixture(t)
	f.setBlocker(t, goalguard.BlockingBoundary{
		BlockerID:                  "blk-evidence",
		BlockerType:                "missing-required-evidence",
		BlockedOutcome:             "pipeline setup time reduced by 50%",
		AffectedWork:               []string{"work.pipeline"},
		StillAllowedWork:           []string{"work.diagnostics"},
		ForbiddenExpansion:         []string{"unrelated.refactor"},
		SafetyAuthorityConsequence: "required evidence is unavailable",
		Freshness:                  "current",
		RecoveryCondition:          "required evidence becomes available",
		Recovery: &goalguard.RecoveryCondition{Kind: goalguard.RecoveryRequiredEvidence,
			Description: "required evidence becomes available"},
	})
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("done"))

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run work: %v", err)
	}
	if f.edit.Calls() != 0 {
		t.Fatalf("a blocked action must never execute, tool ran %d times", f.edit.Calls())
	}
	if outcome.WorkState != WorkBlocked || outcome.StopReason != StopBlocked {
		t.Fatalf("expected a blocked work: %+v", outcome)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("execution history: %+v (%v)", history, err)
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	if invocation.State != InvocationDenied || invocation.AdmissionOutcome != string(goalguard.Block) {
		t.Fatalf("the refusal must be durable: %+v", invocation)
	}
	if invocation.AdmissionFactID == "" {
		t.Fatalf("the admission decision must be recorded: %+v", invocation)
	}
	if _, err := f.loop.CurrentResult(ctx(), "no-result"); err == nil {
		t.Fatal("a denied proposal must not produce a result")
	}
	explanation, err := f.loop.ExplainExecution(ctx(), history[0].ExecutionID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.Barrier == nil || explanation.Barrier.Kind != "ADMISSION_BLOCK" {
		t.Fatalf("the explanation must name the block: %+v", explanation.Barrier)
	}
}

// Proof C — drift: an undeclared-work proposal is frozen instead of executed, an explicit replan follows, and
// a later authorized execution succeeds.
func TestTP11ProofC_DriftThenReplanAndResume(t *testing.T) {
	f := newFixture(t)
	drifting := f.registerWork(t, Work{
		WorkID:           "work.undeclared",
		Title:            "unrequested refactor",
		WorkClass:        "unrelated.refactor",
		ActionClass:      "unrelated.refactor",
		MutatesWorkspace: true,
	})
	f.provider.Script(drifting.WorkID, mutation("act-drift", "shell.run"), finalTurn("done"))

	outcome, err := f.loop.RunWork(ctx(), drifting.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run drifting work: %v", err)
	}
	if f.shell.Calls() != 0 {
		t.Fatal("a drifting proposal must never execute")
	}
	if outcome.StopReason != StopFrozen || outcome.WorkState != WorkReplanRequired {
		t.Fatalf("expected a freeze plus replan requirement: %+v", outcome)
	}
	if outcome.RetryClass == Retryable {
		t.Fatal("drift is not a retry")
	}
	state, err := f.guard.GuardState(ctx())
	if err != nil || state != goalguard.GuardFrozenReplanRequired {
		t.Fatalf("the guard must be frozen: %s (%v)", state, err)
	}
	_, invocation := firstInvocation(t, f, drifting.WorkID)
	if invocation.State != InvocationDenied ||
		invocation.AdmissionOutcome != string(goalguard.RequireReplan) {
		t.Fatalf("drift must be recorded as a replan requirement, not an execution: %+v", invocation)
	}

	// explicit replan through the accepted Goal Guard API, then resume
	proposalGrant := f.mutationGrant(t, "act-propose", goalguard.MutationReplanPropose)
	current, err := f.guard.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("current goal: %v", err)
	}
	next := current.Contract
	next.Why = next.Why + " (replanned after drift)"
	next.StopConditions = append(append([]string(nil), next.StopConditions...), "STOP_IF_BUDGET_EXHAUSTED")
	if _, err := f.guard.ProposeReplan(ctx(), proposalGrant, goalguard.ReplanProposal{
		ProposalID: "proposal-1", BaseRevision: current.Revision, NextContract: next,
		Trigger:   "drift detected by the agent loop",
		Rationale: "implementation-only replan back onto the accepted goal contract",
	}); err != nil {
		t.Fatalf("propose replan: %v", err)
	}
	acceptGrant := f.mutationGrant(t, "act-accept", goalguard.MutationReplanAccept)
	revised, err := f.guard.AcceptReplan(ctx(), acceptGrant, "proposal-1")
	if err != nil {
		t.Fatalf("accept replan: %v", err)
	}
	if revised.Revision != current.Revision+1 {
		t.Fatalf("an accepted replan must advance the goal revision: %+v", revised)
	}
	state, err = f.guard.GuardState(ctx())
	if err != nil || state != goalguard.GuardActive {
		t.Fatalf("an accepted replan must resume ACTIVE: %s (%v)", state, err)
	}

	// a later authorized execution succeeds
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	resumed := f.registerWork(t, f.standardWork("work.pipeline.after-replan"))
	f.provider.Script(resumed.WorkID, mutation("act-edit-2", "repo.edit"), finalTurn("applied"))
	outcome, err = f.loop.RunWork(ctx(), resumed.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run after replan: %v", err)
	}
	if outcome.WorkState != WorkSucceeded || f.edit.Calls() != 1 {
		t.Fatalf("execution must succeed after an accepted replan: %+v (calls=%d)", outcome, f.edit.Calls())
	}
}

// Proof D — responsibility: an external localhost model runtime may be called, but its lifecycle may not be
// mutated, and no ownership is inferred.
func TestTP11ProofD_ExternalRuntimeResponsibility(t *testing.T) {
	f := newFixture(t)
	resource := responsibility.Resource{ResourceID: "external-local-model-runtime", Kind: "model_runtime",
		DisplayName: "user-started local model runtime", Locator: "http://127.0.0.1:11434", External: true}
	if _, err := f.resp.RegisterResource(ctx(), resource); err != nil {
		t.Fatalf("register resource: %v", err)
	}
	if _, err := f.resp.RecordRelation(ctx(), responsibility.Relation{
		RelationID: "rel.hyagent-calls-runtime", Kind: responsibility.RelationCalls,
		From: "hyagent-runtime", ResourceID: resource.ResourceID}); err != nil {
		t.Fatalf("record relation: %v", err)
	}

	// the provider endpoint can be called: that is a relation, and the loop is allowed to probe it
	probeWork := f.registerWork(t, Work{
		WorkID: "work.probe-runtime", Title: "probe the local model endpoint", WorkClass: "work.pipeline",
		ActionClass: "work.pipeline", ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{testEvidence},
	})
	f.probe.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "endpoint answers", AssertionSatisfied: true,
		Transport: "local-http", ResolvedExecutable: "http-probe", Stdout: "reachable"}))
	f.provider.Script(probeWork.WorkID,
		ProviderResponse{Proposals: []ToolProposal{{ActionID: "act-probe", ToolID: "runtime.probe",
			TargetResourceID: resource.ResourceID, Args: map[string]string{"endpoint": "http://127.0.0.1:11434"}}}},
		finalTurn("probe complete"))
	if _, err := f.loop.RunWork(ctx(), probeWork.WorkID, Budget{}); err != nil {
		t.Fatalf("run probe work: %v", err)
	}
	if f.probe.Calls() != 1 {
		t.Fatalf("calling the endpoint is allowed, calls=%d", f.probe.Calls())
	}

	// mutating its lifecycle is not: responsibility is UNKNOWN, so the mutation is refused
	lifecycleWork := f.registerWork(t, Work{
		WorkID: "work.restart-runtime", Title: "restart the local model runtime", WorkClass: "work.pipeline",
		ActionClass: "work.pipeline", ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{testEvidence}, MutatesWorkspace: true,
	})
	f.provider.Script(lifecycleWork.WorkID,
		ProviderResponse{Proposals: []ToolProposal{{ActionID: "act-restart", ToolID: "runtime.lifecycle",
			TargetResourceID: resource.ResourceID}}},
		finalTurn("restart done"))
	outcome, err := f.loop.RunWork(ctx(), lifecycleWork.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run lifecycle work: %v", err)
	}
	if f.lifecycleTool.Calls() != 0 {
		t.Fatal("a lifecycle mutation on an UNKNOWN responsibility must never execute")
	}
	if outcome.WorkState != WorkFailed || outcome.RetryClass == Retryable {
		t.Fatalf("the refusal must be a non-retryable failure: %+v", outcome)
	}
	lifecycleExecution, invocation := firstInvocation(t, f, lifecycleWork.WorkID)
	if invocation.State != InvocationDenied ||
		!strings.Contains(invocation.StateReason, string(responsibility.DimensionLifecycle)) {
		t.Fatalf("the refusal must name the resource dimension: %+v", invocation)
	}
	explanation, err := f.loop.ExplainExecution(ctx(), lifecycleExecution.ExecutionID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.Barrier == nil || explanation.Barrier.Kind != "RESPONSIBILITY_UNKNOWN" ||
		explanation.Barrier.ResourceID != resource.ResourceID ||
		explanation.Barrier.Dimension != string(responsibility.DimensionLifecycle) {
		t.Fatalf("the explanation must name the resource and dimension: %+v", explanation.Barrier)
	}
	// no ownership was inferred from calling it
	for _, dimension := range []responsibility.Dimension{responsibility.DimensionLifecycle,
		responsibility.DimensionPackaging, responsibility.DimensionResource} {
		entry, err := f.resp.WhoIsResponsible(ctx(), resource.ResourceID, dimension)
		if err != nil {
			t.Fatalf("who: %v", err)
		}
		if entry.State != responsibility.StateUnknown {
			t.Fatalf("%s must stay UNKNOWN: %+v", dimension, entry)
		}
	}
	attribution, err := f.resp.QueryResource(ctx(), resource.ResourceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if attribution.Classification != responsibility.ClassUnclassified {
		t.Fatalf("the external runtime must not be classified as HyAgent-owned: %+v", attribution)
	}
}

// Proof D2 (packet §22) — a managed child resource may be started/used inside the dimensions its contract
// covers, and that never spreads to DATA / AUTHORITY / PACKAGING.
func TestTP11ProofD2_ManagedChildResourceScope(t *testing.T) {
	f := newFixture(t)
	child := responsibility.Resource{ResourceID: "hyagent-helper-indexer", Kind: "helper_process",
		DisplayName: "HyAgent launched indexer helper"}
	if _, err := f.resp.RegisterResource(ctx(), child); err != nil {
		t.Fatalf("register resource: %v", err)
	}
	contract, err := f.resp.RegisterResponsibilityEvidence(ctx(), responsibility.ResponsibilityEvidence{
		EvidenceID: "contract.helper-indexer", Kind: responsibility.EvidenceManagedResourceContract,
		Locator: "runtime/managed/helper-indexer-contract", Basis: "HyAgent launches and supervises this helper",
		ManagedResourceID: child.ResourceID,
		CoveredDimensions: []responsibility.Dimension{responsibility.DimensionLifecycle}})
	if err != nil {
		t.Fatalf("register contract: %v", err)
	}
	if _, err := f.resp.WriteResponsibilityClaim(ctx(), responsibility.WriteClaimInput{
		ClaimID: "claim.LIFECYCLE", ResourceID: child.ResourceID,
		Dimension: responsibility.DimensionLifecycle, Party: responsibility.PartyHyAgent,
		EvidenceID: contract.EvidenceID, Basis: contract.Basis}); err != nil {
		t.Fatalf("claim LIFECYCLE: %v", err)
	}

	// a restart needs LIFECYCLE *and* AUTHORITY. The managed launch contract covers only LIFECYCLE, so the
	// first attempt is refused and names AUTHORITY: lifecycle ownership does not spread (packet §22).
	restartWork := f.registerWork(t, Work{
		WorkID: "work.restart-helper-early", Title: "restart the managed helper too early",
		WorkClass: "work.pipeline", ActionClass: "work.pipeline",
		ServesOutcome: "pipeline setup time reduced by 50%", AdvancesEvidence: []string{testEvidence},
		MutatesWorkspace: true,
	})
	f.provider.Script(restartWork.WorkID,
		ProviderResponse{Proposals: []ToolProposal{{ActionID: "act-restart-early", ToolID: "runtime.lifecycle",
			TargetResourceID: child.ResourceID}}},
		finalTurn("done"))
	if _, err := f.loop.RunWork(ctx(), restartWork.WorkID, Budget{}); err != nil {
		t.Fatalf("run early restart: %v", err)
	}
	if f.lifecycleTool.Calls() != 0 {
		t.Fatal("lifecycle ownership must not imply AUTHORITY")
	}
	_, earlyInvocation := firstInvocation(t, f, restartWork.WorkID)
	if !strings.Contains(earlyInvocation.StateReason, string(responsibility.DimensionAuthority)) {
		t.Fatalf("the refusal must name the missing dimension: %+v", earlyInvocation)
	}

	// AUTHORITY has to come from its own accepted authority, not from the launch contract
	authorityEvidence, err := f.resp.RegisterResponsibilityEvidence(ctx(),
		responsibility.ResponsibilityEvidence{EvidenceID: "ev.restart-authority",
			Kind: responsibility.EvidenceProductAuthority, Locator: "TPR-FORM-005#managed-helper",
			Basis: "HyAgent may restart helpers it launched and supervises"})
	if err != nil {
		t.Fatalf("register authority: %v", err)
	}
	if _, err := f.resp.WriteResponsibilityClaim(ctx(), responsibility.WriteClaimInput{
		ClaimID: "claim.AUTHORITY", ResourceID: child.ResourceID,
		Dimension: responsibility.DimensionAuthority, Party: responsibility.PartyHyAgent,
		EvidenceID: authorityEvidence.EvidenceID, Basis: authorityEvidence.Basis}); err != nil {
		t.Fatalf("claim AUTHORITY: %v", err)
	}

	// now the covered dimensions permit the mutation
	lifecycleWork := f.registerWork(t, Work{
		WorkID: "work.restart-helper", Title: "restart the managed helper", WorkClass: "work.pipeline",
		ActionClass: "work.pipeline", ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{testEvidence}, MutatesWorkspace: true,
	})
	f.lifecycleTool.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "helper restarted", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	f.provider.Script(lifecycleWork.WorkID,
		ProviderResponse{Proposals: []ToolProposal{{ActionID: "act-restart-helper", ToolID: "runtime.lifecycle",
			TargetResourceID: child.ResourceID}}},
		finalTurn("helper restarted"))
	outcome, err := f.loop.RunWork(ctx(), lifecycleWork.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkSucceeded || f.lifecycleTool.Calls() != 1 {
		t.Fatalf("a covered dimension must permit the mutation: %+v (calls=%d)", outcome, f.lifecycleTool.Calls())
	}

	// DATA is not covered by the contract, so a data mutation on the same resource is refused
	dataWork := f.registerWork(t, Work{
		WorkID: "work.purge-helper-data", Title: "purge helper data", WorkClass: "work.pipeline",
		ActionClass: "work.pipeline", ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{testEvidence}, MutatesWorkspace: true,
	})
	f.provider.Script(dataWork.WorkID,
		ProviderResponse{Proposals: []ToolProposal{{ActionID: "act-purge", ToolID: "resource.data.mutate",
			TargetResourceID: child.ResourceID}}},
		finalTurn("purged"))
	outcome, err = f.loop.RunWork(ctx(), dataWork.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if f.dataTool.Calls() != 0 {
		t.Fatal("lifecycle/authority ownership must not spread to DATA")
	}
	if outcome.WorkState != WorkFailed {
		t.Fatalf("the uncovered dimension must fail closed: %+v", outcome)
	}
	entry, err := f.resp.WhoIsResponsible(ctx(), child.ResourceID, responsibility.DimensionData)
	if err != nil || entry.State != responsibility.StateUnknown {
		t.Fatalf("DATA must stay UNKNOWN: %+v (%v)", entry, err)
	}
}

// Proof E — restart during and after the loop: nothing is lost and no committed tool mutation is repeated.
func TestTP11ProofE_RestartKeepsDurableState(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	if _, err := f.loop.RunWork(ctx(), work.WorkID, Budget{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	before, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(before) != 1 {
		t.Fatalf("history: %+v (%v)", before, err)
	}
	if len(before[0].InvocationIDs) != 1 || len(before[0].ResultIDs) != 1 {
		t.Fatalf("the run did not commit one invocation and one result: %+v (reason %s)",
			before[0], before[0].StateReason)
	}
	executionID := before[0].ExecutionID
	resultID := before[0].ResultIDs[0]

	f.restart()

	after, err := f.loop.CurrentExecution(ctx(), executionID)
	if err != nil {
		t.Fatalf("execution after restart: %v", err)
	}
	if after.State != ExecSucceeded || len(after.InvocationIDs) != 1 || after.ResultIDs[0] != resultID {
		t.Fatalf("the execution must survive a restart unchanged: %+v", after)
	}
	work, err = f.loop.CurrentWork(ctx(), testWorkID)
	if err != nil || work.State != WorkSucceeded {
		t.Fatalf("work must survive the restart: %+v (%v)", work, err)
	}
	if goal, err := f.guard.CurrentGoal(ctx()); err != nil || goal.GoalID != testGoalID {
		t.Fatalf("goal must survive the restart: %+v (%v)", goal, err)
	}
	report, err := f.loop.RecoverWork(ctx(), testWorkID)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if report.RequiresNewAttempt || len(report.Entries) != 0 || len(report.UncertainMutations) != 0 {
		t.Fatalf("a completed run needs no recovery: %+v", report)
	}
	// recovery must not re-execute the committed invocation
	if f.edit.Calls() != 1 {
		t.Fatalf("recovery re-executed a committed tool: %d", f.edit.Calls())
	}
	after, err = f.loop.CurrentExecution(ctx(), executionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	if len(after.InvocationIDs) != 1 || after.InvocationCount != 1 {
		t.Fatalf("recovery duplicated the invocation: %+v", after)
	}
}
