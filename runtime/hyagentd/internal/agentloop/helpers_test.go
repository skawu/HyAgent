package agentloop

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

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
	// overrides replaces a declared tool with another implementation of the same tool id before the loop
	// opens, so a test can exercise different execution semantics under an existing declaration.
	overrides map[string]Tool
	loop      *Loop
}

// override replaces one declared tool for this fixture.
func (f *fixture) override(toolID string, tool Tool) {
	if f.overrides == nil {
		f.overrides = map[string]Tool{}
	}
	f.overrides[toolID] = tool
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
		return attested(ToolOutcome{ExitStatus: 0, Assertion: "default", AssertionSatisfied: true,
			ResolvedExecutable: s.spec.ToolID, Transport: "local"})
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

// attested marks a fixture outcome as produced by an in-process fixture tool: the resolution and the process
// invocation are real events of this test process, and they are attested explicitly so that classifyResult
// can never be satisfied by an unverified self-report. It never repairs a negative outcome: an unresolved,
// unstarted, failed or assertion-failing outcome keeps its own attestation.
func attested(outcome ToolOutcome) ToolOutcome {
	if outcome.Resolution == "" {
		outcome.Resolution = ResolutionResolved
	}
	if outcome.Resolution == ResolutionResolved {
		outcome.Started = true
		if outcome.ResolvedExecutable == "" {
			outcome.ResolvedExecutable = "in-process fixture tool"
		}
	}
	if outcome.Transport == "" {
		outcome.Transport = "in-process"
	}
	return outcome
}

// observeEffect runs a real read-only observation through the loop and returns the durable Result of that
// executed observation. EffectObserved must be the outcome of an observation that actually ran (#88 R2-P0-1),
// so tests obtain it the same way production code would.
func (f *fixture) observeEffect(t *testing.T, workID, actionID string) Result {
	t.Helper()
	observationWork := f.registerWork(t, Work{
		WorkID: workID, Title: "observe the effect state", WorkClass: "work.pipeline",
		ActionClass: "work.pipeline", ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{testEvidence}})
	f.diagnostics.Push(attested(ToolOutcome{ExitStatus: 0, Assertion: "the effect state was inspected",
		AssertionSatisfied: true}))
	f.provider.Script(observationWork.WorkID, mutation(actionID, "diag.read"), finalTurn("observed"))
	if _, err := f.loop.RunWork(ctx(), observationWork.WorkID, Budget{}); err != nil {
		t.Fatalf("run observation: %v", err)
	}
	_, invocation := firstInvocation(t, f, observationWork.WorkID)
	result, err := f.loop.CurrentResult(ctx(), invocation.ResultID)
	if err != nil {
		t.Fatalf("observation result: %v", err)
	}
	return result
}

// strongestReconciliation builds the best-formed reconciliation the loop can be given today: a real executed
// observation, an action-scoped attributable decision, and a named gate. It is expected to be *refused*,
// because no accepted authority for uncertain-effect reconciliation exists (#88 R2-P0-1).
func (f *fixture) strongestReconciliation(t *testing.T, invocation ToolInvocation, observation Result,
	outcome ReconciliationEffect, gateName string) ReconciliationRequest {
	t.Helper()
	current, err := f.guard.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("current goal: %v", err)
	}
	request := ReconciliationRequest{
		Decision: ReconciliationDecision{
			DecisionID:     "decision-" + invocation.InvocationID,
			Gate:           gateName,
			Outcome:        outcome,
			GoalID:         current.GoalID,
			GoalRevision:   current.Revision,
			WorkID:         invocation.WorkID,
			ExecutionID:    invocation.ExecutionID,
			InvocationID:   invocation.InvocationID,
			ActionIdentity: invocation.ActionIdentity,
			DecidedBy:      "operator:local-executor",
			Reason:         "verified out of band and recorded for audit",
		},
		Observation: ReconciliationObservation{
			ObservationID: "observation-" + invocation.InvocationID,
			ResultID:      observation.ResultID,
			Observed:      outcome,
		},
	}
	if outcome == ReconciliationObservedApplied {
		request.Decision.AppliedEffect = "the action's effect was applied and has been reconciled"
	}
	return request
}

// acceptRequirement records an acceptance for one requirement through the *accepted* Requirement Realization
// authority path: requirement -> mechanism -> evidence requirement -> produced evidence -> validation
// (run through the loop's own narrow interface) -> verified authority reference -> authoritative acceptance.
// It is the only trusted decision path the loop consults for an authorized no-op completion (#88 R2-P0-1).
func (f *fixture) acceptRequirement(t *testing.T, requirementID string) ValidationOutcome {
	t.Helper()
	if _, err := f.real.ReviseRequirement(ctx(), realization.RequirementRevision{
		RequirementID: requirementID, Title: "pipeline automation",
		Statement: "pipeline setup is automated",
		Source: realization.RequirementSource{Document: "docs/product/hyagent-product-requirements-v4.md",
			Section: "TPR-GOAL-006"}}); err != nil {
		t.Fatalf("revise requirement: %v", err)
	}
	mechanism, err := f.real.AttachMechanism(ctx(), realization.Mechanism{
		MechanismID: "mech." + requirementID, Type: realization.MechanismDeterministicEnforcement,
		ImplementationRef: "runtime/hyagentd/internal/agentloop", RequirementID: requirementID})
	if err != nil {
		t.Fatalf("attach mechanism: %v", err)
	}
	evidenceRequirement, err := f.real.DefineEvidenceRequirement(ctx(), realization.EvidenceRequirement{
		EvidenceRequirementID: "er." + requirementID, RequirementID: requirementID,
		MechanismID: mechanism.MechanismID, ProvesWhat: "the requirement is already realized",
		Target:             "runtime/hyagentd module",
		SemanticAcceptance: "the accepted realization artifact is observable",
		FreshnessSeconds:   365 * 24 * 3600,
		RequiredProvenance: []string{"contract", "kind", "source", "requirement_id", "revision",
			"mechanism_id", "evidence_requirement_id"},
		Binding: realization.TransportBinding{Transport: realization.TransportLocal}})
	if err != nil {
		t.Fatalf("define evidence requirement: %v", err)
	}
	produced, err := f.real.RecordProducedEvidence(ctx(), realization.ProducedEvidence{
		ProducedEvidenceID:    "ev." + requirementID,
		EvidenceRequirementID: evidenceRequirement.EvidenceRequirementID, RequirementID: requirementID,
		MechanismID: mechanism.MechanismID, Source: "the loop's local validation of the accepted artifact",
		ExitStatus: 0, ObservedResult: string(realization.ValidationPass), Transport: realization.TransportLocal,
		ExecutedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("record produced evidence: %v", err)
	}
	// the validation runs through the loop's own narrow interface, not through a private back door
	validation, err := f.loop.RequestValidation(ctx(), ValidationRequest{
		ValidationID: "val." + requirementID, RequirementID: requirementID,
		MechanismID: mechanism.MechanismID, EvidenceRequirementID: evidenceRequirement.EvidenceRequirementID,
		Rule: realization.RuleAllEvidenceObservedPass, EvidenceRefs: []string{produced.ProducedEvidenceID}})
	if err != nil {
		t.Fatalf("run validation: %v", err)
	}
	if !validation.Passed {
		t.Fatalf("the local validation must pass: %+v", validation)
	}
	// the authority reference must be verified by the accepted git-commit verifier
	evidence, err := f.real.VerifyAuthority(ctx(), realization.ExternalObservation{
		AuthorityEvidenceID: "ae." + requirementID, Type: realization.ReferenceMergedPullRequest,
		Locator: "https://github.com/skawu/HyAgent/pull/124", Subject: "HyAgent integration of the requirement",
		ObservedIdentity: "cdce77b84515e12f6c2ed1282d68dded99c127ff",
		Observation:      "merged change observed in the local repository", Source: "git"})
	if err != nil {
		t.Fatalf("verify authority: %v", err)
	}
	if evidence.State != realization.VerificationVerified {
		t.Fatalf("authority was not verified: %+v", evidence)
	}
	reference, err := f.real.RegisterAuthorityReference(ctx(), realization.AuthorityReference{
		AuthorityReferenceID: "ref." + requirementID, AuthorityEvidenceID: evidence.AuthorityEvidenceID})
	if err != nil {
		t.Fatalf("register authority reference: %v", err)
	}
	if _, err := f.real.RecordAcceptance(ctx(), realization.AcceptanceInput{
		AcceptanceID: "acc." + requirementID, Authority: realization.AuthorityOwnerEngineering,
		AuthorityReferenceID: reference.AuthorityReferenceID, RequirementID: requirementID,
		ValidationRefs: []string{validation.ValidationID}, Result: realization.AcceptanceAccepted,
		Actor: "owner"}); err != nil {
		t.Fatalf("record acceptance: %v", err)
	}
	return validation
}

// newFixture builds a fixture and lets the caller replace the declared tools before the loop opens, so a
// test can exercise a tool with different execution semantics under the same tool id.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	return newFixtureWithTools(t, nil)
}

func newFixtureWithTools(t *testing.T, customize func(f *fixture)) *fixture {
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
	// The realization registry uses the accepted git-commit authority verifier, whose root must be a real
	// checkout: the factstore still lives in the temporary workspace, only the *verification* root points at
	// the repository, so a test exercises the accepted authority path without writing to the real workspace.
	real, err := realization.OpenWithOptions(ctx(), dir, realization.Options{
		Verifiers: []realization.AuthorityVerifier{
			realization.GitCommitVerifier{Root: repositoryRoot(t)}}})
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
	if customize != nil {
		customize(f)
	}
	declared := []Tool{f.diagnostics, f.edit, f.shell, f.probe, f.lifecycleTool, f.dataTool}
	for i, tool := range declared {
		if replacement, ok := f.overrides[tool.Spec().ToolID]; ok {
			declared[i] = replacement
		}
	}
	tools, err := NewToolRegistry(declared...)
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

// registerWork registers one work under the current goal.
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

// repositoryRoot locates the checkout the tests run in (the accepted git-commit verifier needs a real
// repository to observe commits in). It never writes anything.
func repositoryRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("no git checkout found above %s", dir)
		}
		dir = parent
	}
}

// Tools are overridden by id through fixture.override, so no wrapper type is needed.
