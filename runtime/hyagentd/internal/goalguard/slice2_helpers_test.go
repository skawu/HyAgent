package goalguard

import (
	"context"
	"testing"
)

// Slice 2 (#121) shared fixtures. Every helper drives the guard through real public API calls: no test
// may shortcut admission, authority or the frozen state.

const slice2GoalID = "goal-local-pipeline"

// mutationBlockedClass is in scope and listed as the blocker's affected work, so the deterministic
// recovery gate (not DR2/DR4) is what holds it closed.
const mutationBlockedClass = "pipeline.migration"

// unrelatedClass is in scope and not affected by the blocker (Detailed Design V2 §7: unrelated work
// keeps being admitted).
const unrelatedClass = "pipeline.cache"

func ctx() context.Context { return context.Background() }

func bootstrappedWith(t *testing.T, contract GoalContract) *Guard {
	t.Helper()
	g, _ := newGuard(t)
	if _, err := g.BootstrapGoal(ctx(), slice2GoalID, contract); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	return g
}

// driftToFrozen drives ACTIVE → FROZEN_REPLAN_REQUIRED through the internal drift path (an undeclared
// mutating action), which is the deterministic precondition for an explicit replan.
func driftToFrozen(t *testing.T, g *Guard) {
	t.Helper()
	current, err := g.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("current goal: %v", err)
	}
	decision, err := g.Admit(ctx(), AdmissionRequest{ActionID: "act-slice2-drift", GoalID: current.GoalID,
		ExpectedRevision: current.Revision, ActionClass: "unrelated.refactor", MutatesWorkspace: true})
	if err != nil {
		t.Fatalf("drift admit: %v", err)
	}
	if decision.Outcome != RequireReplan {
		t.Fatalf("expected REQUIRE_REPLAN to freeze the guard, got %s", decision.Outcome)
	}
	state, err := g.GuardState(ctx())
	if err != nil || state != GuardFrozenReplanRequired {
		t.Fatalf("guard not frozen: %q (%v)", state, err)
	}
}

func frozenGuard(t *testing.T) *Guard {
	t.Helper()
	g, _ := frozenGuardInDir(t)
	return g
}

func frozenGuardInDir(t *testing.T) (*Guard, string) {
	t.Helper()
	g, dir := newGuard(t)
	if _, err := g.BootstrapGoal(ctx(), slice2GoalID, baseContract()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	driftToFrozen(t, g)
	return g, dir
}

// nextContract is an implementation-only revision of baseContract: same scope, out-of-scope,
// invariants and Human decisions, so it is a deterministic (non-escalating) replan.
func nextContract() GoalContract {
	c := baseContract()
	c.StopConditions = []string{"no measurable reduction", "setup time regression"}
	c.BlockingBoundary = "cache store unavailable or unreachable"
	return c
}

// scopeChangingContract changes a field the accepted authority reserves to Human.
func scopeChangingContract() GoalContract {
	c := nextContract()
	c.Scope = append(append([]string(nil), c.Scope...), "pipeline.telemetry")
	return c
}

// blockedContract puts the blocked class inside the contract scope, so only the recovery condition can
// hold it closed.
func blockedContract() GoalContract {
	c := baseContract()
	c.Scope = []string{"pipeline.config", "pipeline.cache", "pipeline.migration"}
	c.OutOfScope = []string{"auth.rewrite"}
	return c
}

// blockedGuard bootstraps a goal and installs a blocker whose affected class is deliberately NOT in
// forbidden_expansion, so the deterministic recovery gate (not DR4) is what holds it closed.
func blockedGuard(t *testing.T, recovery *RecoveryCondition) *Guard {
	t.Helper()
	g := bootstrappedWith(t, blockedContract())
	if _, err := g.SetBlockingBoundary(ctx(),
		mutationGrant(t, g, "act-slice2-blocker", MutationBlockingBoundary), BlockingBoundary{
			BlockerID: "blk-slice2", BlockerType: "infrastructure",
			BlockedOutcome:             "pipeline setup time reduced by 50%",
			AffectedWork:               []string{mutationBlockedClass},
			StillAllowedWork:           []string{unrelatedClass},
			SafetyAuthorityConsequence: "none",
			Freshness:                  "fresh",
			RecoveryCondition:          "recovery condition satisfied",
			Recovery:                   recovery,
		}); err != nil {
		t.Fatalf("set blocking boundary: %v", err)
	}
	return g
}

func recoveryEvidenceCondition(ids ...string) *RecoveryCondition {
	return &RecoveryCondition{Kind: RecoveryRequiredEvidence, RequiredEvidence: ids,
		Description: "required evidence acquired"}
}

// recordEvidence records one valid evidence record for a declared requirement.
func recordEvidence(t *testing.T, g *Guard, evidenceID, source string) EvidenceRecord {
	t.Helper()
	record, err := g.RecordEvidence(ctx(),
		mutationGrant(t, g, "act-ev-"+evidenceID, MutationEvidence),
		EvidenceRecord{EvidenceID: evidenceID, Source: source})
	if err != nil {
		t.Fatalf("record evidence %s: %v", evidenceID, err)
	}
	return record
}

// assertGoalUntouched proves every observable Goal projection (revision, identity, guard state, blocker,
// allowed work set) is exactly what it was before a refused operation.
func assertGoalUntouched(t *testing.T, g *Guard, before guardSnapshot, what string) {
	t.Helper()
	mustUnchanged(t, g, before, what)
}

// admitOutcome submits an ordinary admission request and returns the decision for outcome assertions.
func admitOutcome(t *testing.T, g *Guard, req AdmissionRequest) AdmissionDecision {
	t.Helper()
	decision, err := g.Admit(ctx(), req)
	if err != nil {
		t.Fatalf("admit %s: %v", req.ActionID, err)
	}
	return decision
}

// admissionForMutation submits a governed mutation intent and returns the decision so a test can
// assert the exact outcome (including the non-ALLOW ones).
func admissionForMutation(t *testing.T, g *Guard, action, class string) AdmissionDecision {
	t.Helper()
	current, err := g.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("current goal: %v", err)
	}
	decision, err := g.Admit(ctx(), AdmissionRequest{ActionID: action, GoalID: current.GoalID,
		ExpectedRevision: current.Revision, MutationClass: class, MutatesWorkspace: true})
	if err != nil {
		t.Fatalf("admit mutation intent %s: %v", class, err)
	}
	return decision
}

// currentBoundaryFactID returns the fact id the current blocking-boundary projection points at.
func currentBoundaryFactID(t *testing.T, g *Guard) string {
	t.Helper()
	current := mustCurrentGoal(t, g)
	fact, err := g.store.CurrentFact(ctx(), KindBlockingBoundary, current.GoalID, g.Scope())
	if err != nil {
		return ""
	}
	return fact.ID
}

// blockedReq is an admission request for the class held closed by the blocker.
func blockedReq(action string, revision int64) AdmissionRequest {
	return AdmissionRequest{ActionID: action, GoalID: slice2GoalID, ExpectedRevision: revision,
		ActionClass: mutationBlockedClass, ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{"ev.setup-time"}, MutatesWorkspace: true}
}

// unrelatedReq is an admission request for in-scope work the blocker does not affect.
func unrelatedReq(action string, revision int64) AdmissionRequest {
	return AdmissionRequest{ActionID: action, GoalID: slice2GoalID, ExpectedRevision: revision,
		ActionClass: unrelatedClass, ServesOutcome: "pipeline setup time reduced by 50%",
		AdvancesEvidence: []string{"ev.setup-time"}, MutatesWorkspace: true}
}
