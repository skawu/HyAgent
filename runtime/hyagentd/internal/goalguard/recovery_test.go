package goalguard

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Slice 2 (#121 B): deterministic recovery condition evaluation, blocker shrink/removal, and the
// "affected work only" rule.

func recoveryGrant(t *testing.T, g *Guard, action string) *Grant {
	t.Helper()
	return mutationGrant(t, g, action, MutationBlockingRecovery)
}

// 8 + 13. An unknown (missing) recovery condition keeps affected work closed and unrelated work open.
func TestRecovery08UnknownConditionBlocksAffectedWorkOnly(t *testing.T) {
	g := blockedGuard(t, nil)
	status, reasons, err := g.RecoveryStatus(ctx())
	if err != nil {
		t.Fatalf("recovery status: %v", err)
	}
	if status != RecoveryUnknown {
		t.Fatalf("a blocker without a structured condition must be UNKNOWN, got %s (%v)", status, reasons)
	}
	blocked := admitOutcome(t, g, blockedReq("act-blocked-8", 1))
	if blocked.Outcome != Block {
		t.Fatalf("affected work proceeded with an unknown recovery condition: %+v", blocked)
	}
	allowed := admitOutcome(t, g, unrelatedReq("act-unrelated-8", 1))
	if allowed.Outcome != Allow {
		t.Fatalf("unrelated work was affected by the blocker: %+v", allowed)
	}
	// the blocker's removal is refused while the condition is unknown
	before := snap(t, g)
	grant := recoveryGrant(t, g, "act-clear-8")
	if _, err := g.ClearBlocker(ctx(), grant, nil); !errors.Is(err, ErrRecoveryUnsatisfied) {
		t.Fatalf("expected ErrRecoveryUnsatisfied for an unknown condition, got %v", err)
	}
	assertGoalUntouched(t, g, before, "clear with unknown recovery")
	if grant.Consumed() {
		t.Fatal("a refused recovery consumed its authority")
	}
}

// 9. A declared but missing recovery evidence keeps affected work closed.
func TestRecovery09MissingEvidenceBlocks(t *testing.T) {
	g := blockedGuard(t, recoveryEvidenceCondition("ev.setup-time"))
	status, _, err := g.RecoveryStatus(ctx())
	if err != nil {
		t.Fatalf("recovery status: %v", err)
	}
	if status != RecoveryUnsatisfied {
		t.Fatalf("expected UNSATISFIED without evidence, got %s", status)
	}
	decision := admitOutcome(t, g, blockedReq("act-blocked-9", 1))
	if decision.Outcome != Block {
		t.Fatalf("affected work proceeded without recovery evidence: %+v", decision)
	}
	before := snap(t, g)
	if _, err := g.ClearBlocker(ctx(), recoveryGrant(t, g, "act-clear-9"), nil); !errors.Is(err, ErrRecoveryUnsatisfied) {
		t.Fatalf("expected ErrRecoveryUnsatisfied, got %v", err)
	}
	assertGoalUntouched(t, g, before, "clear without evidence")
}

// 10. Evidence whose provenance is not a valid guard evidence record keeps affected work closed.
func TestRecovery10InvalidEvidenceProvenanceBlocks(t *testing.T) {
	g := blockedGuard(t, recoveryEvidenceCondition("ev.setup-time"))
	// a durable fact that claims to be evidence but carries foreign provenance (and no goal/revision)
	payload, err := json.Marshal(EvidenceRecord{EvidenceID: "ev.setup-time", GoalID: slice2GoalID,
		Revision: 1, Source: "hand-written"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := g.store.ResolveCurrentFact(ctx(), KindEvidence, "ev.setup-time", g.Scope(), factstore.Fact{
		ID: "goal:evidence:forged", Type: KindEvidence, Subject: slice2GoalID, Scope: g.Scope(),
		Provenance: json.RawMessage(`{"kind":"manual","note":"not written by the guard"}`),
		Payload:    payload, RecordedAt: time.Now().UTC(),
	}, nil); err != nil {
		t.Fatalf("seed foreign evidence fact: %v", err)
	}
	status, reasons, err := g.RecoveryStatus(ctx())
	if err != nil {
		t.Fatalf("recovery status: %v", err)
	}
	if status != RecoveryUnsatisfied || !contains(reasons, "ED3: evidence ev.setup-time") {
		t.Fatalf("foreign provenance was accepted as recovery evidence: %s (%v)", status, reasons)
	}
	if decision := admitOutcome(t, g, blockedReq("act-blocked-10", 1)); decision.Outcome != Block {
		t.Fatalf("affected work proceeded on invalid evidence: %+v", decision)
	}
}

// 11. Evidence bound to another revision, or a superseded reference, keeps affected work closed.
func TestRecovery11StaleEvidenceBlocks(t *testing.T) {
	t.Run("wrong revision", func(t *testing.T) {
		g := blockedGuard(t, recoveryEvidenceCondition("ev.setup-time"))
		recordEvidence(t, g, "ev.setup-time", "measuring harness")
		if status, _, err := g.RecoveryStatus(ctx()); err != nil || status != RecoverySatisfied {
			t.Fatalf("expected SATISFIED after recording evidence, got %s (%v)", status, err)
		}
		// advance the revision: the recorded evidence is now bound to the previous revision
		revised := blockedContract()
		revised.StopConditions = []string{"no measurable reduction", "setup time regression"}
		if _, err := g.ReviseGoal(ctx(), mutationGrant(t, g, "act-rev-11", MutationGoalRevision), revised); err != nil {
			t.Fatalf("revise: %v", err)
		}
		status, reasons, err := g.RecoveryStatus(ctx())
		if err != nil {
			t.Fatalf("recovery status: %v", err)
		}
		if status != RecoveryUnsatisfied || !contains(reasons, "ED6: evidence ev.setup-time") {
			t.Fatalf("evidence from another revision satisfied recovery: %s (%v)", status, reasons)
		}
		if decision := admitOutcome(t, g, blockedReq("act-blocked-11", 2)); decision.Outcome != Block {
			t.Fatalf("affected work proceeded on stale evidence: %+v", decision)
		}
	})

	t.Run("superseded reference", func(t *testing.T) {
		g := blockedGuard(t, recoveryEvidenceCondition("ev.setup-time"))
		valid := recordEvidence(t, g, "ev.setup-time", "measuring harness")
		// a valid-looking but different fact becomes the current record for the same identity: the
		// reference to the older fact is stale, not merely mislabelled
		payload, err := json.Marshal(EvidenceRecord{EvidenceID: "ev.setup-time", GoalID: slice2GoalID,
			Revision: 1, Source: "later harness"})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		prov, err := provenance(KindEvidence, map[string]any{"goal_id": slice2GoalID,
			"evidence_id": "ev.setup-time", "revision": 1, "source": "later harness"})
		if err != nil {
			t.Fatalf("provenance: %v", err)
		}
		if err := g.store.ResolveCurrentFact(ctx(), KindEvidence, "ev.setup-time", g.Scope(), factstore.Fact{
			ID: "goal:evidence:newer", Type: KindEvidence, Subject: slice2GoalID, Scope: g.Scope(),
			Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
		}, nil); err != nil {
			t.Fatalf("seed newer evidence fact: %v", err)
		}
		ref := EvidenceRef{EvidenceID: "ev.setup-time", FactID: valid.FactID}
		code, err := g.evidenceValidity(ctx(), g.store, mustCurrentGoal(t, g), "ev.setup-time", &ref)
		if err != nil {
			t.Fatalf("evidence validity: %v", err)
		}
		if code != EvidenceStale {
			t.Fatalf("expected %s for a superseded reference, got %q", EvidenceStale, code)
		}
	})
}

// 12. A satisfied recovery condition updates the blocker and the allowed work set atomically.
func TestRecovery12SatisfiedRecoveryReleasesAffectedWork(t *testing.T) {
	g := blockedGuard(t, recoveryEvidenceCondition("ev.setup-time"))
	recordEvidence(t, g, "ev.setup-time", "measuring harness")
	status, reasons, err := g.RecoveryStatus(ctx())
	if err != nil || status != RecoverySatisfied {
		t.Fatalf("expected SATISFIED, got %s (%v) %v", status, err, reasons)
	}
	before := snap(t, g)
	allowed, err := g.ClearBlocker(ctx(), recoveryGrant(t, g, "act-clear-12"), nil)
	if err != nil {
		t.Fatalf("clear blocker: %v", err)
	}
	if len(allowed.BlockedWork) != 0 || len(allowed.ForbiddenWork) != 0 ||
		!contains(allowed.DerivationBasis, "recovery_satisfied") {
		t.Fatalf("allowed work set not re-derived for recovery: %+v", allowed)
	}
	bound, err := g.CurrentBlockingBoundary(ctx())
	if err != nil || bound == nil || !bound.Cleared {
		t.Fatalf("blocker not cleared: %+v (%v)", bound, err)
	}
	_ = before
	decision := admitOutcome(t, g, blockedReq("act-blocked-12", 1))
	if decision.Outcome != Allow {
		t.Fatalf("released work is still refused: %+v", decision)
	}
	// the guard was never frozen by a blocker alone
	if state, err := g.GuardState(ctx()); err != nil || state != GuardActive {
		t.Fatalf("recovery left the guard in %q (%v)", state, err)
	}
}

// A partial recovery (shrink) keeps the remaining affected work closed.
func TestRecoveryShrinkKeepsRemainingWorkClosed(t *testing.T) {
	g := blockedGuard(t, recoveryEvidenceCondition("ev.setup-time"))
	recordEvidence(t, g, "ev.setup-time", "measuring harness")
	shrink := BlockingBoundary{
		AffectedWork:      []string{"pipeline.slow-path"},
		StillAllowedWork:  []string{mutationBlockedClass, unrelatedClass},
		RecoveryCondition: "remaining work still blocked",
	}
	allowed, err := g.ClearBlocker(ctx(), recoveryGrant(t, g, "act-shrink"), &shrink)
	if err != nil {
		t.Fatalf("shrink blocker: %v", err)
	}
	if !contains(allowed.AllowedWork, mutationBlockedClass) || !contains(allowed.BlockedWork, "pipeline.slow-path") {
		t.Fatalf("shrink did not re-derive the allowed work set: %+v", allowed)
	}
	if decision := admitOutcome(t, g, blockedReq("act-blocked-shrink", 1)); decision.Outcome != Allow {
		t.Fatalf("released class still refused after shrink: %+v", decision)
	}
}

// Recovery refusals have zero side effect, and a missing/cleared blocker is refused explicitly.
func TestRecoveryRefusalEdgeCases(t *testing.T) {
	g := blockedGuard(t, recoveryEvidenceCondition("ev.setup-time"))
	recordEvidence(t, g, "ev.setup-time", "measuring harness")
	if _, err := g.ClearBlocker(ctx(), recoveryGrant(t, g, "act-clear-1st"), nil); err != nil {
		t.Fatalf("first clear: %v", err)
	}
	before := snap(t, g)
	if _, err := g.ClearBlocker(ctx(), recoveryGrant(t, g, "act-clear-2nd"), nil); !errors.Is(err, ErrBlockerAlreadyClear) {
		t.Fatalf("expected ErrBlockerAlreadyClear, got %v", err)
	}
	assertGoalUntouched(t, g, before, "second clear")

	noBlocker := bootstrappedWith(t, blockedContract())
	beforeNoBlocker := snap(t, noBlocker)
	if _, err := noBlocker.ClearBlocker(ctx(), mutationGrant(t, noBlocker, "act-clear-none", MutationBlockingRecovery), nil); !errors.Is(err, ErrNoBlocker) {
		t.Fatalf("expected ErrNoBlocker, got %v", err)
	}
	assertGoalUntouched(t, noBlocker, beforeNoBlocker, "clear without blocker")
}

// An authority-owned recovery is never auto-satisfied: the guard reports UNKNOWN and keeps work closed.
func TestRecoveryAuthorityDecisionIsNeverAutoSatisfied(t *testing.T) {
	g := blockedGuard(t, &RecoveryCondition{Kind: RecoveryAuthorityDecision,
		Description: "requires an explicit authority decision"})
	status, reasons, err := g.RecoveryStatus(ctx())
	if err != nil || status != RecoveryUnknown {
		t.Fatalf("authority-owned recovery must be UNKNOWN, got %s (%v) %v", status, err, reasons)
	}
	if decision := admitOutcome(t, g, blockedReq("act-blocked-auth", 1)); decision.Outcome != Block {
		t.Fatalf("authority-owned recovery released work without a decision: %+v", decision)
	}
	before := snap(t, g)
	if _, err := g.ClearBlocker(ctx(), recoveryGrant(t, g, "act-clear-auth"), nil); !errors.Is(err, ErrRecoveryUnsatisfied) {
		t.Fatalf("expected ErrRecoveryUnsatisfied, got %v", err)
	}
	assertGoalUntouched(t, g, before, "clear with authority-owned recovery")
}

// The blocker and the allowed work set of one recovery transition roll back together.
func TestRecoveryClearFailureInjection(t *testing.T) {
	for _, stage := range []string{"boundary.blocking", "boundary.allowed_work_set"} {
		t.Run(stage, func(t *testing.T) {
			g := blockedGuard(t, recoveryEvidenceCondition("ev.setup-time"))
			recordEvidence(t, g, "ev.setup-time", "measuring harness")
			before := snap(t, g)
			grant := recoveryGrant(t, g, "act-clear-"+stage)
			injectFault(g, stage)
			if _, err := g.ClearBlocker(ctx(), grant, nil); err == nil {
				t.Fatalf("injected failure at %s was not surfaced", stage)
			}
			assertGoalUntouched(t, g, before, "failed blocker clearing")
			bound, err := g.CurrentBlockingBoundary(ctx())
			if err != nil || bound == nil || bound.Cleared {
				t.Fatalf("blocker cleared by a rolled-back recovery: %+v (%v)", bound, err)
			}
			allowed, err := g.CurrentAllowedWorkSet(ctx())
			if err != nil || allowed == nil || len(allowed.BlockedWork) != 1 ||
				allowed.BlockedWork[0] != mutationBlockedClass {
				t.Fatalf("allowed work set changed by a rolled-back recovery: %+v (%v)", allowed, err)
			}
			if decision := admitOutcome(t, g, blockedReq("act-blocked-"+stage, 1)); decision.Outcome != Block {
				t.Fatalf("affected work released by a rolled-back recovery: %+v", decision)
			}
			if grant.Consumed() {
				t.Fatal("a rolled-back recovery consumed its authority")
			}
			g.fault = nil
			if _, err := g.ClearBlocker(ctx(), grant, nil); err != nil {
				t.Fatalf("retry with the same authority: %v", err)
			}
			if !grant.Consumed() {
				t.Fatal("a committed recovery did not consume its authority")
			}
		})
	}
}

// The blocked-work gate is a durable decision, not an in-memory opinion: it survives a restart.
func TestRecoveryGateSurvivesRestart(t *testing.T) {
	g, dir := newGuard(t)
	if _, err := g.BootstrapGoal(ctx(), slice2GoalID, blockedContract()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if _, err := g.SetBlockingBoundary(ctx(),
		mutationGrant(t, g, "act-blocker", MutationBlockingBoundary), BlockingBoundary{
			BlockerID: "blk-restart", AffectedWork: []string{mutationBlockedClass},
			StillAllowedWork: []string{unrelatedClass}, Recovery: recoveryEvidenceCondition("ev.setup-time"),
		}); err != nil {
		t.Fatalf("blocker: %v", err)
	}
	recordEvidence(t, g, "ev.setup-time", "measuring harness")
	if err := g.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	if status, _, err := reopened.RecoveryStatus(ctx()); err != nil || status != RecoverySatisfied {
		t.Fatalf("recovery state not durable: %s (%v)", status, err)
	}
	// the boundary still lists the class, so it stays closed until the recovery transition runs
	if decision := admitOutcome(t, reopened, blockedReq("act-blocked-restart", 1)); decision.Outcome != Block {
		t.Fatalf("work was released without reconciling the boundary: %+v", decision)
	}
	// the deterministic recovery transition is available after a restart and releases exactly that work
	if _, err := reopened.ClearBlocker(ctx(),
		mutationGrant(t, reopened, "act-clear-restart", MutationBlockingRecovery), nil); err != nil {
		t.Fatalf("clear blocker after restart: %v", err)
	}
	if decision := admitOutcome(t, reopened, blockedReq("act-blocked-restart-2", 1)); decision.Outcome != Allow {
		t.Fatalf("released work not durable after the recovery transition: %+v", decision)
	}
}

func mustCurrentGoal(t *testing.T, g *Guard) CurrentGoal {
	t.Helper()
	current, err := g.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("current goal: %v", err)
	}
	return current
}
