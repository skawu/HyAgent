package agentloop

import (
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// Atomicity (packet §30). One logical internal transition is one Factstore transaction: a failure at any
// stage rolls the whole transition back, and no half state is observable. Rollback is proven with
// deterministic stage injection, never assumed.

// injectFault makes the loop fail at the named stages.
func injectFault(f *fixture, stages ...string) {
	fail := map[string]bool{}
	for _, stage := range stages {
		fail[stage] = true
	}
	f.loop.fault = func(stage string) error {
		if fail[stage] {
			return errInjected(stage)
		}
		return nil
	}
}

type injectedFault struct{ stage string }

func (e injectedFault) Error() string { return "injected persistence failure at stage " + e.stage }

func errInjected(stage string) error { return injectedFault{stage: stage} }

func TestAtomicityWorkAndExecutionTransitions(t *testing.T) {
	t.Run("work.register", func(t *testing.T) {
		f := newFixture(t)
		injectFault(f, "work.register")
		if _, err := f.loop.RegisterWork(ctx(), f.standardWork(testWorkID)); err == nil {
			t.Fatal("injected failure was not surfaced")
		}
		f.loop.fault = nil
		if _, err := f.loop.CurrentWork(ctx(), testWorkID); err == nil {
			t.Fatal("half state: a work survived a rolled-back registration")
		}
		if _, err := f.loop.RegisterWork(ctx(), f.standardWork(testWorkID)); err != nil {
			t.Fatalf("the same registration must succeed once persistence works: %v", err)
		}
	})

	t.Run("execution.create", func(t *testing.T) {
		f := newFixture(t)
		f.registerWork(t, f.standardWork(testWorkID))
		f.provider.Script(testWorkID, finalTurn("done"))
		injectFault(f, "execution.create")
		if _, err := f.loop.RunWork(ctx(), testWorkID, Budget{}); err == nil {
			t.Fatal("injected failure was not surfaced")
		}
		f.loop.fault = nil
		work, err := f.loop.CurrentWork(ctx(), testWorkID)
		if err != nil {
			t.Fatalf("work: %v", err)
		}
		if len(work.ExecutionIDs) != 0 || work.State != WorkPending {
			t.Fatalf("half state: an execution was linked by a rolled-back attempt: %+v", work)
		}
	})
}

func TestAtomicityInvocationStartRollsBack(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("done"))
	injectFault(f, "invocation.start")

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	f.loop.fault = nil
	if outcome.WorkState == WorkSucceeded {
		t.Fatalf("a failed invocation start must not succeed: %+v", outcome)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	execution := history[0]
	if len(execution.InvocationIDs) != 0 || execution.InvocationCount != 0 {
		t.Fatalf("half state: an invocation was linked by a rolled-back start: %+v", execution)
	}
	if len(execution.ResultIDs) != 0 {
		t.Fatalf("half state: a result exists without an invocation: %+v", execution)
	}
	if execution.State == ExecSucceeded || execution.State == ExecWaitingTool {
		t.Fatalf("the execution must not claim a tool was running: %+v", execution)
	}
}

func TestAtomicityDeferredEvidenceFactsRollBack(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	injectFault(f, "invocation.complete")

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	f.loop.fault = nil
	if outcome.WorkState == WorkSucceeded {
		t.Fatalf("a rolled-back completion must not succeed: %+v", outcome)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	execution := history[0]
	if len(execution.ResultIDs) != 0 {
		t.Fatalf("half state: a result survived a rolled-back completion: %+v", execution)
	}
	// the STARTED marker committed by the earlier transaction is the honest remaining fact: the side effect
	// may have happened, so ending the run classifies it as uncertain instead of claiming it did not happen
	invocation, err := f.loop.CurrentInvocation(ctx(), execution.InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if invocation.State != InvocationUncertain {
		t.Fatalf("the unconfirmed mutation must be classified uncertain: %+v", invocation)
	}
	if invocation.ResultID != "" {
		t.Fatalf("no result may exist for a rolled-back completion: %+v", invocation)
	}
	// the run cannot pretend the side effect did not happen: the invocation is uncertain and the execution
	// requires recovery
	if invocation.State != InvocationUncertain {
		t.Fatalf("the uncompleted mutation must be classified uncertain: %+v", invocation)
	}
	if execution.State != ExecRecoveryRequired {
		t.Fatalf("the execution must require recovery: %+v", execution)
	}
	// and a later attempt must not repeat it blindly
	f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	outcome, err = f.loop.RetryWork(ctx(), work.WorkID, "try again", Budget{})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if outcome.StopReason != StopRecovery || f.edit.Calls() != 1 {
		t.Fatalf("the fence must stop a blind repeat: %+v (calls=%d)", outcome, f.edit.Calls())
	}
	// #88 R2: the fence cannot be released by a file or by a caller-authored decision, so the uncertainty is
	// terminal for this action and the invocation stays UNCERTAIN
	observation := f.observeEffect(t, "work.observe-effect", "act-observe")
	request := f.strongestReconciliation(t, invocation, observation, ReconciliationObservedNotApplied, "GATE")
	if _, err := f.loop.ReconcileUncertainInvocation(ctx(), invocation.InvocationID, request); err == nil {
		t.Fatal("no accepted authority exists, so the fence must stay closed")
	}
	stillFenced, err := f.loop.CurrentInvocation(ctx(), invocation.InvocationID)
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if stillFenced.State != InvocationUncertain || stillFenced.RecoveryDecisionID != "" {
		t.Fatalf("the invocation must stay fenced: %+v", stillFenced)
	}
}

func TestAtomicityRunFinalizeRollsBack(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	injectFault(f, "run.finalize")

	// a persistence failure while writing the end state is reported to the caller: the run is not finished,
	// and the durable facts stay exactly as they were
	if _, err := f.loop.RunWork(ctx(), work.WorkID, Budget{}); err == nil {
		t.Fatal("a failed finalize must be reported")
	}
	f.loop.fault = nil
	reloaded, err := f.loop.CurrentWork(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("work: %v", err)
	}
	if reloaded.State != WorkInProgress {
		t.Fatalf("the work must keep its committed state: %+v", reloaded)
	}
	// the committed inventory is intact: one invocation, one result, still not a success
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	if len(history[0].ResultIDs) != 1 {
		t.Fatalf("the committed result must survive: %+v", history[0])
	}
	if history[0].State == ExecSucceeded {
		t.Fatalf("the execution must not be terminal: %+v", history[0])
	}
	// and a retry can finish the work
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	outcome, retryErr := f.loop.RetryWork(ctx(), work.WorkID, "finalize failed", Budget{})
	if retryErr != nil {
		t.Fatalf("retry: %v", retryErr)
	}
	if outcome.WorkState != WorkSucceeded {
		t.Fatalf("the retry must complete: %+v", outcome)
	}
}

func TestAtomicityDeniedInvocationRollsBack(t *testing.T) {
	f := newFixture(t)
	f.setBlocker(t, goalguard.BlockingBoundary{
		BlockerID: "blk-atomic", BlockerType: "missing-evidence",
		BlockedOutcome: "pipeline setup time reduced by 50%", AffectedWork: []string{"work.pipeline"},
		StillAllowedWork: []string{"work.diagnostics"}, ForbiddenExpansion: []string{"unrelated.refactor"},
		SafetyAuthorityConsequence: "evidence unavailable", Freshness: "current",
		RecoveryCondition: "evidence available",
		Recovery:          &goalguard.RecoveryCondition{Kind: goalguard.RecoveryRequiredEvidence}})
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("done"))
	injectFault(f, "invocation.denied")

	outcome, runErr := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if runErr != nil {
		t.Fatalf("run: %v", runErr)
	}
	f.loop.fault = nil
	// the denial could not be recorded, so the run fails closed instead of claiming a durable BLOCK that
	// does not exist in the durable facts
	if outcome.WorkState != WorkFailed || !strings.Contains(outcome.Reasons[0], "injected persistence failure") {
		t.Fatalf("an unrecordable denial must fail closed: %+v", outcome)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	if len(history[0].InvocationIDs) != 0 {
		t.Fatalf("half state: a denied invocation was linked by a rolled-back write: %+v", history[0])
	}
	if history[0].State != ExecFailed {
		t.Fatalf("the run must fail closed rather than claim a durable block: %+v", history[0])
	}
	if len(history[0].ResultIDs) != 0 {
		t.Fatalf("no result may exist for a denied action: %+v", history[0])
	}
	if f.edit.Calls() != 0 {
		t.Fatalf("the denied action must not have executed: %d", f.edit.Calls())
	}
}

func TestAtomicityEvidenceLinkFailureIsFailClosed(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	injectFault(f, "evidence.link.update")

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	f.loop.fault = nil
	if outcome.WorkState == WorkSucceeded {
		t.Fatalf("a failed evidence link update must not report success: %+v", outcome)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	link, err := f.loop.CurrentProducedEvidence(ctx(), history[0].InvocationIDs[0]+":evidence:"+testEvidence)
	if err != nil {
		t.Fatalf("the honest link must remain: %v", err)
	}
	if link.RecordedIntoGoal {
		t.Fatal("the link must not claim it reached the goal when the update rolled back")
	}
	// the Goal Guard remains the authority for evidence: it was written before the failed link update
	if evidence, err := f.guard.CurrentEvidence(ctx(), testEvidence); err != nil || evidence == nil {
		t.Fatalf("the recorded evidence is authoritative: %+v (%v)", evidence, err)
	}
}
