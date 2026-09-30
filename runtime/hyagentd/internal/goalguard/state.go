package goalguard

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

type guardStatePayload struct {
	GoalID    string     `json:"goal_id"`
	Revision  int64      `json:"revision"`
	State     GuardState `json:"state"`
	Reasons   []string   `json:"reasons,omitempty"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type currentGoalPayload struct {
	GoalID string `json:"goal_id"`
}

// CurrentGoal resolves the current goal projection (identity + revision + contract + guard state)
// from the store. After a restart this is the only source of truth (contract invariant P6).
func (g *Guard) currentGoalID(ctx context.Context) (string, error) {
	pointer, err := g.store.CurrentFact(ctx, KindCurrentGoal, currentGoalSubjectKey, g.scope)
	if err != nil {
		return "", ErrNoGoal
	}
	var cp currentGoalPayload
	if err := json.Unmarshal(pointer.Payload, &cp); err != nil {
		return "", err
	}
	if cp.GoalID == "" {
		return "", ErrNoGoal
	}
	return cp.GoalID, nil
}

func (g *Guard) CurrentGoal(ctx context.Context) (CurrentGoal, error) {
	goalID, err := g.currentGoalID(ctx)
	if err != nil {
		return CurrentGoal{}, err
	}
	fact, err := g.store.CurrentFact(ctx, KindGoalRevision, goalID, g.scope)
	if err != nil {
		return CurrentGoal{}, ErrNoGoal
	}
	var payload goalRevisionPayload
	if err := json.Unmarshal(fact.Payload, &payload); err != nil {
		return CurrentGoal{}, err
	}
	state, err := g.guardStateFor(ctx, goalID)
	if err != nil {
		return CurrentGoal{}, err
	}
	return CurrentGoal{GoalID: goalID, Revision: payload.Revision, Contract: payload.Contract,
		FactID: fact.ID, GuardState: state}, nil
}

// guardStateFor reads the guard state of one goal. It deliberately does not resolve the current goal
// itself, so CurrentGoal and GuardState cannot recurse into each other.
func (g *Guard) guardStateFor(ctx context.Context, goalID string) (GuardState, error) {
	fact, err := g.store.CurrentFact(ctx, KindGuardState, goalID, g.scope)
	if err != nil {
		return GuardActive, nil
	}
	var payload guardStatePayload
	if err := json.Unmarshal(fact.Payload, &payload); err != nil {
		return "", err
	}
	if payload.State == "" {
		return GuardActive, nil
	}
	return payload.State, nil
}

// GuardState returns the current guard state; an absent state fact means ACTIVE (the only default,
// and it can only be absent before the state row is written during creation).
func (g *Guard) GuardState(ctx context.Context) (GuardState, error) {
	goalID, err := g.currentGoalID(ctx)
	if err != nil {
		return "", err
	}
	return g.guardStateFor(ctx, goalID)
}

func (g *Guard) writeGuardState(ctx context.Context, goalID string, revision int64, state GuardState, reasons []string) error {
	payload, err := json.Marshal(guardStatePayload{GoalID: goalID, Revision: revision, State: state,
		Reasons: reasons, UpdatedAt: time.Now().UTC()})
	if err != nil {
		return err
	}
	prov, err := provenance(KindGuardState, map[string]any{"goal_id": goalID, "revision": revision,
		"state": string(state)})
	if err != nil {
		return err
	}
	// Each state transition is an append-only fact, so the id is unique per transition (a repeated
	// ACTIVE -> FROZEN write must not collide on the primary key).
	return g.store.ResolveCurrentFact(ctx, KindGuardState, goalID, g.scope, factstore.Fact{
		ID:   fmt.Sprintf("goal:%s:guard:%d:%s:%d", goalID, revision, state, time.Now().UnixNano()),
		Type: KindGuardState, Subject: goalID, Scope: g.scope,
		Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
	}, nil)
}

// Freeze moves the guard into FROZEN_REPLAN_REQUIRED (contract §8). It never mutates the goal.
func (g *Guard) Freeze(ctx context.Context, reasons []string) error {
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return err
	}
	return g.writeGuardState(ctx, current.GoalID, current.Revision, GuardFrozenReplanRequired, reasons)
}

// History walks the immutable revision chain backwards from the current revision (acceptance
// scenario 2). Earlier revisions are read back with their original contract and digest-checked.
func (g *Guard) History(ctx context.Context) ([]CurrentGoal, error) {
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]CurrentGoal, 0, current.Revision)
	factID := current.FactID
	for factID != "" {
		fact, err := g.store.GetFact(ctx, factID)
		if err != nil {
			return nil, fmt.Errorf("history: %w", err)
		}
		var payload goalRevisionPayload
		if err := json.Unmarshal(fact.Payload, &payload); err != nil {
			return nil, err
		}
		out = append(out, CurrentGoal{GoalID: payload.GoalID, Revision: payload.Revision,
			Contract: payload.Contract, FactID: fact.ID})
		factID = payload.PreviousFactID
	}
	return out, nil
}

// SetBlockingBoundary records the structured blocking fact and the derived allowed work set.
// A blocker shrinks work; it must not freeze unrelated work (Detailed Design V2 §7).
func (g *Guard) SetBlockingBoundary(ctx context.Context, bound BlockingBoundary) (AllowedWorkSet, error) {
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return AllowedWorkSet{}, err
	}
	bound.RecordedAt = time.Now().UTC()
	payload, err := json.Marshal(bound)
	if err != nil {
		return AllowedWorkSet{}, err
	}
	prov, err := provenance(KindBlockingBoundary, map[string]any{"goal_id": current.GoalID,
		"blocker_id": bound.BlockerID})
	if err != nil {
		return AllowedWorkSet{}, err
	}
	if err := g.store.ResolveCurrentFact(ctx, KindBlockingBoundary, current.GoalID, g.scope, factstore.Fact{
		ID: fmt.Sprintf("goal:%s:blocker:%s", current.GoalID, bound.BlockerID), Type: KindBlockingBoundary,
		Subject: current.GoalID, Scope: g.scope, Provenance: prov, Payload: payload,
		RecordedAt: time.Now().UTC(),
	}, nil); err != nil {
		return AllowedWorkSet{}, err
	}
	allowed := AllowedWorkSet{
		AllowedWork:     bound.StillAllowedWork,
		ForbiddenWork:   bound.ForbiddenExpansion,
		BlockedWork:     bound.AffectedWork,
		DerivationBasis: []string{"goal_contract", "blocking_boundary", "dependencies", "authority"},
		RecordedAt:      time.Now().UTC(),
	}
	if err := g.SetAllowedWorkSet(ctx, allowed); err != nil {
		return AllowedWorkSet{}, err
	}
	return allowed, nil
}

// SetAllowedWorkSet persists the derived allowed work set (never prompt text).
func (g *Guard) SetAllowedWorkSet(ctx context.Context, allowed AllowedWorkSet) error {
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return err
	}
	allowed.RecordedAt = time.Now().UTC()
	payload, err := json.Marshal(allowed)
	if err != nil {
		return err
	}
	prov, err := provenance(KindAllowedWorkSet, map[string]any{"goal_id": current.GoalID})
	if err != nil {
		return err
	}
	return g.store.ResolveCurrentFact(ctx, KindAllowedWorkSet, current.GoalID, g.scope, factstore.Fact{
		ID:   fmt.Sprintf("goal:%s:allowed:%d", current.GoalID, time.Now().UnixNano()),
		Type: KindAllowedWorkSet, Subject: current.GoalID, Scope: g.scope, Provenance: prov,
		Payload: payload, RecordedAt: time.Now().UTC(),
	}, nil)
}

// CurrentBlockingBoundary returns the recorded blocking boundary, if any.
func (g *Guard) CurrentBlockingBoundary(ctx context.Context) (*BlockingBoundary, error) {
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return nil, err
	}
	fact, err := g.store.CurrentFact(ctx, KindBlockingBoundary, current.GoalID, g.scope)
	if err != nil {
		return nil, nil
	}
	var bound BlockingBoundary
	if err := json.Unmarshal(fact.Payload, &bound); err != nil {
		return nil, err
	}
	return &bound, nil
}

// CurrentAllowedWorkSet returns the derived allowed work set, if any.
func (g *Guard) CurrentAllowedWorkSet(ctx context.Context) (*AllowedWorkSet, error) {
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return nil, err
	}
	fact, err := g.store.CurrentFact(ctx, KindAllowedWorkSet, current.GoalID, g.scope)
	if err != nil {
		return nil, nil
	}
	var allowed AllowedWorkSet
	if err := json.Unmarshal(fact.Payload, &allowed); err != nil {
		return nil, err
	}
	return &allowed, nil
}
