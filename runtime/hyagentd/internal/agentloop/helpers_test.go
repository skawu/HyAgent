package agentloop

import (
	"context"
	"sync"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/realization"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// Shared fixtures. Every fixture drives the real public API of the loop and of the accepted runtimes: a
// test may never write an execution state or an invocation by hand, and no test may inject an admission
// decision.

const (
	testGoalID   = "goal-agent-loop"
	testWorkID   = "work.pipeline.setup"
	testEvidence = "ev.pipeline"
)

func ctx() context.Context { return context.Background() }

type fixture struct {
	t             *testing.T
	dir           string
	guard         *goalguard.Guard
	resp          *responsibility.Registry
	real          *realization.Registry
	provider      *ScriptedProvider
	tools         *ToolRegistry
	diagnostics   *scriptedTool
	edit          *scriptedTool
	shell         *scriptedTool
	probe         *scriptedTool
	lifecycleTool *scriptedTool
	dataTool      *scriptedTool
	loop          *Loop
}

func testContract() goalguard.GoalContract {
	return goalguard.GoalContract{
		Why:              "reduce pipeline setup time",
		StateChange:      "pipeline setup becomes automated",
		ExpectedOutcome:  "pipeline setup time reduced by 50%",
		Scope:            []string{"work.pipeline"},
		OutOfScope:       []string{"unrelated.refactor"},
		Invariants:       []string{"no silent scope expansion"},
		RequiredEvidence: []string{testEvidence},
		Acceptance:       []string{"pipeline setup verified"},
		StopConditions:   []string{"STOP_IF_CANCELLED"},
		BlockingBoundary: "blocked only when required evidence is unavailable",
		HumanDecisions:   []string{"scope change"},
	}
}

// scriptedTool is a declared tool with a deterministic outcome queue. It counts how often it was actually
// invoked, which is how "the tool never executed" is proven.
type scriptedTool struct {
	spec     ToolSpec
	mu       sync.Mutex
	outcomes []ToolOutcome
	calls    int
}

func (s *scriptedTool) Spec() ToolSpec { return s.spec }

func (s *scriptedTool) Invoke(_ context.Context, _ ToolRequest) ToolOutcome {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if len(s.outcomes) == 0 {
		return ToolOutcome{ExitStatus: 0, Assertion: "default", AssertionSatisfied: true,
			ResolvedExecutable: s.spec.ToolID, Transport: "local"}
	}
	outcome := s.outcomes[0]
	s.outcomes = s.outcomes[1:]
	return outcome
}

func (s *scriptedTool) Calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func (s *scriptedTool) Push(outcomes ...ToolOutcome) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.outcomes = append(s.outcomes, outcomes...)
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	dir := t.TempDir()
	f := &fixture{t: t, dir: dir}
	guard, err := goalguard.Open(ctx(), dir)
	if err != nil {
		t.Fatalf("open goal guard: %v", err)
	}
	f.guard = guard
	if _, err := guard.BootstrapGoal(ctx(), testGoalID, testContract()); err != nil {
		t.Fatalf("bootstrap goal: %v", err)
	}
	resp, err := responsibility.Open(ctx(), dir)
	if err != nil {
		t.Fatalf("open responsibility: %v", err)
	}
	f.resp = resp
	real, err := realization.Open(ctx(), dir)
	if err != nil {
		t.Fatalf("open realization: %v", err)
	}
	f.real = real
	f.provider = NewScriptedProvider()
	f.diagnostics = &scriptedTool{spec: ToolSpec{ToolID: "diag.read", Capability: CapabilityReadOnly,
		Summary: "read-only diagnostics"}}
	f.edit = &scriptedTool{spec: ToolSpec{ToolID: "repo.edit", Capability: CapabilityMutation,
		MutationKind: "workspace.edit"}}
	f.shell = &scriptedTool{spec: ToolSpec{ToolID: "shell.run", Capability: CapabilityMutation,
		MutationKind: "workspace.command"}}
	f.probe = &scriptedTool{spec: ToolSpec{ToolID: "runtime.probe", Capability: CapabilityReadOnly}}
	f.lifecycleTool = &scriptedTool{spec: ToolSpec{ToolID: "runtime.lifecycle", Capability: CapabilityMutation,
		MutationKind: "resource.lifecycle", RequiresResource: true,
		ResponsibilityChecks: []ResponsibilityCheck{
			{Dimension: responsibility.DimensionLifecycle, RequiredParty: responsibility.PartyHyAgent},
			{Dimension: responsibility.DimensionAuthority, RequiredParty: responsibility.PartyHyAgent},
		}}}
	f.dataTool = &scriptedTool{spec: ToolSpec{ToolID: "resource.data.mutate", Capability: CapabilityMutation,
		MutationKind: "resource.data", RequiresResource: true,
		ResponsibilityChecks: []ResponsibilityCheck{
			{Dimension: responsibility.DimensionData, RequiredParty: responsibility.PartyHyAgent},
		}}}
	tools, err := NewToolRegistry(f.diagnostics, f.edit, f.shell, f.probe, f.lifecycleTool, f.dataTool)
	if err != nil {
		t.Fatalf("tool registry: %v", err)
	}
	f.tools = tools
	f.openLoop()
	// every runtime opened on this workspace holds a database handle and must be released before the
	// temporary directory can be removed
	t.Cleanup(func() {
		_ = f.loop.Close()
		_ = f.guard.Close()
		_ = f.resp.Close()
		_ = f.real.Close()
	})
	return f
}

func (f *fixture) openLoop() {
	f.t.Helper()
	loop, err := Open(ctx(), f.dir, Options{
		Provider:       f.provider,
		Tools:          f.tools,
		Responsibility: f.resp,
		Validation:     NewRealizationValidator(f.real),
	})
	if err != nil {
		f.t.Fatalf("open loop: %v", err)
	}
	f.loop = loop
}

// restart closes and reopens the loop against the same workspace, simulating a runtime process restart.
func (f *fixture) restart() {
	f.t.Helper()
	if err := f.loop.Close(); err != nil {
		f.t.Fatalf("close loop: %v", err)
	}
	f.openLoop()
}

// registerWork registers the standard work under the current goal.
func (f *fixture) registerWork(t *testing.T, work Work) Work {
	t.Helper()
	if work.WorkID == "" {
		t.Fatalf("work id is required")
	}
	registered, err := f.loop.RegisterWork(ctx(), work)
	if err != nil {
		t.Fatalf("register work %s: %v", work.WorkID, err)
	}
	return registered
}

func (f *fixture) standardWork(workID string) Work {
	return Work{
		WorkID:           workID,
		Title:            "automate pipeline setup",
		WorkClass:        "work.pipeline",
		ActionClass:      "work.pipeline",
		ServesOutcome:    "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{testEvidence},
		RequiredEvidence: []string{testEvidence},
		MutatesWorkspace: true,
	}
}

// scriptRun registers a standard work whose provider plan is the given responses.
func (f *fixture) scriptRun(t *testing.T, workID string, responses ...ProviderResponse) Work {
	t.Helper()
	work := f.registerWork(t, f.standardWork(workID))
	f.provider.Script(workID, responses...)
	return work
}

func mutation(actionID, toolID string) ProviderResponse {
	return ProviderResponse{Proposals: []ToolProposal{{ActionID: actionID, ToolID: toolID}}}
}

func finalTurn(summary string) ProviderResponse {
	return ProviderResponse{Final: true, Summary: summary}
}

// mutationGrant mints an admission authority for one governed Goal Guard mutation. Tests must obtain grants
// through admission, exactly like production code does.
func (f *fixture) mutationGrant(t *testing.T, actionID, class string) *goalguard.Grant {
	t.Helper()
	current, err := f.guard.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("current goal: %v", err)
	}
	decision, err := f.guard.Admit(ctx(), goalguard.AdmissionRequest{
		ActionID: actionID, GoalID: current.GoalID, ExpectedRevision: current.Revision,
		MutationClass: class, MutatesWorkspace: true})
	if err != nil {
		t.Fatalf("admit governed mutation %s: %v", class, err)
	}
	if !decision.Allowed || decision.Grant == nil {
		t.Fatalf("expected an ALLOW grant for %s, got %+v", class, decision)
	}
	return decision.Grant
}

// setBlocker installs a blocking boundary through the governed API.
func (f *fixture) setBlocker(t *testing.T, bound goalguard.BlockingBoundary) goalguard.AllowedWorkSet {
	t.Helper()
	grant := f.mutationGrant(t, "act-blocker-"+bound.BlockerID, goalguard.MutationBlockingBoundary)
	allowed, err := f.guard.SetBlockingBoundary(ctx(), grant, bound)
	if err != nil {
		t.Fatalf("set blocking boundary: %v", err)
	}
	return allowed
}

func requireState(t *testing.T, f *fixture, workID string, want WorkState) {
	t.Helper()
	work, err := f.loop.CurrentWork(ctx(), workID)
	if err != nil {
		t.Fatalf("current work: %v", err)
	}
	if work.State != want {
		t.Fatalf("work %s state = %s, want %s (reason: %s)", workID, work.State, want, work.StateReason)
	}
}
