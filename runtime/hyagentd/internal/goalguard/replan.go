package goalguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Slice 2 (#121 A/C): explicit replan, and resume from FROZEN_REPLAN_REQUIRED.
//
// Authority: Detailed Design V2 §9 steps 5–8 (implementation-only → Owner replan/REWORK; contract
// change → candidate contract revision; escalate to Human only when authority requires it; resume after
// the new plan passes admission), Architecture V3 §13 (replan → re-admit legal work → resume, with an
// explicit list of what must escalate to Human), Product Design V5 §11/§13.
//
// This is deliberately *not* a planner and not an automatic replanning engine. The guard never invents
// a plan: a caller proposes a concrete next contract, and the proposal carries no authority at all.
// Only an ALLOW admission decision for the `replan.accept` mutation class plus a Grant can turn a
// proposal into the next Goal revision.

var (
	ErrNotFrozen                = errors.New("goalguard: replan requires the guard to be FROZEN_REPLAN_REQUIRED")
	ErrProposalNotFound         = errors.New("goalguard: replan proposal not found")
	ErrProposalNotOpen          = errors.New("goalguard: replan proposal is not in PROPOSED state")
	ErrScopeChangeNotAuthorized = errors.New("goalguard: a scope/boundary-changing replan is not self-authorizable")
)

// ProposalState is the lifecycle of a replan proposal. Only PROPOSED is a candidate; ACCEPTED/REJECTED
// are durable decisions that keep the proposal auditable.
type ProposalState string

const (
	ProposalProposed ProposalState = "PROPOSED"
	ProposalAccepted ProposalState = "ACCEPTED"
	ProposalRejected ProposalState = "REJECTED"
)

// ReplanProposal is the durable, non-authorizing proposal for the next Goal revision.
type ReplanProposal struct {
	ProposalID   string       `json:"proposal_id"`
	GoalID       string       `json:"goal_id"`
	BaseRevision int64        `json:"base_revision"`
	NextContract GoalContract `json:"next_contract"`
	Trigger      string       `json:"trigger"`
	Rationale    string       `json:"rationale"`
	// ScopeChange declares whether the proposed contract changes scope/boundary/invariants. It is
	// recomputed and cross-checked by the guard against the base revision, so a proposal cannot lie
	// about it to look implementation-only.
	ScopeChange   bool `json:"scope_change"`
	RequiresHuman bool `json:"requires_human"`
	// ClearBlocker asks the acceptance transition to clear the current blocker in the same logical
	// transaction, which is how a replan also performs the recovery step of Detailed Design V2 §9.
	ClearBlocker   bool          `json:"clear_blocker,omitempty"`
	State          ProposalState `json:"state"`
	ProposedAt     time.Time     `json:"proposed_at"`
	DecidedAt      time.Time     `json:"decided_at,omitempty"`
	DecisionReason string        `json:"decision_reason,omitempty"`
	FactID         string        `json:"-"`
}

// ProposeReplan records a candidate next Goal revision. It is a governed mutation
// (`replan.propose`), so even writing a candidate needs admission authority; it writes only a candidate
// fact: the current Goal revision, guard state, blocker and allowed work set are untouched, so a
// proposal can never become an authorization. Admitting a `replan.propose` intent is the deterministic
// escape path that stays reachable while the guard is frozen.
func (g *Guard) ProposeReplan(ctx context.Context, grant *Grant, proposal ReplanProposal) (ReplanProposal, error) {
	if proposal.ProposalID == "" {
		return ReplanProposal{}, fmt.Errorf("%w: proposal id is required", ErrInvalidRequest)
	}
	if proposal.NextContract.ExpectedOutcome == "" {
		return ReplanProposal{}, fmt.Errorf("%w: proposed contract needs an expected outcome (TPR-GOAL-006)", ErrInvalidContract)
	}
	if proposal.BaseRevision == 0 {
		return ReplanProposal{}, fmt.Errorf("%w: base revision is required (the proposal must name the revision it was derived from)",
			ErrInvalidRequest)
	}
	var result ReplanProposal
	err := g.withGovernedMutation(ctx, grant, MutationReplanPropose, func(tx factWriter, current CurrentGoal) error {
		if current.GuardState != GuardFrozenReplanRequired {
			return ErrNotFrozen
		}
		if proposal.BaseRevision != current.Revision {
			return fmt.Errorf("%w: proposal base %d, current %d", ErrStaleAuthority, proposal.BaseRevision, current.Revision)
		}
		// The declared scope change is derived, not trusted: a proposal may not understate it to look
		// like an implementation-only plan.
		derived := contractChangesScope(current.Contract, proposal.NextContract)
		if derived != proposal.ScopeChange {
			return fmt.Errorf("%w: declared scope_change=%v but the proposed contract implies %v",
				ErrInvalidRequest, proposal.ScopeChange, derived)
		}
		proposal.GoalID = current.GoalID
		proposal.BaseRevision = current.Revision
		proposal.State = ProposalProposed
		proposal.ProposedAt = time.Now().UTC()
		proposal.DecidedAt = time.Time{}
		proposal.DecisionReason = ""
		payload, err := json.Marshal(proposal)
		if err != nil {
			return err
		}
		prov, err := provenance(KindReplanProposal, map[string]any{"goal_id": current.GoalID,
			"proposal_id": proposal.ProposalID, "base_revision": current.Revision,
			"scope_change": proposal.ScopeChange, "state": string(ProposalProposed)})
		if err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindReplanProposal, proposal.ProposalID, g.scope, factstore.Fact{
			ID:   proposalFactID(current.GoalID, proposal.ProposalID, current.Revision, ProposalProposed),
			Type: KindReplanProposal, Subject: current.GoalID, Scope: g.scope,
			Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
		}, nil); err != nil {
			return err
		}
		result = proposal
		// The proposal fact is the only write, but the governed mutation still proves that the current
		// Goal was not touched: re-read it inside the transaction.
		after, err := g.currentGoal(ctx, tx)
		if err != nil {
			return err
		}
		if after.Revision != current.Revision || after.FactID != current.FactID || after.GuardState != current.GuardState {
			return fmt.Errorf("%w: proposal mutated the current goal", ErrInvalidRequest)
		}
		return nil
	})
	if err != nil {
		return ReplanProposal{}, err
	}
	return result, nil
}

// AcceptReplan turns an authorized proposal into the next Goal revision and resumes the guard
// (FROZEN_REPLAN_REQUIRED → ACTIVE). The revision, the proposal decision, the guard state, the blocker
// reconciliation and the allowed work set are written in one factstore transaction (Slice 2 #121 C), so
// no half-resumed state is observable — not even after a restart.
func (g *Guard) AcceptReplan(ctx context.Context, grant *Grant, proposalID string) (CurrentGoal, error) {
	var result CurrentGoal
	err := g.withGovernedMutation(ctx, grant, MutationReplanAccept, func(tx factWriter, current CurrentGoal) error {
		proposal, err := g.currentProposal(ctx, tx, proposalID)
		if err != nil {
			return err
		}
		if proposal.State != ProposalProposed {
			return fmt.Errorf("%w: state=%s", ErrProposalNotOpen, proposal.State)
		}
		if current.GuardState != GuardFrozenReplanRequired {
			return ErrNotFrozen
		}
		if proposal.GoalID != current.GoalID || proposal.BaseRevision != current.Revision {
			return fmt.Errorf("%w: proposal is based on goal %s rev %d", ErrStaleAuthority,
				proposal.GoalID, proposal.BaseRevision)
		}
		if contractChangesScope(current.Contract, proposal.NextContract) {
			// Accepted Product/Architecture semantics: a scope/boundary change is not self-authorizable
			// by the deterministic guard path (Product Design V5 §11; Detailed Design V2 §9 step 7).
			return fmt.Errorf("%w: %s", ErrScopeChangeNotAuthorized, "scope/boundary change requires Human authority")
		}
		if err := g.failAt("replan.revision"); err != nil {
			return err
		}
		next := current.Revision + 1
		if err := g.resolveGoalRevision(ctx, tx, current.GoalID, next, proposal.NextContract,
			current.FactID, current.Revision); err != nil {
			return err
		}
		if err := g.failAt("replan.decision"); err != nil {
			return err
		}
		if err := g.writeProposalDecision(ctx, tx, proposal, ProposalAccepted, "accepted via admission authority"); err != nil {
			return err
		}
		if err := g.failAt("replan.blocker"); err != nil {
			return err
		}
		if err := g.reconcileBlocker(ctx, tx, current, proposal); err != nil {
			return err
		}
		if err := g.failAt("replan.resume"); err != nil {
			return err
		}
		if err := g.writeGuardStateProvenance(ctx, tx, current.GoalID, next, GuardActive, nil,
			"resume after authorized replan"); err != nil {
			return err
		}
		after, err := g.currentGoal(ctx, tx)
		if err != nil {
			return err
		}
		result = after
		return nil
	})
	if err != nil {
		return CurrentGoal{}, err
	}
	return result, nil
}

// RejectReplan records a durable rejection. The current Goal, guard state, blocker and allowed work set
// are untouched: a rejected replan never rewrites the goal, and the guard stays frozen until a proposal
// is accepted.
func (g *Guard) RejectReplan(ctx context.Context, grant *Grant, proposalID, reason string) (ReplanProposal, error) {
	var result ReplanProposal
	err := g.withGovernedMutation(ctx, grant, MutationReplanReject, func(tx factWriter, current CurrentGoal) error {
		proposal, err := g.currentProposal(ctx, tx, proposalID)
		if err != nil {
			return err
		}
		if proposal.State != ProposalProposed {
			return fmt.Errorf("%w: state=%s", ErrProposalNotOpen, proposal.State)
		}
		if proposal.GoalID != current.GoalID || proposal.BaseRevision != current.Revision {
			return fmt.Errorf("%w: proposal is based on goal %s rev %d", ErrStaleAuthority,
				proposal.GoalID, proposal.BaseRevision)
		}
		if err := g.writeProposalDecision(ctx, tx, proposal, ProposalRejected, reason); err != nil {
			return err
		}
		after, err := g.currentGoal(ctx, tx)
		if err != nil {
			return err
		}
		if after.Revision != current.Revision || after.FactID != current.FactID || after.GuardState != current.GuardState {
			return fmt.Errorf("%w: rejection mutated the current goal", ErrInvalidRequest)
		}
		result = proposal
		result.State = ProposalRejected
		result.DecisionReason = reason
		result.DecidedAt = time.Now().UTC()
		return nil
	})
	if err != nil {
		return ReplanProposal{}, err
	}
	return result, nil
}

// CurrentReplanProposal returns the durable proposal for one identity, if any (restart-safe).
func (g *Guard) CurrentReplanProposal(ctx context.Context, proposalID string) (*ReplanProposal, error) {
	proposal, err := g.currentProposal(ctx, g.store, proposalID)
	if err != nil {
		return nil, err
	}
	return &proposal, nil
}

func (g *Guard) currentProposal(ctx context.Context, r factReader, proposalID string) (ReplanProposal, error) {
	if proposalID == "" {
		return ReplanProposal{}, fmt.Errorf("%w: proposal id is required", ErrInvalidRequest)
	}
	fact, err := r.CurrentFact(ctx, KindReplanProposal, proposalID, g.scope)
	if err != nil {
		return ReplanProposal{}, ErrProposalNotFound
	}
	var proposal ReplanProposal
	if err := json.Unmarshal(fact.Payload, &proposal); err != nil {
		return ReplanProposal{}, err
	}
	proposal.FactID = fact.ID
	return proposal, nil
}

func proposalFactID(goalID, proposalID string, baseRevision int64, state ProposalState) string {
	return fmt.Sprintf("goal:%s:replan:%s:rev:%d:%s", goalID, proposalID, baseRevision, state)
}

// writeProposalDecision appends the accepted/rejected proposal state as a new durable fact for the same
// proposal identity (append-only: the candidate fact stays readable in history).
func (g *Guard) writeProposalDecision(ctx context.Context, w factWriter, proposal ReplanProposal,
	state ProposalState, reason string) error {
	proposal.State = state
	proposal.DecidedAt = time.Now().UTC()
	proposal.DecisionReason = reason
	payload, err := json.Marshal(proposal)
	if err != nil {
		return err
	}
	prov, err := provenance(KindReplanProposal, map[string]any{"goal_id": proposal.GoalID,
		"proposal_id": proposal.ProposalID, "base_revision": proposal.BaseRevision,
		"state": string(state), "reason": reason})
	if err != nil {
		return err
	}
	return w.ResolveCurrentFact(ctx, KindReplanProposal, proposal.ProposalID, g.scope, factstore.Fact{
		ID:   proposalFactID(proposal.GoalID, proposal.ProposalID, proposal.BaseRevision, state),
		Type: KindReplanProposal, Subject: proposal.GoalID, Scope: g.scope,
		Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
	}, nil)
}

// reconcileBlocker re-derives the allowed work set for the new revision and, when the proposal asks for
// it, clears or shrinks the blocker. It never resolves a blocker whose recovery condition is not
// satisfied: a replan may not silently declare a blocker gone.
func (g *Guard) reconcileBlocker(ctx context.Context, w factWriter, current CurrentGoal, proposal ReplanProposal) error {
	bound, err := g.currentBlockingBoundary(ctx, w, current)
	if err != nil {
		return err
	}
	if bound == nil {
		return nil
	}
	updated := *bound
	if proposal.ClearBlocker {
		status, reasons, err := g.recoveryStatusFor(ctx, w, current, bound)
		if err != nil {
			return err
		}
		if status != RecoverySatisfied {
			return fmt.Errorf("%w: cannot clear blocker during replan: %s (%v)",
				ErrRecoveryUnsatisfied, status, reasons)
		}
		updated.Cleared = true
		updated.AffectedWork = nil
		updated.ForbiddenExpansion = nil
		updated.BlockedOutcome = ""
	}
	_, err = g.setBlockingBoundaryInternal(ctx, w, current, updated)
	return err
}

// contractChangesScope reports whether the next contract changes what the accepted authority reserves to
// Human: scope, out-of-scope, invariants or the Human decision list (Product Design V5 §11).
func contractChangesScope(base, next GoalContract) bool {
	return !sameStrings(base.Scope, next.Scope) || !sameStrings(base.OutOfScope, next.OutOfScope) ||
		!sameStrings(base.Invariants, next.Invariants) || !sameStrings(base.HumanDecisions, next.HumanDecisions)
}

func sameStrings(a, b []string) bool {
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
