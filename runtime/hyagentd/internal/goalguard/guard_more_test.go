package goalguard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Scenario 8: restart/reopen restores goal identity, revision and guard state.
func TestScenario08RestartRestoresState(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	g, err := Open(ctx, dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	// Drive the guard into FROZEN_REPLAN_REQUIRED through its internal drift transition, so the test
	// exercises a real state change instead of calling an unrestricted writer.
	if _, err := g.Admit(ctx, AdmissionRequest{ActionID: "act-drift-8", GoalID: "goal-local-pipeline",
		ExpectedRevision: 1, ActionClass: "unrelated.refactor", MutatesWorkspace: true}); err != nil {
		t.Fatalf("drift admit: %v", err)
	}
	before, err := g.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("current before: %v", err)
	}
	if err := g.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	g2, err := Open(ctx, dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer g2.Close()
	after, err := g2.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("current after restart: %v", err)
	}
	if after.GoalID != before.GoalID || after.Revision != before.Revision {
		t.Fatalf("goal identity/revision lost: %+v -> %+v", before, after)
	}
	if after.GuardState != GuardFrozenReplanRequired {
		t.Fatalf("guard state lost across restart: %q", after.GuardState)
	}
	history, err := g2.History(ctx)
	if err != nil || len(history) != 1 {
		t.Fatalf("history after restart: %v %+v", err, history)
	}
}

// Scenario 9: a proposal is not an authorization — admission never executes, and execution never
// happens without admission.
func TestScenario09ProposalIsNotAuthorization(t *testing.T) {
	g, dir := newGuard(t)
	ctx := context.Background()
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	req := goalReq("act-direct", 1, "pipeline.cache")
	decision, err := g.Admit(ctx, req)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if decision.Outcome != Allow {
		t.Fatalf("expected ADMIT for the in-scope request, got %s", decision.Outcome)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "cache.txt")); !os.IsNotExist(statErr) {
		t.Fatal("admission alone must not execute anything")
	}
	blocked := AdmissionRequest{ActionID: "act-blocked", GoalID: "goal-local-pipeline", ExpectedRevision: 1,
		ActionClass: "unrelated.refactor", MutatesWorkspace: true}
	applied := false
	if _, err := g.Execute(ctx, blocked, func() error { applied = true; return nil }); !errors.Is(err, ErrNotAdmitted) {
		t.Fatalf("expected ErrNotAdmitted, got %v", err)
	}
	if applied {
		t.Fatal("execution happened without admission")
	}
}

// Scenario 10: stale/wrong goal revision is refused (no side effect) and forces re-admission.
func TestScenario10StaleRevisionRefused(t *testing.T) {
	g, _ := newGuard(t)
	ctx := context.Background()
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	// a governed mutation without an admission authority is refused with zero side effect
	if _, err := g.ReviseGoal(ctx, nil, baseContract()); !errors.Is(err, ErrAdmissionRequired) {
		t.Fatalf("expected ErrAdmissionRequired without a grant, got %v", err)
	}
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("current: %v", err)
	}
	if current.Revision != 1 {
		t.Fatalf("stale revise mutated the goal: %+v", current)
	}
	stale := goalReq("act-stale", 99, "pipeline.cache")
	decision, err := g.Admit(ctx, stale)
	if err != nil {
		t.Fatalf("admit stale: %v", err)
	}
	if decision.Outcome != RequireFactRefresh {
		t.Fatalf("expected REQUIRE_FACT_REFRESH for a stale revision, got %s", decision.Outcome)
	}
}

// Scenario 11: missing/malformed provenance fails closed with no persisted state.
func TestScenario11MissingProvenanceFailsClosed(t *testing.T) {
	g, _ := newGuard(t)
	ctx := context.Background()
	err := g.store.ResolveCurrentFact(ctx, KindGoalRevision, "goal-nope", g.Scope(), factstore.Fact{
		ID: "goal:goal-nope:rev:1", Type: KindGoalRevision, Subject: "goal-nope", Scope: g.Scope(),
		Payload: []byte(`{"goal_id":"goal-nope"}`),
	}, nil)
	if !errors.Is(err, factstore.ErrMissingProvenance) {
		t.Fatalf("expected ErrMissingProvenance, got %v", err)
	}
	if _, err := g.store.CurrentFact(ctx, KindGoalRevision, "goal-nope", g.Scope()); err == nil {
		t.Fatal("a fact without provenance became current")
	}
}

// Scenario 12: the accepted #87 factstore schema is reused unchanged (no new migration).
func TestScenario12SchemaUnchanged(t *testing.T) {
	g, _ := newGuard(t)
	ctx := context.Background()
	version, err := g.store.SchemaVersion(ctx)
	if err != nil {
		t.Fatalf("schema version: %v", err)
	}
	if version != 11 {
		t.Fatalf("expected accepted Factstore V11 schema, got %d", version)
	}
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	after, err := g.store.SchemaVersion(ctx)
	if err != nil || after != 11 {
		t.Fatalf("goal guard changed the schema version: %d %v", after, err)
	}
}

// Blocking boundary shrinks the allowed work set without freezing unrelated work
// (Detailed Design V2 §7; TPR-GOAL-008).
func TestBlockingBoundaryShrinksWithoutGlobalFreeze(t *testing.T) {
	g, _ := newGuard(t)
	ctx := context.Background()
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	allowed, err := g.SetBlockingBoundary(ctx,
		mutationGrant(t, g, "act-blocker", MutationBlockingBoundary), BlockingBoundary{
			BlockerID: "blk-cache-store", BlockerType: "infrastructure",
			BlockedOutcome:             "pipeline setup time reduced by 50%",
			AffectedWork:               []string{"pipeline.migration"},
			StillAllowedWork:           []string{"pipeline.cache"},
			ForbiddenExpansion:         []string{"pipeline.migration"},
			SafetyAuthorityConsequence: "none", Freshness: "fresh",
			RecoveryCondition: "cache store reachable again",
		})
	if err != nil {
		t.Fatalf("set blocking boundary: %v", err)
	}
	if len(allowed.AllowedWork) != 1 || allowed.AllowedWork[0] != "pipeline.cache" {
		t.Fatalf("allowed work set not derived: %+v", allowed)
	}
	// unrelated, in-scope work keeps being admitted
	decision, err := g.Admit(ctx, goalReq("act-cache", 1, "pipeline.cache"))
	if err != nil {
		t.Fatalf("admit unrelated work: %v", err)
	}
	if decision.Outcome != Allow {
		t.Fatalf("blocker froze unrelated work: %+v", decision)
	}
	// forbidden expansion is drift and fails closed
	expansion, err := g.Admit(ctx, goalReq("act-migration", 1, "pipeline.migration"))
	if err != nil {
		t.Fatalf("admit forbidden expansion: %v", err)
	}
	if expansion.Outcome != RequireReplan {
		t.Fatalf("expected REQUIRE_REPLAN for forbidden expansion, got %s", expansion.Outcome)
	}
	state, err := g.GuardState(ctx)
	if err != nil {
		t.Fatalf("guard state: %v", err)
	}
	if state != GuardFrozenReplanRequired {
		t.Fatalf("expected freeze after drift, got %q", state)
	}
	_ = time.Now()
}
