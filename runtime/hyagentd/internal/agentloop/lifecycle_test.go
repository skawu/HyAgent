package agentloop

import (
	"context"
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// Lifecycle (packet §15) and query surface (packet §27).

// The durable phases are real: each one is observable after a crash at the next stage, so the state machine
// is not a decoration over a single "running" flag.
func TestLifecycleDurablePhases(t *testing.T) {
	cases := []struct {
		stage string
		want  ExecutionState
	}{
		{"invocation.start", ExecAuthorized},
		{"invocation.complete", ExecWaitingTool},
		{"run.finalize", ExecRunning},
	}
	for _, tc := range cases {
		t.Run(tc.stage, func(t *testing.T) {
			f := newFixture(t)
			work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
			f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
				Transport: "local", ProducedEvidence: []string{testEvidence}}))
			f.crashAt(tc.stage)
			if !simulateCrash(t, func() { _, _ = f.loop.RunWork(ctx(), work.WorkID, Budget{}) }) {
				t.Fatal("the simulated crash did not happen")
			}
			f.loop.fault = nil
			history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
			if err != nil || len(history) != 1 {
				t.Fatalf("history: %+v (%v)", history, err)
			}
			if history[0].State != tc.want {
				t.Fatalf("a crash at %s must leave the execution in %s, got %s (reason %s)", tc.stage,
					tc.want, history[0].State, history[0].StateReason)
			}
			// the phase survives a restart
			f.restart()
			reloaded, err := f.loop.CurrentExecution(ctx(), history[0].ExecutionID)
			if err != nil {
				t.Fatalf("execution after restart: %v", err)
			}
			if reloaded.State != tc.want {
				t.Fatalf("the phase must survive a restart: %+v", reloaded)
			}
		})
	}
}

func TestLifecycleHappyPathPhasesAndQuery(t *testing.T) {
	f := newFixture(t)
	var observed []ExecutionState
	f.provider.OnTurn = func(_ context.Context, req ProviderRequest) error {
		execution, err := f.loop.CurrentExecution(ctx(), req.ExecutionID)
		if err == nil {
			observed = append(observed, execution.State)
		}
		return nil
	}
	f.edit.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "applied", AssertionSatisfied: true,
		Transport: "local", Stdout: "applied\n", ProducedEvidence: []string{testEvidence}}))
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("applied"))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	f.provider.OnTurn = nil
	if outcome.WorkState != WorkSucceeded || outcome.Execution != ExecSucceeded {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
	// the first turn is entered after the execution moved out of CREATED
	if len(observed) == 0 || observed[0] != ExecWaitingProvider {
		t.Fatalf("the loop must await a provider turn before calling one: %+v", observed)
	}

	reloaded, err := f.loop.CurrentWork(ctx(), work.WorkID)
	if err != nil || reloaded.State != WorkSucceeded {
		t.Fatalf("current work: %+v (%v)", reloaded, err)
	}
	state, err := f.loop.CurrentWorkState(ctx(), work.WorkID)
	if err != nil || state != WorkSucceeded {
		t.Fatalf("current work state: %s (%v)", state, err)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("execution history: %+v (%v)", history, err)
	}
	explanation, err := f.loop.ExplainExecution(ctx(), history[0].ExecutionID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	chain := strings.Join(explanation.Chain, " | ")
	for _, want := range []string{"goal " + testGoalID, "work " + testWorkID, "execution ",
		"admission=ALLOW", "invocation=COMPLETED", "result ", "evidence " + testEvidence} {
		if !strings.Contains(chain, want) {
			t.Fatalf("the explanation chain must contain %q: %s", want, chain)
		}
	}
	if len(explanation.Invocations) != 1 || explanation.Invocations[0].Result == nil {
		t.Fatalf("the explanation must include the invocation and its result: %+v", explanation.Invocations)
	}
	if len(explanation.Turns) != 2 {
		t.Fatalf("both provider turns must be explained: %+v", explanation.Turns)
	}
	if explanation.AcceptanceClaimed {
		t.Fatal("the loop must never claim acceptance")
	}
	if explanation.Work.State != WorkSucceeded || explanation.Execution.State != ExecSucceeded {
		t.Fatalf("unexpected explanation state: %+v", explanation)
	}
}

// A blocked run explains its barrier without needing any invocation.
func TestLifecycleBlockedRunExplainsBarrier(t *testing.T) {
	f := newFixture(t)
	f.setBlocker(t, goalguard.BlockingBoundary{
		BlockerID: "blk-explain", BlockerType: "missing-required-evidence",
		BlockedOutcome: "pipeline setup time reduced by 50%", AffectedWork: []string{"work.pipeline"},
		StillAllowedWork: []string{"work.diagnostics"}, ForbiddenExpansion: []string{"unrelated.refactor"},
		SafetyAuthorityConsequence: "the required evidence cannot be produced yet", Freshness: "current",
		RecoveryCondition: "the required evidence becomes available",
		Recovery:          &goalguard.RecoveryCondition{Kind: goalguard.RecoveryRequiredEvidence}})
	work := f.scriptRun(t, testWorkID, mutation("act-edit", "repo.edit"), finalTurn("done"))
	if _, err := f.loop.RunWork(ctx(), work.WorkID, Budget{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	history, err := f.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	explanation, err := f.loop.ExplainExecution(ctx(), history[0].ExecutionID)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if explanation.Barrier == nil || explanation.Barrier.Kind != "ADMISSION_BLOCK" {
		t.Fatalf("the blocked run must explain its barrier: %+v", explanation.Barrier)
	}
	if !strings.Contains(strings.Join(explanation.Reasons, " | "), "blocked work") {
		t.Fatalf("the reason must describe the block: %v", explanation.Reasons)
	}
}

// The read-only path is admitted and executed without a mutation authority, and it is recorded as read-only.
func TestLifecycleReadOnlyPath(t *testing.T) {
	f := newFixture(t)
	// the action must produce the evidence the Work declared it advances, otherwise the result is not mapped
	// to the Work's obligation and cannot close it (#88 R3-P0-1)
	f.diagnostics.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "inspected", AssertionSatisfied: true,
		Transport: "local", ResolvedExecutable: "/usr/bin/ls", Stdout: "file1\nfile2\n",
		ProducedEvidence: []string{testEvidence}}))
	work := f.registerWork(t, Work{
		WorkID: "work.diagnostics", Title: "inspect the pipeline layout", WorkClass: "work.pipeline",
		ActionClass: "work.pipeline", ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{testEvidence}})
	f.provider.Script(work.WorkID, mutation("act-read", "diag.read"), finalTurn("inspected"))
	outcome, err := f.loop.RunWork(ctx(), work.WorkID, Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != WorkSucceeded {
		t.Fatalf("a read-only work without required evidence must complete: %+v", outcome)
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	if !invocation.ReadOnly || invocation.Capability != CapabilityReadOnly {
		t.Fatalf("the invocation must be recorded as read-only: %+v", invocation)
	}
	if invocation.AdmissionOutcome != string(goalguard.Allow) {
		t.Fatalf("read-only work inside the goal is admitted: %+v", invocation)
	}
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State != ResultPass || result.ExitStatus != 0 || result.ResolvedExecutable != "/usr/bin/ls" ||
		result.StdoutDigest == "" {
		t.Fatalf("the result must carry the recorded evidence semantics: %+v", result)
	}
}

// An empty output is never a PASS (AGENTS.md validation-command truthfulness rule).
func TestLifecycleEmptyOutputIsNotPass(t *testing.T) {
	f := newFixture(t)
	f.diagnostics.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "the expected file is listed",
		AssertionSatisfied: false, Transport: "local", ResolvedExecutable: "/usr/bin/ls", Stdout: ""}))
	work := f.registerWork(t, Work{
		WorkID: "work.diagnostics", Title: "inspect the pipeline layout", WorkClass: "work.pipeline",
		ActionClass: "work.pipeline", ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{testEvidence}})
	f.provider.Script(work.WorkID, mutation("act-read", "diag.read"), finalTurn("inspected"))
	if _, err := f.loop.RunWork(ctx(), work.WorkID, Budget{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State == ResultPass {
		t.Fatalf("empty output with an unsatisfied assertion must not be PASS: %+v", result)
	}
	if result.State != ResultAssertionFailed {
		t.Fatalf("expected ASSERTION_FAILED: %+v", result)
	}
	if invocation.State != InvocationFailed {
		t.Fatalf("the invocation must record the failure: %+v", invocation)
	}
}

// An unresolvable tool is TOOL_NOT_FOUND, not a failed command and never a PASS.
func TestLifecycleToolNotFoundIsDistinct(t *testing.T) {
	f := newFixture(t)
	// the executable could not be resolved: NOT_FOUND, with no process started
	f.diagnostics.Push(ToolOutcome{Resolution: ResolutionNotFound, Started: false, ExitStatus: -1,
		Stderr: "no such tool", ResolvedExecutable: "definitely-not-a-real-binary"})
	work := f.registerWork(t, Work{
		WorkID: "work.diagnostics", Title: "inspect the pipeline layout", WorkClass: "work.pipeline",
		ActionClass: "work.pipeline", ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{testEvidence}})
	f.provider.Script(work.WorkID, mutation("act-read", "diag.read"), finalTurn("inspected"))
	if _, err := f.loop.RunWork(ctx(), work.WorkID, Budget{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	_, invocation := firstInvocation(t, f, work.WorkID)
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State != ResultToolNotFound {
		t.Fatalf("a missing tool must stay distinguishable: %+v", result)
	}
}

// The tool registry refuses ambiguous capability declarations instead of interpreting them generously.
func TestLifecycleToolDeclarationIsFailClosed(t *testing.T) {
	readOnlyWithMutation := &scriptedTool{spec: ToolSpec{ToolID: "confused", Capability: CapabilityReadOnly,
		MutationKind: "workspace.edit"}}
	if _, err := NewToolRegistry(readOnlyWithMutation); err == nil {
		t.Fatal("a read-only tool that declares a mutation must be refused")
	}
	mutatingWithoutKind := &scriptedTool{spec: ToolSpec{ToolID: "silent", Capability: CapabilityMutation}}
	if _, err := NewToolRegistry(mutatingWithoutKind); err == nil {
		t.Fatal("a mutating tool without a declared kind must be refused")
	}
	undeclaredCapability := &scriptedTool{spec: ToolSpec{ToolID: "mystery"}}
	if _, err := NewToolRegistry(undeclaredCapability); err == nil {
		t.Fatal("a tool must declare its capability explicitly")
	}
	resourceToolWithoutChecks := &scriptedTool{spec: ToolSpec{ToolID: "resource-ish",
		Capability: CapabilityMutation, MutationKind: "resource.lifecycle", RequiresResource: true}}
	if _, err := NewToolRegistry(resourceToolWithoutChecks); err == nil {
		t.Fatal("a resource tool must declare the responsibility dimensions it needs")
	}
}
