package trialrun

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/trialtools"
)

const (
	trialGoalID   = "goal.mvs-trial"
	trialClass    = "work.trial"
	trialEvid     = "ev.trial"
	trialResource = "res.workspace"
	trialEvidence = "HRE-20261019-001-human-p0a-08-perf-budget-and-local-owner-actions.md"
)

func trialContract() goalguard.GoalContract {
	return goalguard.GoalContract{
		Why:              "prove the first executable slice end to end",
		StateChange:      "a confirmed plan is executed with durable evidence",
		ExpectedOutcome:  "one real goal is carried to acceptance",
		Scope:            []string{trialClass},
		OutOfScope:       []string{"unrelated.refactor"},
		Invariants:       []string{"no silent scope expansion"},
		RequiredEvidence: []string{trialEvid},
		Acceptance:       []string{"every step reports its own outcome"},
		StopConditions:   []string{"STOP_IF_CANCELLED"},
		BlockingBoundary: "blocked only when required evidence is unavailable",
		HumanDecisions:   []string{"scope change"},
	}
}

func toolsOn(t *testing.T, root string, allow ...string) []agentloop.Tool {
	t.Helper()
	set, err := trialtools.New(trialtools.Options{Root: root, Allowlist: allow})
	if err != nil {
		t.Fatalf("trialtools.New: %v", err)
	}
	return set.Tools()
}

// humanEvidence writes a locator file a responsibility claim can rest on. The locator must exist: an
// unverifiable reference cannot carry responsibility.
func humanEvidence(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), trialEvidence)
	if err := os.WriteFile(path, []byte("# Human decision evidence\n"), 0o600); err != nil {
		t.Fatalf("write evidence locator: %v", err)
	}
	return path
}

func trialOwnership(locator string) *Ownership {
	return &Ownership{
		ResourceID:       trialResource,
		ResourceKind:     "workspace",
		DisplayName:      "trial workspace",
		EvidenceID:       "ev.ownership.workspace",
		HumanEvidenceID:  "HRE-20261019-001",
		HumanEvidenceRef: locator,
		Basis:            "the Human owns the data and the authority of this workspace",
		Party:            responsibility.PartyUser,
		PartyRef:         "human:local-owner",
	}
}

func trialPlan() Plan {
	return Plan{GoalID: trialGoalID, Contract: trialContract(), Steps: []Step{
		{
			WorkID: "w.write", Title: "write the trial result", ToolID: trialtools.ToolWriteFile,
			ActionID: "act.write", ActionClass: trialClass, MutatesWorkspace: true,
			TargetResourceID: trialResource, ProducesEvidence: trialEvid,
			Args: map[string]string{"path": "output.txt", "content": "after"},
		},
		{
			WorkID: "w.read", Title: "read the trial result back", ToolID: trialtools.ToolReadFile,
			ActionID: "act.read", ActionClass: trialClass,
			TargetResourceID: trialResource, ProducesEvidence: trialEvid,
			Args: map[string]string{"path": "output.txt"},
		},
	}}
}

func TestValidateRejectsAPlanThatCannotBeExecutedHonestly(t *testing.T) {
	cases := map[string]Plan{
		"no goal":            {Steps: []Step{{WorkID: "w", ToolID: trialtools.ToolReadFile, ActionID: "a", ActionClass: trialClass}}},
		"no steps":           {GoalID: trialGoalID},
		"no tool":            {GoalID: trialGoalID, Steps: []Step{{WorkID: "w", ActionID: "a", ActionClass: trialClass}}},
		"no action":          {GoalID: trialGoalID, Steps: []Step{{WorkID: "w", ToolID: trialtools.ToolReadFile, ActionClass: trialClass}}},
		"no action class":    {GoalID: trialGoalID, Steps: []Step{{WorkID: "w", ToolID: trialtools.ToolReadFile, ActionID: "a"}}},
		"duplicate work id":  {GoalID: trialGoalID, Steps: []Step{{WorkID: "w", ToolID: trialtools.ToolReadFile, ActionID: "a", ActionClass: trialClass}, {WorkID: "w", ToolID: trialtools.ToolReadFile, ActionID: "b", ActionClass: trialClass}}},
		"out of scope class": {GoalID: trialGoalID, Contract: trialContract(), Steps: []Step{{WorkID: "w", ToolID: trialtools.ToolReadFile, ActionID: "a", ActionClass: "work.unrelated"}}},
	}
	for name, plan := range cases {
		if err := plan.Validate(); err == nil {
			t.Fatalf("%s: the plan must be refused", name)
		}
	}
}

func TestOwnershipValidationRefusesAnUnverifiableClaim(t *testing.T) {
	base := trialOwnership(humanEvidence(t))
	if err := base.Validate(); err != nil {
		t.Fatalf("a well-formed ownership must validate: %v", err)
	}
	cases := map[string]func(o *Ownership){
		"no resource":   func(o *Ownership) { o.ResourceID = "" },
		"no evidence":   func(o *Ownership) { o.EvidenceID = "" },
		"no locator":    func(o *Ownership) { o.HumanEvidenceRef = "" },
		"no basis":      func(o *Ownership) { o.Basis = "" },
		"no party ref":  func(o *Ownership) { o.PartyRef = "" },
		"unknown party": func(o *Ownership) { o.Party = responsibility.ResponsibleParty("NOT_A_PARTY") },
	}
	for name, mutate := range cases {
		broken := *base
		mutate(&broken)
		if err := broken.Validate(); err == nil {
			t.Fatalf("%s: ownership must be refused", name)
		}
	}
}

func TestExecuteRefusesAnUndeclaredToolBeforeTouchingTheWorkspace(t *testing.T) {
	plan := Plan{GoalID: trialGoalID, Contract: trialContract(), Steps: []Step{{
		WorkID: "w.read", ToolID: "trial.does.not.exist", ActionID: "a", ActionClass: trialClass,
	}}}
	if _, err := Execute(context.Background(), t.TempDir(), plan, nil, toolsOn(t, t.TempDir())); err == nil {
		t.Fatal("an undeclared tool must be refused before the workspace is opened")
	}
}

func TestExecuteRunsAConfirmedPlanAndReportsEveryStep(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "input.txt"), []byte("before"), 0o600); err != nil {
		t.Fatalf("prepare input: %v", err)
	}
	results, err := Execute(context.Background(), root, trialPlan(), trialOwnership(humanEvidence(t)), toolsOn(t, root))
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected one result per step, got %d", len(results))
	}
	for _, result := range results {
		if !result.Completed() {
			t.Fatalf("step %q did not complete: outcome=%+v err=%v", result.Step.WorkID, result.Outcome, result.Err)
		}
		if result.Outcome.CompletionBasis == "" {
			t.Fatalf("step %q completed without an auditable basis: %+v", result.Step.WorkID, result.Outcome)
		}
	}
	content, err := os.ReadFile(filepath.Join(root, "output.txt"))
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(content) != "after" {
		t.Fatalf("the declared write did not land: %q", string(content))
	}
}

func TestExecuteWithoutOwnershipIsRefusedByTheResponsibilityGate(t *testing.T) {
	root := t.TempDir()
	results, err := Execute(context.Background(), root, trialPlan(), nil, toolsOn(t, root))
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	for _, result := range results {
		if result.Completed() {
			t.Fatalf("step %q must not complete without registered ownership: %+v", result.Step.WorkID, result.Outcome)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "output.txt")); !os.IsNotExist(err) {
		t.Fatal("a refused mutation must not have written anything")
	}
}

func TestExecuteReportsAFailingStepWithoutCallingItSuccess(t *testing.T) {
	root := t.TempDir()
	plan := trialPlan()
	plan.Steps = []Step{{
		WorkID: "w.missing", Title: "read a file that does not exist",
		ToolID: trialtools.ToolReadFile, ActionID: "act.missing", ActionClass: trialClass,
		TargetResourceID: trialResource,
		Args:             map[string]string{"path": "does-not-exist.txt"},
	}}
	results, err := Execute(context.Background(), root, plan, trialOwnership(humanEvidence(t)), toolsOn(t, root))
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected one result, got %d", len(results))
	}
	if results[0].Completed() {
		t.Fatalf("a step whose tool refused must never be reported as completed: %+v", results[0].Outcome)
	}
}

// TestPlanFileRoundTrip pins the file format the CLI reads: a plan written the way hyagentctl expects must
// parse back into the same declared steps, so a Human editing the JSON sees exactly what will run.
func TestPlanFileRoundTrip(t *testing.T) {
	document := `{
	  "goal_id": "goal.file",
	  "contract": {
	    "why": "round trip",
	    "state_change": "the file parses",
	    "expected_outcome": "the declared steps survive",
	    "scope": ["work.trial"],
	    "required_evidence": ["ev.trial"]
	  },
	  "steps": [
	    {"work_id": "w.write", "title": "write", "tool_id": "trial.fs.write", "action_id": "a",
	     "action_class": "work.trial", "target_resource_id": "res.workspace",
	     "mutates_workspace": true, "produces_evidence": "ev.trial",
	     "args": {"path": "out.txt", "content": "x"}}
	  ]
	}`
	var plan Plan
	if err := json.Unmarshal([]byte(document), &plan); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := plan.Validate(); err != nil {
		t.Fatalf("a plan file the CLI accepts must validate: %v", err)
	}
	if len(plan.Steps) != 1 {
		t.Fatalf("expected one step, got %d", len(plan.Steps))
	}
	step := plan.Steps[0]
	if step.WorkID != "w.write" || step.ToolID != trialtools.ToolWriteFile || !step.MutatesWorkspace {
		t.Fatalf("the declared step did not survive the round trip: %+v", step)
	}
	if step.Args["path"] != "out.txt" || step.Args["content"] != "x" {
		t.Fatalf("the declared arguments did not survive: %+v", step.Args)
	}
	if step.ProducesEvidence != "ev.trial" {
		t.Fatalf("the declared evidence did not survive: %q", step.ProducesEvidence)
	}
	if plan.Contract.ExpectedOutcome != "the declared steps survive" {
		t.Fatalf("the contract did not survive: %+v", plan.Contract)
	}
}
