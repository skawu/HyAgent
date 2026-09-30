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

// writeGuardState records the initial guard state of a freshly bootstrapped goal.
func (g *Guard) writeGuardState(ctx context.Context, goalID string, revision int64, state GuardState, reasons []string) error {
	return g.writeGuardStateProvenance(ctx, goalID, revision, state, reasons, "goal bootstrap")
}

// writeGuardStateProvenance is the private persistence transition for guard state. `origin` records who
// performed the transition (internal drift freeze vs governed mutation), so the resulting fact explains
// why the state changed.
func (g *Guard) writeGuardStateProvenance(ctx context.Context, goalID string, revision int64, state GuardState,
	reasons []string, origin string) error {
	payload, err := json.Marshal(guardStatePayload{GoalID: goalID, Revision: revision, State: state,
		Reasons: reasons, UpdatedAt: time.Now().UTC()})
	if err != nil {
		return err
	}
	prov, err := provenance(KindGuardState, map[string]any{"goal_id": goalID, "revision": revision,
		"state": string(state), "origin": origin, "reasons": reasons})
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

// freezeInternal is the guard's own deterministic state transition, used by the drift path
// (admission.go) once admission/drift evaluation has already run. It is unexported on purpose: an
// external caller cannot invoke this unrestricted writer, it must obtain an admission Grant and call
// MutateGuardState. The transition records why it happened through its provenance and reasons.
func (g *Guard) freezeInternal(ctx context.Context, reason string, origin string) error {
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return err
	}
	return g.writeGuardStateProvenance(ctx, current.GoalID, current.Revision,
		GuardFrozenReplanRequired, []string{reason}, origin)
}

// MutateGuardState is the governed external guard-state mutation (e.g. resuming after replan). It
// requires an ALLOW admission authority for the guard-state mutation class.
func (g *Guard) MutateGuardState(ctx context.Context, grant *Grant, state GuardState, reasons []string) (GuardState, error) {
	if state != GuardActive && state != GuardFrozenReplanRequired {
		return "", fmt.Errorf("%w: unknown guard state %q", ErrInvalidRequest, state)
	}
	current, err := g.consumeGrant(ctx, grant, MutationGuardState)
	if err != nil {
		return "", err
	}
	if err := g.writeGuardStateProvenance(ctx, current.GoalID, current.Revision, state, reasons,
		"governed mutation granted by admission decision"); err != nil {
		return "", err
	}
	return state, nil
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
func (g *Guard) SetBlockingBoundary(ctx context.Context, grant *Grant, bound BlockingBoundary) (AllowedWorkSet, error) {
	current, err := g.consumeGrant(ctx, grant, MutationBlockingBoundary)
	if err != nil {
		return AllowedWorkSet{}, err
	}
	return g.setBlockingBoundaryInternal(ctx, current, bound)
}

// setBlockingBoundaryInternal is the private persistence transition; it is reached only through a
// grant-verified governed mutation.
func (g *Guard) setBlockingBoundaryInternal(ctx context.Context, current CurrentGoal, bound BlockingBoundary) (AllowedWorkSet, error) {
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
	if err := g.setAllowedWorkSetInternal(ctx, current, allowed); err != nil {
		return AllowedWorkSet{}, err
	}
	return allowed, nil
}

// SetAllowedWorkSet is the governed allowed-work-set mutation; it requires an ALLOW admission
// authority for the allowed-work-set mutation class, so no caller can widen or narrow the set without
// admission.
func (g *Guard) SetAllowedWorkSet(ctx context.Context, grant *Grant, allowed AllowedWorkSet) error {
	current, err := g.consumeGrant(ctx, grant, MutationAllowedWorkSet)
	if err != nil {
		return err
	}
	return g.setAllowedWorkSetInternal(ctx, current, allowed)
}

// setAllowedWorkSetInternal persists the derived allowed work set (never prompt text).
func (g *Guard) setAllowedWorkSetInternal(ctx context.Context, current CurrentGoal, allowed AllowedWorkSet) error {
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
