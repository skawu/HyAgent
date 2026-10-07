package goalguard

import (
	"errors"
	"testing"
)

// Slice 2 (#121 A/C): explicit replan and resume, proven through public API + durable facts.

func proposeGrant(t *testing.T, g *Guard, action string) *Grant {
	t.Helper()
	return mutationGrant(t, g, action, MutationReplanPropose)
}

func acceptGrant(t *testing.T, g *Guard, action string) *Grant {
	t.Helper()
	return mutationGrant(t, g, action, MutationReplanAccept)
}

func rejectGrant(t *testing.T, g *Guard, action string) *Grant {
	t.Helper()
	return mutationGrant(t, g, action, MutationReplanReject)
}

// implementationProposal builds an implementation-only proposal from the guard's *current* contract, so
// it is scope-neutral by construction for any fixture contract.
func implementationProposal(t *testing.T, g *Guard) ReplanProposal {
	t.Helper()
	current := mustCurrentGoal(t, g)
	next := current.Contract
	next.StopConditions = []string{"no measurable reduction", "setup time regression"}
	next.BlockingBoundary = "cache store unavailable or unreachable"
	return ReplanProposal{ProposalID: "prop-1", BaseRevision: current.Revision, NextContract: next,
		Trigger: "drift: DR1 undeclared work", Rationale: "same scope, refreshed stop conditions",
		ScopeChange: false}
}

// 1. A frozen Goal accepts a proposal, and the proposal does not modify the current Goal.
func TestReplan01ProposalLeavesCurrentGoalUntouched(t *testing.T) {
	g := frozenGuard(t)
	before := snap(t, g)
	proposal, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-1"), implementationProposal(t, g))
	if err != nil {
		t.Fatalf("propose: %v", err)
	}
	if proposal.State != ProposalProposed || proposal.BaseRevision != 1 || proposal.GoalID != slice2GoalID {
		t.Fatalf("unexpected proposal: %+v", proposal)
	}
	assertGoalUntouched(t, g, before, "proposal")
	if state, err := g.GuardState(ctx()); err != nil || state != GuardFrozenReplanRequired {
		t.Fatalf("proposal changed the guard state: %q (%v)", state, err)
	}
	stored, err := g.CurrentReplanProposal(ctx(), "prop-1")
	if err != nil || stored.State != ProposalProposed {
		t.Fatalf("proposal not durable: %+v (%v)", stored, err)
	}
}

// 2. Unauthorized replan transitions are refused with zero side effect.
func TestReplan02UnauthorizedReplanRefused(t *testing.T) {
	g := frozenGuard(t)
	before := snap(t, g)

	if _, err := g.ProposeReplan(ctx(), nil, implementationProposal(t, g)); !errors.Is(err, ErrAdmissionRequired) {
		t.Fatalf("expected ErrAdmissionRequired for a proposal without authority, got %v", err)
	}
	assertGoalUntouched(t, g, before, "unauthorized proposal")
	if _, err := g.CurrentReplanProposal(ctx(), "prop-1"); !errors.Is(err, ErrProposalNotFound) {
		t.Fatalf("an unauthorized proposal was persisted: %v", err)
	}

	// a grant for a different mutation class is not authority for this one
	wrong := acceptGrant(t, g, "act-wrong-class")
	if _, err := g.ProposeReplan(ctx(), wrong, implementationProposal(t, g)); !errors.Is(err, ErrMutationClassMismatch) {
		t.Fatalf("expected ErrMutationClassMismatch for a foreign-class authority, got %v", err)
	}
	assertGoalUntouched(t, g, before, "wrong-class authority")

	// an accept without authority, and an accept authorized only for proposing
	if _, err := g.AcceptReplan(ctx(), nil, "prop-1"); !errors.Is(err, ErrAdmissionRequired) {
		t.Fatalf("expected ErrAdmissionRequired for accept without authority, got %v", err)
	}
	proposal, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-2"), implementationProposal(t, g))
	if err != nil {
		t.Fatalf("propose: %v", err)
	}
	if _, err := g.AcceptReplan(ctx(), proposeGrant(t, g, "act-propose-3"), proposal.ProposalID); !errors.Is(err, ErrMutationClassMismatch) {
		t.Fatalf("expected ErrMutationClassMismatch when accepting with a propose authority, got %v", err)
	}
	assertGoalUntouched(t, g, before, "accept refusals")
	stored, err := g.CurrentReplanProposal(ctx(), "prop-1")
	if err != nil || stored.State != ProposalProposed {
		t.Fatalf("a refused accept changed the proposal: %+v (%v)", stored, err)
	}
	// ordinary mutating work is still answered with REQUIRE_REPLAN while frozen
	current, err := g.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("current: %v", err)
	}
	decision, err := g.Admit(ctx(), AdmissionRequest{ActionID: "act-mutating-2", GoalID: slice2GoalID,
		ExpectedRevision: current.Revision, ActionClass: "pipeline.config", MutatesWorkspace: true})
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if decision.Outcome != RequireReplan {
		t.Fatalf("frozen guard admitted mutating work: %+v", decision)
	}
}

// 3. An authorized replan advances the revision and keeps the full history.
func TestReplan03AuthorizedReplanAdvancesRevisionAndKeepsHistory(t *testing.T) {
	g := frozenGuard(t)
	if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-3"), implementationProposal(t, g)); err != nil {
		t.Fatalf("propose: %v", err)
	}
	revised, err := g.AcceptReplan(ctx(), acceptGrant(t, g, "act-accept-3"), "prop-1")
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	if revised.Revision != 2 || revised.GuardState != GuardActive {
		t.Fatalf("replan did not advance revision + resume: %+v", revised)
	}
	if revised.Contract.BlockingBoundary != nextContract().BlockingBoundary {
		t.Fatalf("replan did not apply the proposed contract: %+v", revised.Contract)
	}
	history, err := g.History(ctx())
	if err != nil || len(history) != 2 {
		t.Fatalf("history after replan: %+v (%v)", history, err)
	}
	if history[1].Contract.BlockingBoundary != baseContract().BlockingBoundary {
		t.Fatal("history rewrote the original contract")
	}
	proposal, err := g.CurrentReplanProposal(ctx(), "prop-1")
	if err != nil || proposal.State != ProposalAccepted {
		t.Fatalf("proposal decision not durable: %+v (%v)", proposal, err)
	}
	// a second accept of the same proposal is refused (not PROPOSED any more)
	if _, err := g.AcceptReplan(ctx(), acceptGrant(t, g, "act-accept-3b"), "prop-1"); !errors.Is(err, ErrProposalNotOpen) {
		t.Fatalf("expected ErrProposalNotOpen, got %v", err)
	}
}

// 4. Replan + resume commit atomically, including blocker reconciliation and the allowed work set.
func TestReplan04ReplanAndResumeCommitAtomically(t *testing.T) {
	g := blockedGuard(t, recoveryEvidenceCondition("ev.setup-time"))
	// a blocker exists first: it must be reconciled by the same transition
	if err := g.SetAllowedWorkSet(ctx(), mutationGrant(t, g, "act-allowed-4", MutationAllowedWorkSet),
		AllowedWorkSet{AllowedWork: []string{unrelatedClass}, BlockedWork: []string{mutationBlockedClass}}); err != nil {
		t.Fatalf("set allowed work set: %v", err)
	}
	driftToFrozen(t, g)
	proposal := implementationProposal(t, g)
	proposal.ClearBlocker = true
	// the blocker's recovery condition is not satisfied yet -> clearing during replan must be refused
	if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-4"), proposal); err != nil {
		t.Fatalf("propose: %v", err)
	}
	before := snap(t, g)
	if _, err := g.AcceptReplan(ctx(), acceptGrant(t, g, "act-accept-4"), "prop-1"); !errors.Is(err, ErrRecoveryUnsatisfied) {
		t.Fatalf("expected ErrRecoveryUnsatisfied, got %v", err)
	}
	assertGoalUntouched(t, g, before, "refused blocker clearing during replan")

	// record the recovery evidence, then the same acceptance commits revision + state + blocker +
	// allowed work set together
	recordEvidence(t, g, "ev.setup-time", "measuring harness")
	revised, err := g.AcceptReplan(ctx(), acceptGrant(t, g, "act-accept-4b"), "prop-1")
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	if revised.Revision != 2 || revised.GuardState != GuardActive {
		t.Fatalf("replan did not resume: %+v", revised)
	}
	bound, err := g.CurrentBlockingBoundary(ctx())
	if err != nil || bound == nil || !bound.Cleared {
		t.Fatalf("blocker not reconciled as cleared: %+v (%v)", bound, err)
	}
	allowed, err := g.CurrentAllowedWorkSet(ctx())
	if err != nil || allowed == nil {
		t.Fatalf("allowed work set missing: %v", err)
	}
	if len(allowed.BlockedWork) != 0 || len(allowed.ForbiddenWork) != 0 {
		t.Fatalf("allowed work set still holds blocked work: %+v", allowed)
	}
	if !contains(allowed.DerivationBasis, "recovery_satisfied") {
		t.Fatalf("allowed work set does not explain the recovery: %+v", allowed)
	}
	decision := admitOutcome(t, g, blockedReq("act-blocked-4", 2))
	if decision.Outcome != Allow {
		t.Fatalf("previously blocked work not released after resume: %+v", decision)
	}
}

// 5. A failure at any stage of the acceptance transaction preserves the original Goal, state, blocker
// and allowed work set, and leaves the authority retryable.
func TestReplan05AcceptanceFailureInjection(t *testing.T) {
	for _, stage := range []string{"replan.revision", "replan.decision", "replan.blocker", "replan.resume"} {
		t.Run(stage, func(t *testing.T) {
			g := blockedGuard(t, recoveryEvidenceCondition("ev.setup-time"))
			recordEvidence(t, g, "ev.setup-time", "measuring harness")
			driftToFrozen(t, g)
			proposal := implementationProposal(t, g)
			proposal.ClearBlocker = true
			if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-5"), proposal); err != nil {
				t.Fatalf("propose: %v", err)
			}
			before := snap(t, g)
			grant := acceptGrant(t, g, "act-accept-5-"+stage)
			injectFault(g, stage)
			if _, err := g.AcceptReplan(ctx(), grant, "prop-1"); err == nil {
				t.Fatalf("injected failure at %s was not surfaced", stage)
			}
			assertGoalUntouched(t, g, before, "failed replan acceptance")
			bound, err := g.CurrentBlockingBoundary(ctx())
			if err != nil || bound == nil || bound.Cleared {
				t.Fatalf("blocker cleared by a rolled-back replan: %+v (%v)", bound, err)
			}
			assertFactAbsent(t, g, revisionFactID(slice2GoalID, 2))
			stored, err := g.CurrentReplanProposal(ctx(), "prop-1")
			if err != nil || stored.State != ProposalProposed {
				t.Fatalf("proposal decision committed by a rolled-back replan: %+v (%v)", stored, err)
			}
			if grant.Consumed() {
				t.Fatal("a rolled-back acceptance consumed its authority")
			}
			g.fault = nil
			revised, err := g.AcceptReplan(ctx(), grant, "prop-1")
			if err != nil {
				t.Fatalf("retry with the same authority: %v", err)
			}
			if revised.Revision != 2 || revised.GuardState != GuardActive {
				t.Fatalf("retry did not resume: %+v", revised)
			}
			if !grant.Consumed() {
				t.Fatal("a committed acceptance did not consume its authority")
			}
		})
	}
}

// 6. An accepted replan is fully restored after a restart.
func TestReplan06RestartRestoresAcceptedReplan(t *testing.T) {
	g, dir := frozenGuardInDir(t)
	if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-6"), implementationProposal(t, g)); err != nil {
		t.Fatalf("propose: %v", err)
	}
	if _, err := g.AcceptReplan(ctx(), acceptGrant(t, g, "act-accept-6"), "prop-1"); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if err := g.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	reopened, err := Open(ctx(), dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	current, err := reopened.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("reopen current goal: %v", err)
	}
	if current.Revision != 2 || current.GuardState != GuardActive {
		t.Fatalf("reopen state inconsistent: %+v", current)
	}
	if current.Contract.BlockingBoundary != nextContract().BlockingBoundary {
		t.Fatalf("reopen lost the replanned contract: %+v", current.Contract)
	}
	proposal, err := reopened.CurrentReplanProposal(ctx(), "prop-1")
	if err != nil || proposal.State != ProposalAccepted {
		t.Fatalf("reopen lost the proposal decision: %+v (%v)", proposal, err)
	}
	history, err := reopened.History(ctx())
	if err != nil || len(history) != 2 {
		t.Fatalf("reopen history inconsistent: %+v (%v)", history, err)
	}
}

// 7. After a restart, a rejected or still-proposed replan has not touched the current Goal.
func TestReplan07RestartKeepsRejectedAndProposedFromTouchingCurrent(t *testing.T) {
	t.Run("rejected", func(t *testing.T) {
		g, dir := frozenGuardInDir(t)
		if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-7"), implementationProposal(t, g)); err != nil {
			t.Fatalf("propose: %v", err)
		}
		before := snap(t, g)
		rejected, err := g.RejectReplan(ctx(), rejectGrant(t, g, "act-reject-7"), "prop-1", "not sufficient")
		if err != nil {
			t.Fatalf("reject: %v", err)
		}
		if rejected.State != ProposalRejected || rejected.DecisionReason != "not sufficient" {
			t.Fatalf("unexpected rejection: %+v", rejected)
		}
		assertGoalUntouched(t, g, before, "rejected replan")
		if err := g.Close(); err != nil {
			t.Fatalf("close: %v", err)
		}
		reopened, err := Open(ctx(), dir)
		if err != nil {
			t.Fatalf("reopen: %v", err)
		}
		defer reopened.Close()
		current, err := reopened.CurrentGoal(ctx())
		if err != nil {
			t.Fatalf("current: %v", err)
		}
		if current.Revision != 1 || current.GuardState != GuardFrozenReplanRequired {
			t.Fatalf("rejected replan changed the goal: %+v", current)
		}
		proposal, err := reopened.CurrentReplanProposal(ctx(), "prop-1")
		if err != nil || proposal.State != ProposalRejected {
			t.Fatalf("reopen lost the rejection: %+v (%v)", proposal, err)
		}
	})

	t.Run("proposed", func(t *testing.T) {
		g, dir := frozenGuardInDir(t)
		if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-7b"), implementationProposal(t, g)); err != nil {
			t.Fatalf("propose: %v", err)
		}
		before := snap(t, g)
		if err := g.Close(); err != nil {
			t.Fatalf("close: %v", err)
		}
		reopened, err := Open(ctx(), dir)
		if err != nil {
			t.Fatalf("reopen: %v", err)
		}
		defer reopened.Close()
		after := snap(t, reopened)
		if after != before {
			t.Fatalf("an open proposal changed the goal across restart: %+v -> %+v", before, after)
		}
		proposal, err := reopened.CurrentReplanProposal(ctx(), "prop-1")
		if err != nil || proposal.State != ProposalProposed {
			t.Fatalf("reopen lost the open proposal: %+v (%v)", proposal, err)
		}
	})
}

// 19. An authority issued under the pre-replan revision/state is invalid after resume.
func TestReplan19PreReplanGrantIsInvalidAfterResume(t *testing.T) {
	g := frozenGuard(t)
	spare := proposeGrant(t, g, "act-spare-19")
	if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-19"), implementationProposal(t, g)); err != nil {
		t.Fatalf("propose: %v", err)
	}
	if _, err := g.AcceptReplan(ctx(), acceptGrant(t, g, "act-accept-19"), "prop-1"); err != nil {
		t.Fatalf("accept: %v", err)
	}
	// the spare authority was issued for revision 1 / FROZEN, so it is stale now
	if _, err := g.ProposeReplan(ctx(), spare, implementationProposal(t, g)); !errors.Is(err, ErrStaleAuthority) {
		t.Fatalf("expected ErrStaleAuthority for a pre-replan authority, got %v", err)
	}
	if spare.Consumed() {
		t.Fatal("a stale authority was consumed by a refused mutation")
	}
	// a fresh authority for the current revision works normally
	fresh := mutationGrant(t, g, "act-fresh-19", MutationGuardState)
	if _, err := g.MutateGuardState(ctx(), fresh, GuardFrozenReplanRequired, []string{"re-freeze"}); err != nil {
		t.Fatalf("fresh authority should work after resume: %v", err)
	}
}

// 20. Ordinary deterministic replan transitions need no Human "continue".
func TestReplan20DeterministicTransitionsNeedNoHuman(t *testing.T) {
	g := frozenGuard(t)
	propose := admissionForMutation(t, g, "act-propose-20", MutationReplanPropose)
	if propose.Outcome != Allow {
		t.Fatalf("proposing a candidate plan required non-deterministic authority: %+v", propose)
	}
	if _, err := g.ProposeReplan(ctx(), propose.Grant, implementationProposal(t, g)); err != nil {
		t.Fatalf("propose: %v", err)
	}
	accept := admissionForMutation(t, g, "act-accept-20", MutationReplanAccept)
	if accept.Outcome != Allow {
		t.Fatalf("accepting an implementation-only replan required Human authority: %+v", accept)
	}
	revised, err := g.AcceptReplan(ctx(), accept.Grant, "prop-1")
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	if revised.GuardState != GuardActive {
		t.Fatalf("resume did not happen deterministically: %+v", revised)
	}
}

// The one thing that does escalate: a scope/boundary-changing replan.
func TestReplanScopeChangeRequiresHumanAuthority(t *testing.T) {
	g := frozenGuard(t)
	proposal := implementationProposal(t, g)
	proposal.NextContract = scopeChangingContract()
	proposal.ScopeChange = true
	if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-scope"), proposal); err != nil {
		t.Fatalf("propose: %v", err)
	}
	// the request must declare the scope change, and then admission escalates instead of authorizing
	req := AdmissionRequest{ActionID: "act-accept-scope", GoalID: slice2GoalID, ExpectedRevision: 1,
		MutationClass: MutationReplanAccept, ChangesScope: true, MutatesWorkspace: true}
	decision := admitOutcome(t, g, req)
	if decision.Outcome != HumanAuthorityRequired {
		t.Fatalf("a scope-changing replan was self-authorized: %+v", decision)
	}
	if decision.Grant != nil {
		t.Fatal("a non-ALLOW decision issued a mutation authority")
	}
	before := snap(t, g)
	// even with an authority minted through a request that understated the change, the guard refuses
	if _, err := g.AcceptReplan(ctx(), acceptGrant(t, g, "act-accept-scope-lying"), "prop-1"); !errors.Is(err, ErrScopeChangeNotAuthorized) {
		t.Fatalf("expected ErrScopeChangeNotAuthorized, got %v", err)
	}
	assertGoalUntouched(t, g, before, "refused scope-changing replan")
}

// A proposal may not understate its own scope change.
func TestReplanProposalCannotUnderstateScopeChange(t *testing.T) {
	g := frozenGuard(t)
	before := snap(t, g)
	proposal := implementationProposal(t, g)
	proposal.NextContract = scopeChangingContract()
	proposal.ScopeChange = false
	if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-lying"), proposal); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("expected ErrInvalidRequest for an understated scope change, got %v", err)
	}
	assertGoalUntouched(t, g, before, "understated scope change")
	if _, err := g.CurrentReplanProposal(ctx(), "prop-1"); !errors.Is(err, ErrProposalNotFound) {
		t.Fatal("a refused proposal was persisted")
	}
}

// A proposal is only meaningful while the guard is frozen, and it must be based on the current revision.
func TestReplanRequiresFrozenAndCurrentBase(t *testing.T) {
	g := bootstrapped(t)
	before := snap(t, g)
	if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-active"), implementationProposal(t, g)); !errors.Is(err, ErrNotFrozen) {
		t.Fatalf("expected ErrNotFrozen, got %v", err)
	}
	assertGoalUntouched(t, g, before, "proposal while active")

	stale := implementationProposal(t, g)
	stale.BaseRevision = 7
	driftToFrozen(t, g)
	if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-stale"), stale); !errors.Is(err, ErrStaleAuthority) {
		t.Fatalf("expected ErrStaleAuthority for a stale base revision, got %v", err)
	}
	if _, err := g.CurrentReplanProposal(ctx(), "prop-1"); !errors.Is(err, ErrProposalNotFound) {
		t.Fatal("a stale proposal was persisted")
	}
}

// A proposal based on a superseded revision cannot be accepted after a later replan.
func TestReplanStaleProposalRefusedAfterLaterReplan(t *testing.T) {
	g := frozenGuard(t)
	if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-first"), implementationProposal(t, g)); err != nil {
		t.Fatalf("propose: %v", err)
	}
	if _, err := g.AcceptReplan(ctx(), acceptGrant(t, g, "act-accept-first"), "prop-1"); err != nil {
		t.Fatalf("accept: %v", err)
	}
	// rev2 → freeze again → a second proposal for rev2
	driftToFrozen(t, g)
	second := implementationProposal(t, g)
	second.ProposalID = "prop-2"
	if _, err := g.ProposeReplan(ctx(), proposeGrant(t, g, "act-propose-second"), second); err != nil {
		t.Fatalf("propose second: %v", err)
	}
	if _, err := g.AcceptReplan(ctx(), acceptGrant(t, g, "act-accept-second"), "prop-2"); err != nil {
		t.Fatalf("accept second: %v", err)
	}
	// prop-1 is already decided, so it can never be replayed
	if _, err := g.AcceptReplan(ctx(), acceptGrant(t, g, "act-accept-replay"), "prop-1"); !errors.Is(err, ErrProposalNotOpen) {
		t.Fatalf("expected ErrProposalNotOpen for a decided proposal, got %v", err)
	}
}
