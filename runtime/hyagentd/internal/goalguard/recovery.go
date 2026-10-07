package goalguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Slice 2 (#121 B): deterministic recovery-condition evaluation.
//
// Authority: Internal Architecture V3 §11 (`recovery_condition`), Detailed Design V2 §7 (resolution
// condition, "获取解除 blocker 所需 Evidence"), Product Design V5 §13 (what is blocked, what may
// continue, which evidence may be stale, what needs re-authorization).
//
// The representation is deliberately the smallest typed union that can be decided from durable facts:
// no policy DSL, no expression language, no model judgement. Anything the guard cannot decide
// mechanically — an unknown kind, a missing condition, an authority decision — evaluates to UNKNOWN and
// keeps the affected work fail-closed.

var (
	ErrNoBlocker           = errors.New("goalguard: no current blocking boundary")
	ErrRecoveryUnsatisfied = errors.New("goalguard: recovery condition is not satisfied")
	ErrBlockerAlreadyClear = errors.New("goalguard: current blocker is already cleared")
)

// RecoveryConditionKind is the finite set of deterministically evaluable condition kinds.
type RecoveryConditionKind string

const (
	// RecoveryRequiredEvidence is satisfied when every listed evidence identity has a current,
	// provenance-valid record bound to the current Goal revision.
	RecoveryRequiredEvidence RecoveryConditionKind = "REQUIRED_EVIDENCE"
	// RecoveryAuthorityDecision is never satisfied automatically: it marks a blocker whose removal
	// requires an explicit authority decision, so evaluation returns UNKNOWN and affected work stays
	// fail-closed for the guard.
	RecoveryAuthorityDecision RecoveryConditionKind = "AUTHORITY_DECISION"
)

// RecoveryCondition is the structured recovery condition of one blocker.
type RecoveryCondition struct {
	Kind             RecoveryConditionKind `json:"kind"`
	RequiredEvidence []string              `json:"required_evidence,omitempty"`
	Description      string                `json:"description,omitempty"`
}

// RecoveryStatus is the deterministic result of evaluating a recovery condition.
type RecoveryStatus string

const (
	RecoverySatisfied   RecoveryStatus = "SATISFIED"
	RecoveryUnsatisfied RecoveryStatus = "UNSATISFIED"
	// RecoveryUnknown means "not decidable from durable facts or not currently evaluable". It is never
	// treated as satisfied: affected work stays fail-closed.
	RecoveryUnknown RecoveryStatus = "UNKNOWN"
)

// RecoveryStatus reports the deterministic recovery status of the current blocker (read-only).
func (g *Guard) RecoveryStatus(ctx context.Context) (RecoveryStatus, []string, error) {
	current, err := g.currentGoal(ctx, g.store)
	if err != nil {
		return RecoveryUnknown, nil, err
	}
	bound, err := g.currentBlockingBoundary(ctx, g.store, current)
	if err != nil {
		return RecoveryUnknown, nil, err
	}
	return g.recoveryStatusFor(ctx, g.store, current, bound)
}

// recoveryStatusFor evaluates the condition through the caller's reader, so it can be evaluated inside
// the same transaction that would consume the result.
func (g *Guard) recoveryStatusFor(ctx context.Context, r factReader, current CurrentGoal,
	bound *BlockingBoundary) (RecoveryStatus, []string, error) {
	if bound == nil || bound.Cleared {
		return RecoverySatisfied, []string{"no active blocker"}, nil
	}
	if bound.Recovery == nil {
		return RecoveryUnknown, []string{"blocker has no structured recovery condition"}, nil
	}
	switch bound.Recovery.Kind {
	case RecoveryRequiredEvidence:
		if len(bound.Recovery.RequiredEvidence) == 0 {
			return RecoveryUnknown, []string{"recovery condition declares no required evidence"}, nil
		}
		var reasons []string
		for _, id := range bound.Recovery.RequiredEvidence {
			code, err := g.evidenceValidity(ctx, r, current, id, nil)
			if err != nil {
				return RecoveryUnknown, nil, err
			}
			if code != "" {
				reasons = append(reasons, fmt.Sprintf("%s: evidence %s", code, id))
			}
		}
		if len(reasons) > 0 {
			return RecoveryUnsatisfied, reasons, nil
		}
		return RecoverySatisfied, append([]string{"required evidence present for"}, bound.Recovery.RequiredEvidence...), nil
	case RecoveryAuthorityDecision:
		return RecoveryUnknown, []string{"recovery requires an explicit authority decision"}, nil
	default:
		return RecoveryUnknown, []string{"unknown recovery condition kind: " + string(bound.Recovery.Kind)}, nil
	}
}

// ClearBlocker removes or shrinks the current blocker once its recovery condition is satisfied. It is a
// governed mutation (`blocking.recovery`): the authority comes from admission, and the boundary and the
// re-derived allowed work set are written in one transaction.
//
// `next == nil` clears the blocker (append-only: the same blocker identity is rewritten as cleared);
// a non-nil `next` shrinks it, which is how partial recovery is expressed. An unsatisfied or unknown
// recovery condition refuses the transition with zero side effect.
func (g *Guard) ClearBlocker(ctx context.Context, grant *Grant, next *BlockingBoundary) (AllowedWorkSet, error) {
	var result AllowedWorkSet
	err := g.withGovernedMutation(ctx, grant, MutationBlockingRecovery, func(tx factWriter, current CurrentGoal) error {
		bound, err := g.currentBlockingBoundary(ctx, tx, current)
		if err != nil {
			return err
		}
		if bound == nil {
			return ErrNoBlocker
		}
		if bound.Cleared {
			return ErrBlockerAlreadyClear
		}
		status, reasons, err := g.recoveryStatusFor(ctx, tx, current, bound)
		if err != nil {
			return err
		}
		if status != RecoverySatisfied {
			return fmt.Errorf("%w: %s (%v)", ErrRecoveryUnsatisfied, status, reasons)
		}
		updated := *bound
		if next != nil {
			updated = *next
			updated.BlockerID = bound.BlockerID
			updated.BlockerType = bound.BlockerType
		} else {
			updated.Cleared = true
			updated.AffectedWork = nil
			updated.ForbiddenExpansion = nil
			updated.BlockedOutcome = ""
		}
		allowed, err := g.setBlockingBoundaryInternal(ctx, tx, current, updated)
		if err != nil {
			return err
		}
		result = allowed
		return nil
	})
	if err != nil {
		return AllowedWorkSet{}, err
	}
	return result, nil
}

// currentBlockingBoundary reads the blocking boundary through the caller's reader.
func (g *Guard) currentBlockingBoundary(ctx context.Context, r factReader, current CurrentGoal) (*BlockingBoundary, error) {
	fact, err := r.CurrentFact(ctx, KindBlockingBoundary, current.GoalID, g.scope)
	if err != nil {
		return nil, nil
	}
	var bound BlockingBoundary
	if err := json.Unmarshal(fact.Payload, &bound); err != nil {
		return nil, err
	}
	return &bound, nil
}

// allowedWorkSetFor derives the allowed work set from one blocking boundary (Detailed Design V2 §7).
// A cleared boundary restores the still-allowed work as the whole allowed set; the derivation basis
// records that recovery was satisfied, so the projection explains itself.
func allowedWorkSetFor(bound BlockingBoundary) AllowedWorkSet {
	allowed := AllowedWorkSet{
		AllowedWork:     append([]string(nil), bound.StillAllowedWork...),
		DerivationBasis: []string{"goal_contract", "blocking_boundary", "dependencies", "authority"},
		RecordedAt:      time.Now().UTC(),
	}
	if !bound.Cleared {
		allowed.ForbiddenWork = append([]string(nil), bound.ForbiddenExpansion...)
		allowed.BlockedWork = append([]string(nil), bound.AffectedWork...)
		return allowed
	}
	allowed.DerivationBasis = append(allowed.DerivationBasis, "recovery_satisfied")
	return allowed
}

// blockedWorkGate reports whether a request targets work the current blocker holds closed, and whether
// that is allowed to proceed. It is the deterministic "affected work only" rule of Slice 2: unrelated
// work is never affected, and a satisfied recovery condition releases exactly the affected classes.
func (g *Guard) blockedWorkGate(ctx context.Context, r factReader, current CurrentGoal, req AdmissionRequest,
	bound *BlockingBoundary) (string, []string, error) {
	if bound == nil || bound.Cleared || req.ReadOnly || req.MutationClass != "" {
		return "", nil, nil
	}
	if !contains(bound.AffectedWork, req.ActionClass) {
		return "", nil, nil
	}
	status, reasons, err := g.recoveryStatusFor(ctx, r, current, bound)
	if err != nil {
		return "", nil, err
	}
	// Work is released by reconciling the boundary (the governed recovery transition), never by
	// evaluating the condition alone: a projection that still lists the class as blocked must not admit
	// it, otherwise the durable Allowed Work Set and the admission decision would disagree.
	return string(status), append([]string{
		"affected work stays closed until the blocker is cleared or shrunk"}, reasons...), nil
}
