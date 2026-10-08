package agentloop

import (
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// TP-12 durability proofs (packet §23/§24). Durability is asserted against durable facts only: the loop is
// closed and reopened, and the surviving state must explain exactly what happened.
//
// A crash is simulated faithfully: the fault hook panics at a named stage, which is what "the process died
// here" means — the transaction that was open rolls back and nothing after the last commit exists. Session
// state is deliberately not durable in a way that could hide this: a lost session must never be able to
// carry Goal/Work/Execution state with it.

// errCrashSimulated marks a simulated process death.
type crashSignal struct{ stage string }

func (c crashSignal) Error() string { return "simulated process crash at " + c.stage }

// crashAt makes the loop die at one named stage.
func (f *fixture) crashAt(stage string) {
	f.loop.fault = func(current string) error {
		if current == stage {
			panic(crashSignal{stage: stage})
		}
		return nil
	}
}

// simulateCrash runs fn and swallows the simulated crash signal.
func simulateCrash(t *testing.T, fn func()) (recovered bool) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(crashSignal); ok {
				recovered = true
				return
			}
			panic(r)
		}
	}()
	fn()
	return false
}

// Proof A — provider session loss: Goal, Work, Execution history and the Allowed Work Set survive, and a
// fresh session can be established.
func TestTP12ProofA_ProviderSessionLoss(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("done"))
	f.provider.LoseSession()

	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.StopReason != StopRetryPending || outcome.RetryClass != Retryable {
		t.Fatalf("a lost session is a transient provider failure: %+v", outcome)
	}
	if f.edit.Calls() != 0 {
		t.Fatal("no action may run when the provider turn failed")
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("execution history: %+v (%v)", history, err)
	}
	session, err := f.loop.CurrentSession(ctx(), history[0].SessionID)
	if err != nil {
		t.Fatalf("session: %v", err)
	}
	if session.State != SessionLost {
		t.Fatalf("the session loss must be durable: %+v", session)
	}

	f.restart()

	if goal, err := f.guard.CurrentGoal(ctx()); err != nil || goal.GoalID != testGoalID {
		t.Fatalf("the Goal must survive a session loss: %+v (%v)", goal, err)
	}
	reloaded, err := f.loop.CurrentWork(ctx(), work.WorkID)
	if err != nil || reloaded.WorkID != work.WorkID {
		t.Fatalf("the Work must survive a session loss: %+v (%v)", reloaded, err)
	}
	if len(reloaded.ExecutionIDs) != 1 {
		t.Fatalf("execution history must survive: %+v", reloaded)
	}
	binding, err := f.loop.CurrentGoalBinding(ctx())
	if err != nil {
		t.Fatalf("the loop must be able to re-read current goal truth: %v", err)
	}
	if binding.GoalID != testGoalID || binding.Revision == 0 || binding.Contract.ExpectedOutcome == "" {
		t.Fatalf("the binding must carry the current durable goal facts: %+v", binding)
	}
	resumed, err := f.loop.ResumeProviderSession(ctx(), history[0].ExecutionID)
	if err != nil {
		t.Fatalf("resume session: %v", err)
	}
	if resumed.State != SessionOpen || resumed.SessionID == session.SessionID {
		t.Fatalf("a fresh session must be established: %+v", resumed)
	}
	// a new attempt after the transient failure completes normally
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	outcome, err = f.loop.RetryWork(ctx(), work.WorkID, "provider session was re-established", Budget{})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if outcome.WorkState != WorkSucceeded || outcome.Attempt != 2 {
		t.Fatalf("the retry must be a new attempt: %+v", outcome)
	}
}

// Proof B — crash after AUTHORIZED but before the tool started: the run is never presented as executed.
func TestTP12ProofB_CrashAfterAuthorizedBeforeTool(t *testing.T) {
	f := newFixture(t)
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("done"))
	f.crashAt("invocation.start")

	if !simulateCrash(t, func() { _, _ = f.loop.RunWork(ctx(), work.WorkID, Budget{}) }) {
		t.Fatal("the simulated crash did not happen")
	}
	f.loop.fault = nil

	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	execution := history[0]
	if execution.State != ExecAuthorized {
		t.Fatalf("the executed phase before the crash is AUTHORIZED, got %s", execution.State)
	}
	if len(execution.InvocationIDs) != 0 || len(execution.ResultIDs) != 0 {
		t.Fatalf("no invocation may exist after the crash: %+v", execution)
	}
	if f.edit.Calls() != 0 {
		t.Fatal("the tool must not have been invoked")
	}

	f.restart()
	report, err := f.loop.RecoverWork(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if !report.RequiresNewAttempt || len(report.Entries) != 1 {
		t.Fatalf("an interrupted execution must require recovery: %+v", report)
	}
	entry := report.Entries[0]
	if entry.PreviousState != ExecAuthorized || entry.CurrentState != ExecRecoveryRequired {
		t.Fatalf("unexpected recovery transition: %+v", entry)
	}
	if len(entry.UncertainInvocationIDs) != 0 {
		t.Fatalf("nothing ran, so nothing may be reported uncertain: %+v", entry)
	}
	after, err := f.loop.CurrentExecution(ctx(), execution.ExecutionID)
	if err != nil {
		t.Fatalf("execution: %v", err)
	}
	if after.State != ExecRecoveryRequired || after.StopReason == StopCompleted {
		t.Fatalf("the execution must never look successful: %+v", after)
	}
	work2, err := f.loop.CurrentWork(ctx(), work.WorkID)
	if err != nil || work2.State == WorkSucceeded {
		t.Fatalf("the work must not be falsely successful: %+v (%v)", work2, err)
	}
	explanation, err := f.loop.ExplainExecution(ctx(), execution.ExecutionID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.AcceptanceClaimed {
		t.Fatal("no acceptance may be claimed")
	}
}

// Proof C1 — the tool executed and its Result is durable, then the process died before the next model turn:
// the Result survives and the committed invocation is not executed again.
func TestTP12ProofC1_CrashAfterToolResult(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.crashAt("run.finalize")

	if !simulateCrash(t, func() { _, _ = f.loop.RunWork(ctx(), work.WorkID, Budget{}) }) {
		t.Fatal("the simulated crash did not happen")
	}
	f.loop.fault = nil
	if f.edit.Calls() != 1 {
		t.Fatalf("the tool ran exactly once before the crash, got %d", f.edit.Calls())
	}

	f.restart()
	report, err := f.loop.RecoverWork(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if !report.RequiresNewAttempt {
		t.Fatalf("the interrupted run must require a new attempt: %+v", report)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	execution := history[0]
	if len(execution.ResultIDs) != 1 || len(execution.InvocationIDs) != 1 {
		t.Fatalf("the committed result must survive: %+v", execution)
	}
	invocation, err := f.loop.CurrentInvocation(ctx(), execution.InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if invocation.State != InvocationCompleted {
		t.Fatalf("a completed invocation must stay completed: %+v", invocation)
	}
	if f.edit.Calls() != 1 {
		t.Fatalf("recovery must not re-execute a committed mutation: %d", f.edit.Calls())
	}
	// the recorded evidence is still current and usable after the restart
	if evidence, err := f.guard.CurrentEvidence(ctx(), testEvidence); err != nil || evidence == nil {
		t.Fatalf("produced evidence must survive: %+v (%v)", evidence, err)
	}
	// and a fresh attempt can finish the work
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	outcome, err := f.loop.RetryWork(ctx(), work.WorkID, "resume after crash", Budget{})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if outcome.WorkState != WorkSucceeded || outcome.Attempt != 2 {
		t.Fatalf("resume from durable state must be possible: %+v", outcome)
	}
	if f.edit.Calls() != 2 {
		t.Fatalf("the new attempt is a new execution: %d", f.edit.Calls())
	}
}

// Proof C2 — the process died while a mutating invocation was in flight: the side effect is uncertain, the
// execution requires recovery, and nothing retries the mutation blindly.
func TestTP12ProofC2_UncertainMutationIsNotRetried(t *testing.T) {
	f := newFixture(t)
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.crashAt("invocation.complete")

	if !simulateCrash(t, func() { _, _ = f.loop.RunWork(ctx(), work.WorkID, Budget{}) }) {
		t.Fatal("the simulated crash did not happen")
	}
	f.loop.fault = nil
	if f.edit.Calls() != 1 {
		t.Fatalf("the tool ran once before the crash: %d", f.edit.Calls())
	}

	f.restart()
	report, err := f.loop.RecoverWork(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if len(report.UncertainMutations) != 1 {
		t.Fatalf("the in-flight mutation must be reported uncertain: %+v", report)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	invocation, err := f.loop.CurrentInvocation(ctx(), history[0].InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if invocation.State != InvocationUncertain {
		t.Fatalf("a mutating invocation that may have taken effect is UNCERTAIN: %+v", invocation)
	}
	if len(history[0].ResultIDs) != 0 {
		t.Fatalf("no result may be invented for an unconfirmed side effect: %+v", history[0])
	}
	if history[0].State != ExecRecoveryRequired {
		t.Fatalf("the execution must require recovery: %+v", history[0])
	}
	if f.edit.Calls() != 1 {
		t.Fatalf("recovery must not blindly retry the mutation: %d", f.edit.Calls())
	}
	// a new attempt must not repeat the same logical action while its side effect is still uncertain
	f.provider.Script(work.WorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", ProducedEvidence: []string{testEvidence}}))
	outcome, err := f.loop.RetryWork(ctx(), work.WorkID, "operator decided to continue", Budget{})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if outcome.WorkState != WorkFailed || outcome.StopReason != StopRecovery {
		t.Fatalf("a blind repeat must be refused: %+v", outcome)
	}
	if f.edit.Calls() != 1 {
		t.Fatalf("the uncertain invocation must not execute again: %d", f.edit.Calls())
	}
	second, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(second) != 2 {
		t.Fatalf("the refused attempt must still be recorded: %+v (%v)", second, err)
	}
	if second[1].State != ExecRecoveryRequired {
		t.Fatalf("the refused attempt must end in RECOVERY_REQUIRED: %+v", second[1])
	}

	// #88 R2: releasing the fence needs an accepted authority scoped to this action, and no such authority
	// exists in this repository. The loop fails closed: the invocation stays UNCERTAIN, the fence stays
	// closed and the tool is never invoked again.
	uncertain, err := f.loop.CurrentInvocation(ctx(), history[0].InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	observation := f.observeEffect(t, "work.observe-effect", "act-observe")
	request := f.strongestReconciliation(t, uncertain, observation, ReconciliationObservedNotApplied,
		"AGENTS.md")
	if _, err := f.loop.ReconcileUncertainInvocation(ctx(), uncertain.InvocationID, request); err == nil {
		t.Fatal("an arbitrary or self-authored authority must not release the fence")
	}
	// #88 R3 scope: this is a fail-closed non-repeat proof, NOT positive authorized recovery. The positive
	// release path is labelled UNSUPPORTED_AUTHORITY_PATH / POSITIVE_RECOVERY_NOT_AVAILABLE: no accepted
	// authority is scoped to "this uncertain side effect may be retried", so the fence is permanent until one
	// exists, and allowlisting a gate string would be unsafe.
	if gates := RecognisedReconciliationGates(); len(gates) != 0 {
		t.Fatalf("the positive recovery path must stay unsupported: %v", gates)
	}
	stillFenced, err := f.loop.CurrentInvocation(ctx(), uncertain.InvocationID)
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if stillFenced.State != InvocationUncertain || stillFenced.RecoveryDecisionID != "" {
		t.Fatalf("the invocation must stay uncertain and undecided: %+v", stillFenced)
	}
	assertSameActionRefused(t, f, work, "act-edit")
	if f.edit.Calls() != 1 {
		t.Fatalf("the fenced action must not run again: %d", f.edit.Calls())
	}
	f.restart()
	assertSameActionRefused(t, f, work, "act-edit")
}

// Proof D — a frozen guard stays frozen across a restart.
func TestTP12ProofD_FrozenStateSurvivesRestart(t *testing.T) {
	f := newFixture(t)
	drifting := f.registerWork(t, Work{
		WorkID: "work.undeclared", Title: "unrequested refactor", WorkClass: "unrelated.refactor",
		ActionClass: "unrelated.refactor", MutatesWorkspace: true,
	})
	f.provider.Script(drifting.WorkID, mutation("act-drift", "shell.run"), finalTurn("done"))
	outcome, err := f.loop.RunWork(ctx(), drifting.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.StopReason != StopFrozen {
		t.Fatalf("expected a freeze: %+v", outcome)
	}
	f.restart()

	state, err := f.guard.GuardState(ctx())
	if err != nil || state != goalguard.GuardFrozenReplanRequired {
		t.Fatalf("the frozen state must survive a restart: %s (%v)", state, err)
	}
	report, err := f.loop.RecoverWork(ctx(), drifting.WorkID)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if report.GuardState != goalguard.GuardFrozenReplanRequired {
		t.Fatalf("recovery must observe the frozen guard: %+v", report)
	}
	found := false
	for _, note := range report.Notes {
		if containsString(note, "FROZEN_REPLAN_REQUIRED") {
			found = true
		}
	}
	if !found {
		t.Fatalf("recovery must state that it does not unfreeze: %v", report.Notes)
	}
	// and a mutating action is still refused after the restart
	f.shell.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "done", AssertionSatisfied: true}))
	outcome, err = f.loop.RunWork(ctx(), drifting.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run after restart: %v", err)
	}
	if outcome.StopReason != StopFrozen || f.shell.Calls() != 0 {
		t.Fatalf("a frozen guard must keep refusing mutations: %+v (calls=%d)", outcome, f.shell.Calls())
	}
}
