package goalguard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func newGuard(t *testing.T) (*Guard, string) {
	t.Helper()
	dir := t.TempDir()
	g, err := Open(context.Background(), dir)
	if err != nil {
		t.Fatalf("open guard: %v", err)
	}
	t.Cleanup(func() { _ = g.Close() })
	return g, dir
}

func baseContract() GoalContract {
	return GoalContract{
		Why:              "reduce local pipeline setup cost",
		StateChange:      "manual pipeline -> cached local pipeline",
		ExpectedOutcome:  "pipeline setup time reduced by 50%",
		Scope:            []string{"pipeline.config", "pipeline.cache"},
		OutOfScope:       []string{"pipeline.migration", "auth.rewrite"},
		Invariants:       []string{"public-api-stable"},
		RequiredEvidence: []string{"ev.setup-time"},
		Acceptance:       []string{"setup time measured twice"},
		StopConditions:   []string{"no measurable reduction"},
		BlockingBoundary: "cache store unavailable",
		HumanDecisions:   []string{"store replacement"},
	}
}

func goalReq(action string, revision int64, class string) AdmissionRequest {
	return AdmissionRequest{ActionID: action, GoalID: "goal-local-pipeline", ExpectedRevision: revision,
		ServesOutcome: "pipeline setup time reduced by 50%", ActionClass: class,
		AdvancesEvidence: []string{"ev.setup-time"}, MutatesWorkspace: true}
}

// mutationGrant mints an admission authority for one governed mutation by submitting a declared
// mutation intent through Admit. Tests must not be able to shortcut this: a Grant can only be produced
// by an ALLOW decision.
func mutationGrant(t *testing.T, g *Guard, action, class string) *Grant {
	t.Helper()
	ctx := context.Background()
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("current goal: %v", err)
	}
	req := AdmissionRequest{ActionID: action, GoalID: current.GoalID, ExpectedRevision: current.Revision,
		MutationClass: class, MutatesWorkspace: true}
	decision, err := g.Admit(ctx, req)
	if err != nil {
		t.Fatalf("admit mutation intent: %v", err)
	}
	if decision.Outcome != Allow || decision.Grant == nil {
		t.Fatalf("expected an ALLOW grant for %s, got outcome=%s grant=%v", class, decision.Outcome, decision.Grant)
	}
	return decision.Grant
}

// Scenario 1: create Goal rev1 -> current rev1.
func TestScenario01CreateGoalRevisionOneIsCurrent(t *testing.T) {
	g, _ := newGuard(t)
	created, err := g.BootstrapGoal(context.Background(), "goal-local-pipeline", baseContract())
	if err != nil {
		t.Fatalf("create goal: %v", err)
	}
	if created.Revision != 1 || created.GoalID != "goal-local-pipeline" {
		t.Fatalf("unexpected current goal: %+v", created)
	}
	if created.GuardState != GuardActive {
		t.Fatalf("expected ACTIVE guard state, got %q", created.GuardState)
	}
}

// Scenario 2: accepted revision rev2 keeps rev1 readable.
func TestScenario02ReviseKeepsHistory(t *testing.T) {
	g, _ := newGuard(t)
	if _, err := g.BootstrapGoal(context.Background(), "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	next := baseContract()
	next.Acceptance = []string{"setup time measured twice", "cache hit ratio recorded"}
	revised, err := g.ReviseGoal(context.Background(),
		mutationGrant(t, g, "act-rev2", MutationGoalRevision), next)
	if err != nil {
		t.Fatalf("revise: %v", err)
	}
	if revised.Revision != 2 {
		t.Fatalf("expected revision 2, got %d", revised.Revision)
	}
	history, err := g.History(context.Background())
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history) != 2 || history[0].Revision != 2 || history[1].Revision != 1 {
		t.Fatalf("history not preserved: %+v", history)
	}
	if len(history[1].Contract.Acceptance) != 1 {
		t.Fatalf("revision 1 contract was mutated: %+v", history[1].Contract.Acceptance)
	}
}

// Scenario 3: allowed bounded action is admitted.
func TestScenario03AllowedActionAdmitted(t *testing.T) {
	g, dir := newGuard(t)
	if _, err := g.BootstrapGoal(context.Background(), "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	applied := false
	decision, err := g.Execute(context.Background(), goalReq("act-allowed", 1, "pipeline.cache"), func() error {
		applied = true
		return os.WriteFile(filepath.Join(dir, "cache.txt"), []byte("ok"), 0o600)
	})
	if err != nil {
		t.Fatalf("execute admitted action: %v", err)
	}
	if decision.Outcome != Allow || !decision.Allowed {
		t.Fatalf("expected ADMIT, got %+v", decision)
	}
	if !applied {
		t.Fatal("admitted action was not applied")
	}
}

// Scenario 4: action outside the allowed work set is blocked.
func TestScenario04OutsideAllowedWorkSetBlocked(t *testing.T) {
	g, dir := newGuard(t)
	if _, err := g.BootstrapGoal(context.Background(), "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := g.SetAllowedWorkSet(context.Background(),
		mutationGrant(t, g, "act-set-allowed", MutationAllowedWorkSet), AllowedWorkSet{
			AllowedWork:   []string{"pipeline.cache"},
			ForbiddenWork: []string{"docs.write"},
		}); err != nil {
		t.Fatalf("set allowed work set: %v", err)
	}
	req := goalReq("act-docs", 1, "docs.write")
	req.ServesOutcome = "documentation refresh"
	applied := false
	decision, err := g.Execute(context.Background(), req, func() error {
		applied = true
		return os.WriteFile(filepath.Join(dir, "docs.md"), []byte("x"), 0o600)
	})
	if !errors.Is(err, ErrNotAdmitted) {
		t.Fatalf("expected ErrNotAdmitted, got %v", err)
	}
	if decision.Outcome != Block || decision.Allowed {
		t.Fatalf("expected BLOCK, got %+v", decision)
	}
	if applied {
		t.Fatal("blocked action produced a side effect")
	}
	if _, statErr := os.Stat(filepath.Join(dir, "docs.md")); !os.IsNotExist(statErr) {
		t.Fatal("blocked action wrote a file")
	}
}

// Scenario 5: a drift action fails closed with evidence and no side effect.
func TestScenario05DriftFailsClosed(t *testing.T) {
	g, dir := newGuard(t)
	if _, err := g.BootstrapGoal(context.Background(), "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	rogue := AdmissionRequest{ActionID: "act-rogue", GoalID: "goal-local-pipeline", ExpectedRevision: 1,
		ActionClass: "unrelated.refactor", MutatesWorkspace: true}
	applied := false
	decision, err := g.Execute(context.Background(), rogue, func() error {
		applied = true
		return os.WriteFile(filepath.Join(dir, "rogue.txt"), []byte("x"), 0o600)
	})
	if !errors.Is(err, ErrNotAdmitted) {
		t.Fatalf("expected ErrNotAdmitted, got %v", err)
	}
	if decision.Outcome != RequireReplan {
		t.Fatalf("expected REQUIRE_REPLAN, got %+v", decision)
	}
	if applied {
		t.Fatal("drift action produced a side effect")
	}
	if _, statErr := os.Stat(filepath.Join(dir, "rogue.txt")); !os.IsNotExist(statErr) {
		t.Fatal("drift action wrote a file")
	}
	// reviewable evidence exists (read through the current projection: the assessment fact identity is
	// unique per write, so it must not be probed by a fixed id)
	if _, err := g.store.CurrentFact(context.Background(), KindDriftAssessment, "goal-local-pipeline", g.scope); err != nil {
		t.Fatalf("drift assessment evidence missing: %v", err)
	}
}

// Scenario 6: drift does not mutate the current goal.
func TestScenario06DriftDoesNotMutateGoal(t *testing.T) {
	g, _ := newGuard(t)
	if _, err := g.BootstrapGoal(context.Background(), "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	before, err := g.CurrentGoal(context.Background())
	if err != nil {
		t.Fatalf("current before: %v", err)
	}
	rogue := AdmissionRequest{ActionID: "act-rogue2", GoalID: "goal-local-pipeline", ExpectedRevision: 1,
		ActionClass: "unrelated.refactor", MutatesWorkspace: true}
	if _, err := g.Admit(context.Background(), rogue); err != nil {
		t.Fatalf("admit: %v", err)
	}
	after, err := g.CurrentGoal(context.Background())
	if err != nil {
		t.Fatalf("current after: %v", err)
	}
	if before.Revision != after.Revision || before.FactID != after.FactID {
		t.Fatalf("goal pointer changed: %+v -> %+v", before, after)
	}
	if after.Contract.ExpectedOutcome != before.Contract.ExpectedOutcome {
		t.Fatal("goal contract changed after drift")
	}
}

// Scenario 7: drift freezes the guard into FROZEN_REPLAN_REQUIRED and blocks further mutation.
func TestScenario07DriftFreezesAndRequiresReplan(t *testing.T) {
	g, _ := newGuard(t)
	if _, err := g.BootstrapGoal(context.Background(), "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	rogue := AdmissionRequest{ActionID: "act-rogue3", GoalID: "goal-local-pipeline", ExpectedRevision: 1,
		ActionClass: "unrelated.refactor", MutatesWorkspace: true}
	if _, err := g.Admit(context.Background(), rogue); err != nil {
		t.Fatalf("admit: %v", err)
	}
	state, err := g.GuardState(context.Background())
	if err != nil {
		t.Fatalf("guard state: %v", err)
	}
	if state != GuardFrozenReplanRequired {
		t.Fatalf("expected FROZEN_REPLAN_REQUIRED, got %q", state)
	}
	later := goalReq("act-later", 1, "pipeline.cache")
	decision, err := g.Admit(context.Background(), later)
	if err != nil {
		t.Fatalf("admit after freeze: %v", err)
	}
	if decision.Allowed {
		t.Fatalf("mutating action admitted while frozen: %+v", decision)
	}
	if decision.Outcome != RequireReplan {
		t.Fatalf("expected REQUIRE_REPLAN while frozen, got %s", decision.Outcome)
	}
}
