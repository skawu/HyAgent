package goalguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Errors are all fail-closed: a call returning one of these has produced no state change.
var (
	ErrInvalidRequest  = errors.New("goalguard: invalid admission request")
	ErrNoGoal          = errors.New("goalguard: no current goal")
	ErrStaleRevision   = errors.New("goalguard: expected revision is not the current revision")
	ErrNotAdmitted     = errors.New("goalguard: action was not admitted")
	ErrInvalidContract = errors.New("goalguard: invalid goal contract")
)

// Guard is the current guard state reader/writer for one workspace scope.
type Guard struct {
	store *factstore.Store
	scope string
}

// Open attaches the guard to an existing workspace using the accepted #87 factstore (no new store).
func Open(ctx context.Context, workspaceRoot string) (*Guard, error) {
	return OpenWithScope(ctx, workspaceRoot, DefaultGuardScope)
}

func OpenWithScope(ctx context.Context, workspaceRoot, scope string) (*Guard, error) {
	store, err := factstore.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, err
	}
	return &Guard{store: store, scope: scope}, nil
}

func (g *Guard) Close() error            { return g.store.Close() }
func (g *Guard) DBPath() string          { return g.store.DBPath() }
func (g *Guard) Scope() string           { return g.scope }
func (g *Guard) Store() *factstore.Store { return g.store }

// provenance builds the mandatory fact provenance. factstore fails closed on missing/malformed
// provenance (contract invariant P7), so every write goes through here.
func provenance(kind string, extra map[string]any) (json.RawMessage, error) {
	payload := map[string]any{
		"contract":    ProvenanceContractID,
		"kind":        kind,
		"source":      "goal-guard-v1",
		"authority":   "docs/implementation/p0a-goal-guard-contract-v1.md",
		"recorded_at": time.Now().UTC().Format(time.RFC3339Nano),
	}
	for k, v := range extra {
		payload[k] = v
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func revisionFactID(goalID string, revision int64) string {
	return fmt.Sprintf("goal:%s:rev:%d", goalID, revision)
}

// CreateGoal appends revision 1 and makes it current (acceptance scenario 1). A Goal identity is
// allocated here and is never a Task/Execution/Session identity.
func (g *Guard) CreateGoal(ctx context.Context, goalID string, contract GoalContract) (CurrentGoal, error) {
	if goalID == "" {
		return CurrentGoal{}, fmt.Errorf("%w: goal id is required", ErrInvalidRequest)
	}
	if contract.ExpectedOutcome == "" {
		return CurrentGoal{}, fmt.Errorf("%w: expected outcome is required (TPR-GOAL-006)", ErrInvalidContract)
	}
	if existing, err := g.CurrentGoal(ctx); err == nil && existing.GoalID != "" {
		return CurrentGoal{}, fmt.Errorf("%w: goal %s already exists (rev %d)", ErrInvalidRequest, existing.GoalID, existing.Revision)
	}
	payload, err := json.Marshal(goalRevisionPayload{
		GoalID: goalID, Revision: 1, Contract: contract, CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		return CurrentGoal{}, err
	}
	prov, err := provenance(KindGoalRevision, map[string]any{"goal_id": goalID, "revision": 1})
	if err != nil {
		return CurrentGoal{}, err
	}
	fact := factstore.Fact{
		ID: revisionFactID(goalID, 1), Type: KindGoalRevision, Subject: goalID, Scope: g.scope,
		Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
	}
	if err := g.store.ResolveCurrentFact(ctx, KindGoalRevision, goalID, g.scope, fact, nil); err != nil {
		return CurrentGoal{}, err
	}
	if err := g.writeCurrentGoalPointer(ctx, goalID); err != nil {
		return CurrentGoal{}, err
	}
	if err := g.writeGuardState(ctx, goalID, 1, GuardActive, nil); err != nil {
		return CurrentGoal{}, err
	}
	return g.CurrentGoal(ctx)
}

func (g *Guard) writeCurrentGoalPointer(ctx context.Context, goalID string) error {
	payload, err := json.Marshal(map[string]any{"goal_id": goalID})
	if err != nil {
		return err
	}
	prov, err := provenance(KindCurrentGoal, map[string]any{"goal_id": goalID})
	if err != nil {
		return err
	}
	return g.store.ResolveCurrentFact(ctx, KindCurrentGoal, currentGoalSubjectKey, g.scope, factstore.Fact{
		ID: "goal:current", Type: KindCurrentGoal, Subject: currentGoalSubjectKey, Scope: g.scope,
		Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
	}, nil)
}

const currentGoalSubjectKey = "current-goal"

// ReviseGoal appends revision expected+1 and makes it current, keeping every earlier revision
// readable (acceptance scenario 2). A stale expectation is rejected without side effects (scenario 10).
func (g *Guard) ReviseGoal(ctx context.Context, expectedRevision int64, contract GoalContract) (CurrentGoal, error) {
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return CurrentGoal{}, err
	}
	if current.Revision != expectedRevision {
		return CurrentGoal{}, fmt.Errorf("%w: current=%d expected=%d", ErrStaleRevision, current.Revision, expectedRevision)
	}
	next := current.Revision + 1
	payload, err := json.Marshal(goalRevisionPayload{
		GoalID: current.GoalID, Revision: next, Contract: contract,
		PreviousFactID: current.FactID, Previous: current.Revision, CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		return CurrentGoal{}, err
	}
	prov, err := provenance(KindGoalRevision, map[string]any{
		"goal_id": current.GoalID, "revision": next, "expected_revision": expectedRevision,
	})
	if err != nil {
		return CurrentGoal{}, err
	}
	relations := []factstore.FactRelation{{
		ID:         fmt.Sprintf("goal:%s:supersedes:%d", current.GoalID, next),
		FromFactID: revisionFactID(current.GoalID, next), Type: "supersedes", ToFactID: current.FactID,
		Provenance: prov, RecordedAt: time.Now().UTC(),
	}}
	if err := g.store.ResolveCurrentFact(ctx, KindGoalRevision, current.GoalID, g.scope, factstore.Fact{
		ID: revisionFactID(current.GoalID, next), Type: KindGoalRevision, Subject: current.GoalID,
		Scope: g.scope, Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
	}, relations); err != nil {
		return CurrentGoal{}, err
	}
	if err := g.writeGuardState(ctx, current.GoalID, next, GuardActive, nil); err != nil {
		return CurrentGoal{}, err
	}
	return g.CurrentGoal(ctx)
}
