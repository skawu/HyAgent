package goalguard

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

type guardSnapshot struct {
	revision     int64
	factID       string
	guardState   GuardState
	blocker      string
	allowedCount int
	forbidden    int
}

func snap(t *testing.T, g *Guard) guardSnapshot {
	t.Helper()
	ctx := context.Background()
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("snapshot current goal: %v", err)
	}
	s := guardSnapshot{revision: current.Revision, factID: current.FactID, guardState: current.GuardState}
	if bound, err := g.CurrentBlockingBoundary(ctx); err == nil && bound != nil {
		s.blocker = bound.BlockerID
	}
	if allowed, err := g.CurrentAllowedWorkSet(ctx); err == nil && allowed != nil {
		s.allowedCount = len(allowed.AllowedWork)
		s.forbidden = len(allowed.ForbiddenWork)
	}
	return s
}

func mustUnchanged(t *testing.T, g *Guard, before guardSnapshot, what string) {
	t.Helper()
	after := snap(t, g)
	if after != before {
		t.Fatalf("%s changed state: %+v -> %+v", what, before, after)
	}
}

// forgedGrant simulates the strongest thing an in-package actor could attempt: register an authority
// that was never produced by an ALLOW decision. Durable re-verification must reject it.
func forgedGrant(g *Guard, mutationClass, goalID string, revision int64, state GuardState, outcome AdmissionOutcome) *Grant {
	grant := &Grant{nonce: "forged-" + mutationClass + "-" + goalID, goalID: goalID, revision: revision,
		actionID: "forged", mutationClass: mutationClass, guardState: state, outcome: outcome,
		decisionFact: "goal:forged:admission"}
	if g.grants == nil {
		g.grants = map[string]*Grant{}
	}
	g.grants[grant.nonce] = grant
	return grant
}

func bootstrapped(t *testing.T) *Guard {
	t.Helper()
	g, _ := newGuard(t)
	if _, err := g.BootstrapGoal(context.Background(), "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	return g
}

// 1. Ordinary callers cannot obtain a writable store (no exported accessor, no exported field).
func TestBypass01NoWritableStoreAccessor(t *testing.T) {
	guardType := reflect.TypeOf(Guard{})
	for i := 0; i < guardType.NumField(); i++ {
		if guardType.Field(i).PkgPath == "" && guardType.Field(i).Type == reflect.TypeOf(&factstore.Store{}) {
			t.Fatalf("exported field exposes a writable store: %s", guardType.Field(i).Name)
		}
	}
	for i := 0; i < guardType.NumMethod(); i++ {
		m := guardType.Method(i)
		if m.Type.NumOut() == 0 {
			continue
		}
		if m.Type.Out(0) == reflect.TypeOf(&factstore.Store{}) {
			t.Fatalf("exported method %s returns a writable store", m.Name)
		}
	}
	if _, ok := guardType.MethodByName("Store"); ok {
		t.Fatal("Guard still exposes a Store() accessor")
	}
}

// 2. Without admission there is no way to revise the goal.
func TestBypass02ReviseWithoutAdmission(t *testing.T) {
	g := bootstrapped(t)
	before := snap(t, g)
	if _, err := g.ReviseGoal(context.Background(), nil, baseContract()); !errors.Is(err, ErrAdmissionRequired) {
		t.Fatalf("expected ErrAdmissionRequired, got %v", err)
	}
	mustUnchanged(t, g, before, "revise without grant")
}

// 3. An authority for action A cannot authorize action B (mutation class and recorded action id bind).
func TestBypass03GrantIsBoundToItsAction(t *testing.T) {
	g := bootstrapped(t)
	ctx := context.Background()
	before := snap(t, g)
	grant := mutationGrant(t, g, "act-a-revision", MutationGoalRevision)
	if _, err := g.SetBlockingBoundary(ctx, grant, BlockingBoundary{BlockerID: "blk-a"}); !errors.Is(err, ErrMutationClassMismatch) {
		t.Fatalf("expected ErrMutationClassMismatch when reusing a revision grant for a blocker, got %v", err)
	}
	mustUnchanged(t, g, before, "cross-class grant reuse")

	// a registered but never-issued authority is rejected by durable re-verification
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("current: %v", err)
	}
	forged := forgedGrant(g, MutationBlockingBoundary, current.GoalID, current.Revision, current.GuardState, Allow)
	if _, err := g.SetBlockingBoundary(ctx, forged, BlockingBoundary{BlockerID: "blk-forged"}); !errors.Is(err, ErrGrantInvalid) {
		t.Fatalf("expected ErrGrantInvalid for a fabricated authority, got %v", err)
	}
	mustUnchanged(t, g, before, "forged grant")
}

// 4. A grant issued for goal A cannot mutate goal B.
func TestBypass04GrantIsBoundToItsGoal(t *testing.T) {
	g := bootstrapped(t)
	ctx := context.Background()
	grant := mutationGrant(t, g, "act-goal-a", MutationGoalRevision)

	other, dir := newGuard(t)
	_ = dir
	if _, err := other.BootstrapGoal(ctx, "goal-other", baseContract()); err != nil {
		t.Fatalf("bootstrap other: %v", err)
	}
	before := snap(t, other)
	if _, err := other.ReviseGoal(ctx, grant, baseContract()); !errors.Is(err, ErrGrantInvalid) {
		t.Fatalf("expected ErrGrantInvalid for a foreign guard's authority, got %v", err)
	}
	mustUnchanged(t, other, before, "foreign grant")

	// even inside the owning guard, an authority whose recorded goal differs is stale
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("current: %v", err)
	}
	mismatched := forgedGrant(g, MutationGoalRevision, "goal-not-current", current.Revision, current.GuardState, Allow)
	beforeA := snap(t, g)
	if _, err := g.ReviseGoal(ctx, mismatched, baseContract()); !errors.Is(err, ErrStaleAuthority) &&
		!errors.Is(err, ErrGrantInvalid) {
		t.Fatalf("expected a fail-closed rejection for a wrong-goal authority, got %v", err)
	}
	mustUnchanged(t, g, beforeA, "wrong-goal grant")
}

// 5. A rev1 authority cannot mutate once the current revision is rev2.
func TestBypass05StaleRevisionAuthority(t *testing.T) {
	g := bootstrapped(t)
	ctx := context.Background()
	spare := mutationGrant(t, g, "act-spare", MutationGoalRevision)
	applied := mutationGrant(t, g, "act-rev2", MutationGoalRevision)
	if _, err := g.ReviseGoal(ctx, applied, baseContract()); err != nil {
		t.Fatalf("legitimate revision: %v", err)
	}
	current, err := g.CurrentGoal(ctx)
	if err != nil || current.Revision != 2 {
		t.Fatalf("expected revision 2, got %+v (%v)", current, err)
	}
	before := snap(t, g)
	if _, err := g.ReviseGoal(ctx, spare, baseContract()); !errors.Is(err, ErrStaleAuthority) {
		t.Fatalf("expected ErrStaleAuthority for a revision-1 authority, got %v", err)
	}
	mustUnchanged(t, g, before, "stale revision authority")
}

// 6. Non-ALLOW outcomes never produce mutation capability.
func TestBypass06NonAllowOutcomesProduceNoAuthority(t *testing.T) {
	g := bootstrapped(t)
	ctx := context.Background()
	blocked := AdmissionRequest{ActionID: "act-block", GoalID: "goal-local-pipeline", ExpectedRevision: 1,
		MutationClass: MutationBlockingBoundary, ActionClass: "docs.write", ServesOutcome: "x"}
	if err := g.SetAllowedWorkSet(ctx, mutationGrant(t, g, "act-set-allowed-6", MutationAllowedWorkSet),
		AllowedWorkSet{ForbiddenWork: []string{"docs.write"}}); err != nil {
		t.Fatalf("set allowed work set: %v", err)
	}
	for _, req := range []AdmissionRequest{
		blocked,
		{ActionID: "act-defer", GoalID: "goal-local-pipeline", ExpectedRevision: 1,
			ActionClass: "outside.class", ServesOutcome: "other"},
		{ActionID: "act-replan", GoalID: "goal-local-pipeline", ExpectedRevision: 1,
			ActionClass: "unrelated.refactor", MutatesWorkspace: true},
	} {
		decision, err := g.Admit(ctx, req)
		if err != nil {
			t.Fatalf("admit %s: %v", req.ActionID, err)
		}
		if decision.Outcome == Allow {
			t.Fatalf("unexpected ALLOW for %+v", req)
		}
		if decision.Grant != nil {
			t.Fatalf("outcome %s produced a mutation authority", decision.Outcome)
		}
	}
	// positive control on a fresh guard (the guard above is frozen by the drift request):
	// only the ALLOW outcome of a declared mutation intent yields an authority.
	fresh := bootstrapped(t)
	decision, err := fresh.Admit(ctx, AdmissionRequest{ActionID: "act-grant-6", GoalID: "goal-local-pipeline",
		ExpectedRevision: 1, MutationClass: MutationGuardState})
	if err != nil {
		t.Fatalf("admit mutation intent: %v", err)
	}
	if decision.Outcome != Allow || decision.Grant == nil || decision.Grant.Outcome() != Allow {
		t.Fatalf("ALLOW must produce authority, got %+v", decision)
	}
}

// 7. An authority whose guard state no longer matches is refused.
func TestBypass07GuardStateMismatchRefused(t *testing.T) {
	g := bootstrapped(t)
	ctx := context.Background()
	grant := mutationGrant(t, g, "act-guard-state", MutationGuardState)
	if _, err := g.Admit(ctx, AdmissionRequest{ActionID: "act-drift-7", GoalID: "goal-local-pipeline",
		ExpectedRevision: 1, ActionClass: "unrelated.refactor", MutatesWorkspace: true}); err != nil {
		t.Fatalf("drift: %v", err)
	}
	if state, err := g.GuardState(ctx); err != nil || state != GuardFrozenReplanRequired {
		t.Fatalf("expected frozen state, got %q (%v)", state, err)
	}
	before := snap(t, g)
	if _, err := g.MutateGuardState(ctx, grant, GuardActive, []string{"resume"}); !errors.Is(err, ErrStaleAuthority) {
		t.Fatalf("expected ErrStaleAuthority for a stale guard-state authority, got %v", err)
	}
	mustUnchanged(t, g, before, "guard-state mismatch")
}

// 8. Without an authority the blocking boundary cannot be changed.
func TestBypass08BlockerRequiresAuthority(t *testing.T) {
	g := bootstrapped(t)
	before := snap(t, g)
	if _, err := g.SetBlockingBoundary(context.Background(), nil, BlockingBoundary{BlockerID: "blk-nil"}); !errors.Is(err, ErrAdmissionRequired) {
		t.Fatalf("expected ErrAdmissionRequired, got %v", err)
	}
	mustUnchanged(t, g, before, "blocker without authority")
}

// 9. Without an authority the allowed work set cannot be changed.
func TestBypass09AllowedWorkSetRequiresAuthority(t *testing.T) {
	g := bootstrapped(t)
	before := snap(t, g)
	err := g.SetAllowedWorkSet(context.Background(), nil, AllowedWorkSet{AllowedWork: []string{"anything"}})
	if !errors.Is(err, ErrAdmissionRequired) {
		t.Fatalf("expected ErrAdmissionRequired, got %v", err)
	}
	mustUnchanged(t, g, before, "allowed work set without authority")
}

// 10. The internal drift transition still freezes the guard (it is internal, not a caller-facing writer).
func TestBypass10InternalDriftFreezeStillWorks(t *testing.T) {
	g := bootstrapped(t)
	ctx := context.Background()
	decision, err := g.Admit(ctx, AdmissionRequest{ActionID: "act-drift-10", GoalID: "goal-local-pipeline",
		ExpectedRevision: 1, ActionClass: "unrelated.refactor", MutatesWorkspace: true})
	if err != nil {
		t.Fatalf("drift admit: %v", err)
	}
	if decision.Outcome != RequireReplan {
		t.Fatalf("expected REQUIRE_REPLAN, got %s", decision.Outcome)
	}
	state, err := g.GuardState(ctx)
	if err != nil || state != GuardFrozenReplanRequired {
		t.Fatalf("internal freeze did not happen: %q (%v)", state, err)
	}
}

// 11. Every rejection path leaves goal revision, blocker, allowed work and guard state untouched.
func TestBypass11RejectionsHaveZeroSideEffect(t *testing.T) {
	g := bootstrapped(t)
	ctx := context.Background()
	before := snap(t, g)
	attempts := []func() error{
		func() error { _, err := g.ReviseGoal(ctx, nil, baseContract()); return err },
		func() error { _, err := g.SetBlockingBoundary(ctx, nil, BlockingBoundary{BlockerID: "x"}); return err },
		func() error { return g.SetAllowedWorkSet(ctx, nil, AllowedWorkSet{}) },
		func() error { _, err := g.MutateGuardState(ctx, nil, GuardFrozenReplanRequired, nil); return err },
		func() error {
			_, err := g.ReviseGoal(ctx, forgedGrant(g, MutationGoalRevision, "goal-local-pipeline", 1, GuardActive, Allow), baseContract())
			return err
		},
	}
	for i, attempt := range attempts {
		if err := attempt(); err == nil {
			t.Fatalf("attempt %d unexpectedly succeeded", i)
		}
	}
	mustUnchanged(t, g, before, "all rejection paths")
}

// 12. After a restart a previously issued authority cannot bypass current facts.
func TestBypass12StaleAuthorityAfterRestart(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	g, err := Open(ctx, dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	grant := mutationGrant(t, g, "act-pre-restart", MutationGoalRevision)
	if err := g.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	g2, err := Open(ctx, dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer g2.Close()
	before := snap(t, g2)
	if _, err := g2.ReviseGoal(ctx, grant, baseContract()); !errors.Is(err, ErrGrantInvalid) {
		t.Fatalf("expected ErrGrantInvalid for a pre-restart authority, got %v", err)
	}
	mustUnchanged(t, g2, before, "pre-restart authority")
	current, err := g2.CurrentGoal(ctx)
	if err != nil || current.Revision != 1 {
		t.Fatalf("current facts were bypassed: %+v (%v)", current, err)
	}
}
