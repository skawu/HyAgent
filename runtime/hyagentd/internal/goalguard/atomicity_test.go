package goalguard

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// Deterministic fault injection: the guard exposes an unexported hook so a specific persistence stage of
// a logical mutation can be forced to fail. The tests below never rely on "SQLite will probably fail";
// every rollback proof is driven by an injected failure at a named stage.

func injectFault(g *Guard, stages ...string) {
	fail := map[string]bool{}
	for _, s := range stages {
		fail[s] = true
	}
	g.fault = func(stage string) error {
		if fail[stage] {
			return fmt.Errorf("injected persistence failure at stage %q", stage)
		}
		return nil
	}
}

// factAbsent proves that a specific fact identity was never committed. The fact ids of a logical
// mutation are deterministic, so this pins the exact rows a rolled-back mutation must not have left.
func assertFactAbsent(t *testing.T, g *Guard, factID string) {
	t.Helper()
	if _, err := g.store.GetFact(context.Background(), factID); err == nil {
		t.Fatalf("half state: fact %s was committed by a rolled-back mutation", factID)
	}
}

func currentProjectionExists(t *testing.T, g *Guard, kind, subjectKey string) bool {
	t.Helper()
	_, err := g.store.CurrentFact(context.Background(), kind, subjectKey, g.Scope())
	return err == nil
}

// assertNoGoalState proves that no part of a Goal exists: not the goal itself, not any of its current
// projections, and not a single fact row for that goal identity.
func assertNoGoalState(t *testing.T, g *Guard, goalID string) {
	t.Helper()
	ctx := context.Background()
	if _, err := g.CurrentGoal(ctx); !errors.Is(err, ErrNoGoal) {
		t.Fatalf("a current goal is observable after a failed bootstrap: %v", err)
	}
	for _, probe := range []struct{ kind, subject string }{
		{KindCurrentGoal, currentGoalSubjectKey},
		{KindGoalRevision, goalID},
		{KindGuardState, goalID},
		{KindAdmissionDecision, goalID},
	} {
		if currentProjectionExists(t, g, probe.kind, probe.subject) {
			t.Fatalf("half state: current projection %s/%s exists after a failed bootstrap", probe.kind, probe.subject)
		}
	}
	assertFactAbsent(t, g, revisionFactID(goalID, 1))
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// --- BootstrapGoal -------------------------------------------------------------------------------

// Bootstrap is three writes (revision, current pointer, guard state). A failure at any of them must
// leave no goal, no current projection and no fact row, both in the live store and after a reopen.
func TestAtomicBootstrapFailureInjection(t *testing.T) {
	for _, stage := range []string{"bootstrap.revision", "bootstrap.pointer", "bootstrap.guard_state"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()
			g, dir := newGuard(t)
			injectFault(g, stage)
			if _, err := g.BootstrapGoal(ctx, "goal-boot", baseContract()); err == nil {
				t.Fatalf("injected failure at %s was not surfaced", stage)
			} else if !strings.Contains(err.Error(), "injected persistence failure") {
				t.Fatalf("unexpected error shape: %v", err)
			}
			assertNoGoalState(t, g, "goal-boot")
			if err := g.Close(); err != nil {
				t.Fatalf("close: %v", err)
			}

			reopened, err := Open(ctx, dir)
			if err != nil {
				t.Fatalf("reopen: %v", err)
			}
			defer reopened.Close()
			assertNoGoalState(t, reopened, "goal-boot")

			// nothing from the rolled-back attempt blocks a clean bootstrap afterwards
			if _, err := reopened.BootstrapGoal(ctx, "goal-boot", baseContract()); err != nil {
				t.Fatalf("bootstrap after rollback: %v", err)
			}
			if _, err := reopened.CurrentGoal(ctx); err != nil {
				t.Fatalf("current goal after successful bootstrap: %v", err)
			}
		})
	}
}

// --- ReviseGoal ----------------------------------------------------------------------------------

// Revise writes a new revision and the guard state. A failure in either stage must leave the previous
// revision current, expose no half-committed revision in history, keep the guard state, and leave the
// admission authority usable for a retry.
func TestAtomicReviseFailureInjection(t *testing.T) {
	for _, stage := range []string{"revise.revision", "revise.guard_state"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()
			g, dir := newGuard(t)
			if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
				t.Fatalf("bootstrap: %v", err)
			}
			before := snap(t, g)
			grant := mutationGrant(t, g, "act-rev-"+stage, MutationGoalRevision)

			injectFault(g, stage)
			if _, err := g.ReviseGoal(ctx, grant, baseContract()); err == nil {
				t.Fatalf("injected failure at %s was not surfaced", stage)
			}
			mustUnchanged(t, g, before, "failed revise")
			history, err := g.History(ctx)
			if err != nil {
				t.Fatalf("history: %v", err)
			}
			if len(history) != 1 || history[0].Revision != 1 {
				t.Fatalf("history exposed a half-committed revision: %+v", history)
			}
			assertFactAbsent(t, g, revisionFactID("goal-local-pipeline", 2))
			if grant.Consumed() {
				t.Fatal("a rolled-back mutation consumed its admission authority")
			}

			// the same authority is retryable once persistence works again
			g.fault = nil
			revised, err := g.ReviseGoal(ctx, grant, baseContract())
			if err != nil {
				t.Fatalf("retry with the same authority: %v", err)
			}
			if revised.Revision != 2 {
				t.Fatalf("expected revision 2 after retry, got %d", revised.Revision)
			}
			if !grant.Consumed() {
				t.Fatal("a committed mutation did not consume its admission authority")
			}
			if _, err := g.ReviseGoal(ctx, grant, baseContract()); !errors.Is(err, ErrGrantConsumed) {
				t.Fatalf("expected ErrGrantConsumed on reuse, got %v", err)
			}

			if err := g.Close(); err != nil {
				t.Fatalf("close: %v", err)
			}
			reopened, err := Open(ctx, dir)
			if err != nil {
				t.Fatalf("reopen: %v", err)
			}
			defer reopened.Close()
			current, err := reopened.CurrentGoal(ctx)
			if err != nil || current.Revision != 2 {
				t.Fatalf("reopen state inconsistent: %+v (%v)", current, err)
			}
			history, err = reopened.History(ctx)
			if err != nil || len(history) != 2 {
				t.Fatalf("reopen history inconsistent: %+v (%v)", history, err)
			}
		})
	}
}

// --- SetBlockingBoundary -------------------------------------------------------------------------

// A blocking boundary and the allowed work set it derives are one logical mutation. A failure either
// after the blocking fact or in the allowed-work stage must leave both projections as the previously
// committed pair, never a blocker with a stale or missing allowed work set.
func TestAtomicBlockingBoundaryFailureInjection(t *testing.T) {
	for _, stage := range []string{"boundary.blocking", "boundary.allowed_work_set"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()
			g, dir := newGuard(t)
			if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
				t.Fatalf("bootstrap: %v", err)
			}
			first := BlockingBoundary{BlockerID: "blk-1", StillAllowedWork: []string{"a"},
				ForbiddenExpansion: []string{"x"}, AffectedWork: []string{"z"}}
			if _, err := g.SetBlockingBoundary(ctx,
				mutationGrant(t, g, "act-blk-1-"+stage, MutationBlockingBoundary), first); err != nil {
				t.Fatalf("first blocker: %v", err)
			}
			before := snap(t, g)
			boundaryFactIDBefore := currentBoundaryFactID(t, g)

			second := BlockingBoundary{BlockerID: "blk-2", StillAllowedWork: []string{"b"},
				ForbiddenExpansion: []string{"y"}}
			grant := mutationGrant(t, g, "act-blk-2-"+stage, MutationBlockingBoundary)
			injectFault(g, stage)
			if _, err := g.SetBlockingBoundary(ctx, grant, second); err == nil {
				t.Fatalf("injected failure at %s was not surfaced", stage)
			}
			mustUnchanged(t, g, before, "failed blocking boundary")
			bound, err := g.CurrentBlockingBoundary(ctx)
			if err != nil || bound == nil || bound.BlockerID != "blk-1" {
				t.Fatalf("blocking boundary changed by a rolled-back mutation: %+v (%v)", bound, err)
			}
			allowed, err := g.CurrentAllowedWorkSet(ctx)
			if err != nil || allowed == nil || !equalStrings(allowed.AllowedWork, []string{"a"}) ||
				!equalStrings(allowed.ForbiddenWork, []string{"x"}) {
				t.Fatalf("allowed work set changed by a rolled-back mutation: %+v (%v)", allowed, err)
			}
			// the current boundary projection must still be the first committed fact
			if after := currentBoundaryFactID(t, g); after != boundaryFactIDBefore {
				t.Fatalf("a rolled-back boundary mutation moved the current projection: %q -> %q",
					boundaryFactIDBefore, after)
			}
			if grant.Consumed() {
				t.Fatal("a rolled-back mutation consumed its admission authority")
			}

			g.fault = nil
			committed, err := g.SetBlockingBoundary(ctx, grant, second)
			if err != nil {
				t.Fatalf("retry with the same authority: %v", err)
			}
			bound, err = g.CurrentBlockingBoundary(ctx)
			if err != nil || bound == nil || bound.BlockerID != "blk-2" {
				t.Fatalf("blocking boundary not committed: %+v (%v)", bound, err)
			}
			allowed, err = g.CurrentAllowedWorkSet(ctx)
			if err != nil || allowed == nil || !equalStrings(allowed.AllowedWork, second.StillAllowedWork) ||
				!equalStrings(allowed.ForbiddenWork, second.ForbiddenExpansion) {
				t.Fatalf("allowed work set not committed with its blocker: %+v (%v)", allowed, err)
			}
			if !grant.Consumed() {
				t.Fatal("a committed mutation did not consume its admission authority")
			}
			if !equalStrings(committed.AllowedWork, second.StillAllowedWork) {
				t.Fatalf("returned allowed work set does not match the committed fact: %+v", committed)
			}

			// the pair survives a reopen together
			if err := g.Close(); err != nil {
				t.Fatalf("close: %v", err)
			}
			reopened, err := Open(ctx, dir)
			if err != nil {
				t.Fatalf("reopen: %v", err)
			}
			defer reopened.Close()
			bound, err = reopened.CurrentBlockingBoundary(ctx)
			allowed, allowedErr := reopened.CurrentAllowedWorkSet(ctx)
			if err != nil || allowedErr != nil || bound == nil || allowed == nil ||
				bound.BlockerID != "blk-2" || !equalStrings(allowed.AllowedWork, second.StillAllowedWork) {
				t.Fatalf("reopen pair inconsistent: boundary=%+v allowed=%+v (%v/%v)", bound, allowed, err, allowedErr)
			}
		})
	}
}

// --- Admit drift / defer co-writes ----------------------------------------------------------------

// The drift assessment, the internal freeze and the decision that reports them are one logical outcome;
// no prefix of them may become visible.
func TestAtomicAdmitDriftIsAllOrNothing(t *testing.T) {
	for _, stage := range []string{"drift.assessment", "drift.freeze", "decision.write"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()
			g, dir := newGuard(t)
			if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
				t.Fatalf("bootstrap: %v", err)
			}
			rogue := AdmissionRequest{ActionID: "act-drift-atomic", GoalID: "goal-local-pipeline",
				ExpectedRevision: 1, ActionClass: "unrelated.refactor", MutatesWorkspace: true}
			before := snap(t, g)
			injectFault(g, stage)
			if _, err := g.Admit(ctx, rogue); err == nil {
				t.Fatalf("injected failure at %s was not surfaced", stage)
			}
			mustUnchanged(t, g, before, "failed drift outcome")
			if currentProjectionExists(t, g, KindDriftAssessment, "goal-local-pipeline") {
				t.Fatal("half state: the drift assessment is visible without its decision")
			}
			if currentProjectionExists(t, g, KindAdmissionDecision, "goal-local-pipeline") {
				t.Fatal("half state: the decision is visible")
			}
			if state, err := g.GuardState(ctx); err != nil || state != GuardActive {
				t.Fatalf("guard froze without a committed drift outcome: %q (%v)", state, err)
			}

			// retry succeeds and commits assessment + freeze + decision together
			g.fault = nil
			decision, err := g.Admit(ctx, rogue)
			if err != nil {
				t.Fatalf("retry drift admission: %v", err)
			}
			if decision.Outcome != RequireReplan {
				t.Fatalf("expected REQUIRE_REPLAN, got %s", decision.Outcome)
			}
			if !currentProjectionExists(t, g, KindDriftAssessment, "goal-local-pipeline") ||
				!currentProjectionExists(t, g, KindAdmissionDecision, "goal-local-pipeline") {
				t.Fatal("committed drift outcome is missing one of its facts")
			}

			if err := g.Close(); err != nil {
				t.Fatalf("close: %v", err)
			}
			reopened, err := Open(ctx, dir)
			if err != nil {
				t.Fatalf("reopen: %v", err)
			}
			defer reopened.Close()
			if state, err := reopened.GuardState(ctx); err != nil || state != GuardFrozenReplanRequired {
				t.Fatalf("reopen state inconsistent: %q (%v)", state, err)
			}
		})
	}
}

// A deferred work record and the DEFER decision are one logical outcome.
func TestAtomicDeferIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	g, dir := newGuard(t)
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	req := AdmissionRequest{ActionID: "act-defer-atomic", GoalID: "goal-local-pipeline",
		ExpectedRevision: 1, ActionClass: "outside.class", ServesOutcome: "other", MutatesWorkspace: true}
	before := snap(t, g)
	injectFault(g, "defer.record")
	if _, err := g.Admit(ctx, req); err == nil {
		t.Fatal("injected failure in the deferred-work stage was not surfaced")
	}
	mustUnchanged(t, g, before, "failed defer outcome")
	if currentProjectionExists(t, g, KindDeferredWork, "goal-local-pipeline") {
		t.Fatal("half state: the deferred work record is visible without its decision")
	}
	if currentProjectionExists(t, g, KindAdmissionDecision, "goal-local-pipeline") {
		t.Fatal("half state: the decision is visible")
	}

	g.fault = nil
	decision, err := g.Admit(ctx, req)
	if err != nil {
		t.Fatalf("retry defer admission: %v", err)
	}
	if decision.Outcome != Defer {
		t.Fatalf("expected DEFER, got %s", decision.Outcome)
	}
	deferred, err := g.CurrentDeferredWork(ctx)
	if err != nil || deferred == nil || deferred.ActionID != req.ActionID {
		t.Fatalf("deferred work not committed with its decision: %+v (%v)", deferred, err)
	}

	if err := g.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx, dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	if deferred, err := reopened.CurrentDeferredWork(ctx); err != nil || deferred == nil {
		t.Fatalf("reopen lost the deferred work record: %+v (%v)", deferred, err)
	}
}

// Two authorities minted back to back must stay distinct. A handle derived from the clock alone can
// collide within one tick, and a collision would let the newer authority displace the older one in the
// registry: the older authority would then be reported as invalid rather than stale, and one otherwise
// valid authority would be lost (found while adding the retry proofs of this rework).
func TestGrantHandlesAreUniqueWithinOneTick(t *testing.T) {
	ctx := context.Background()
	g := bootstrapped(t)
	first := mutationGrant(t, g, "act-nonce-1", MutationGoalRevision)
	second := mutationGrant(t, g, "act-nonce-2", MutationGoalRevision)
	if first == second {
		t.Fatal("two authorities share one handle")
	}
	if err := g.VerifyGrant(ctx, first, MutationGoalRevision); err != nil {
		t.Fatalf("first authority is not verifiable: %v", err)
	}
	if err := g.VerifyGrant(ctx, second, MutationGoalRevision); err != nil {
		t.Fatalf("second authority is not verifiable: %v", err)
	}
	if _, err := g.ReviseGoal(ctx, second, baseContract()); err != nil {
		t.Fatalf("revise with the second authority: %v", err)
	}
	if _, err := g.ReviseGoal(ctx, first, baseContract()); !errors.Is(err, ErrStaleAuthority) {
		t.Fatalf("expected ErrStaleAuthority for the earlier authority, got %v", err)
	}
}

// --- positive commit proof ------------------------------------------------------------------------

// A successful logical mutation makes all of its facts and current projections visible together, and
// stays consistent after a restart. This is the commit counterpart of the rollback proofs above.
func TestAtomicCommitAllVisibleTogether(t *testing.T) {
	ctx := context.Background()
	g, dir := newGuard(t)
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	// bootstrap: revision + pointer + state became visible together
	for _, probe := range []struct{ kind, subject string }{
		{KindGoalRevision, "goal-local-pipeline"},
		{KindCurrentGoal, currentGoalSubjectKey},
		{KindGuardState, "goal-local-pipeline"},
	} {
		if !currentProjectionExists(t, g, probe.kind, probe.subject) {
			t.Fatalf("bootstrap did not commit %s/%s", probe.kind, probe.subject)
		}
	}
	revised, err := g.ReviseGoal(ctx, mutationGrant(t, g, "act-rev-commit", MutationGoalRevision), baseContract())
	if err != nil {
		t.Fatalf("revise: %v", err)
	}
	if revised.Revision != 2 || revised.GuardState != GuardActive {
		t.Fatalf("revise did not commit revision and state together: %+v", revised)
	}
	if err := g.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx, dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	current, err := reopened.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("reopen current goal: %v", err)
	}
	if current.Revision != 2 || current.GuardState != GuardActive || current.GoalID != "goal-local-pipeline" {
		t.Fatalf("reopen projection inconsistent with the committed mutation: %+v", current)
	}
	history, err := reopened.History(ctx)
	if err != nil || len(history) != 2 {
		t.Fatalf("reopen history inconsistent: %+v (%v)", history, err)
	}
	if v, err := reopened.SchemaVersion(ctx); err != nil || v != 11 {
		t.Fatalf("schema version changed: %d (%v)", v, err)
	}
}
