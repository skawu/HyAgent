package goalguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Errors are all fail-closed with respect to durable state:
// a call returning one of these has produced no committed state change.
//
// This holds because every Goal Guard mutation validates and writes inside a single factstore
// transaction, and the value it returns is read back inside that same transaction: for the
// infrastructure errors above there is no code path that commits and then reports an error. A failure at
// any stage rolls the whole logical mutation back, and a failed governed mutation does not consume its
// admission authority, so a legitimate action stays retryable.
//
// One deliberate exception is documented where it applies: Execute's action failure (see Execute) — the
// admission decision is evidence and is committed before the caller's action runs, so an action error is
// reported after a committed decision. That is not a half-committed Goal Guard mutation: the mutation is
// the decision itself, and the guard's own state is untouched by the action.
var (
	ErrInvalidRequest  = errors.New("goalguard: invalid admission request")
	ErrNoGoal          = errors.New("goalguard: no current goal")
	ErrStaleRevision   = errors.New("goalguard: expected revision is not the current revision")
	ErrNotAdmitted     = errors.New("goalguard: action was not admitted")
	ErrInvalidContract = errors.New("goalguard: invalid goal contract")
)

// factReader is the read surface Goal Guard needs. Both the store and an open transaction satisfy it, so
// reads can happen inside the same transaction as the writes they guard.
type factReader interface {
	GetFact(ctx context.Context, id string) (factstore.Fact, error)
	CurrentFact(ctx context.Context, kind, subjectKey, scope string) (factstore.Fact, error)
}

// factWriter is the write surface. It is satisfied by *factstore.Store (its own transaction per call)
// and by *factstore.Tx (the caller's transaction), which is what makes one logical Goal Guard mutation
// one atomic factstore transaction.
type factWriter interface {
	factReader
	PutFact(ctx context.Context, f factstore.Fact) error
	ResolveCurrentFact(ctx context.Context, kind, subjectKey, scope string, f factstore.Fact,
		relations []factstore.FactRelation) error
}

// Guard is the current guard state reader/writer for one workspace scope.
type Guard struct {
	store *factstore.Store
	scope string
	// grants holds the single-use admission authorities issued by this guard instance. They are
	// process-local on purpose: an authority that was not issued here can never authorize a governed
	// mutation, and a stale authority cannot be replayed after a restart.
	grants map[string]*Grant
	// fault is a deterministic fault-injection point used by the atomicity tests. Production code never
	// sets it (nil means "no failure"); it exists so rollback behaviour is proven rather than assumed.
	fault func(stage string) error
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

func (g *Guard) Close() error   { return g.store.Close() }
func (g *Guard) DBPath() string { return g.store.DBPath() }
func (g *Guard) Scope() string  { return g.scope }

// NOTE (P1 rework): there is deliberately no accessor that returns the writable *factstore.Store. A
// caller holding that handle could write facts and current projections directly, bypassing admission
// entirely, which would defeat `proposal != authorization`. Ordinary callers therefore only get the
// read-only projections (CurrentGoal/GuardState/History/...) and the governed mutation API that
// requires an admission Grant. The store stays reachable for in-package persistence helpers and tests.

// SchemaVersion reports the reused factstore schema version (read-only diagnostic).
func (g *Guard) SchemaVersion(ctx context.Context) (int, error) { return g.store.SchemaVersion(ctx) }

// failAt runs the injected fault-injection hook for one stage (no-op in production).
func (g *Guard) failAt(stage string) error {
	if g.fault == nil {
		return nil
	}
	return g.fault(stage)
}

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

// BootstrapGoal is the initialisation capability: it appends revision 1 and makes it current
// (acceptance scenario 1). A Goal identity is allocated here and is never a Task/Execution/Session
// identity.
//
// It is the *only* ungoverned writer, and it is deliberately narrowed to the pre-goal state: a guard
// that already has a current goal refuses to bootstrap another one, so this method can never be used as
// a general mutation bypass after the first goal exists. Every product-level governed mutation must go
// through Admit() and present the resulting Grant.
//
// Atomicity: the revision, its current projection, the current-goal pointer and the initial guard state
// are written in one factstore transaction, so a failure at any stage leaves no half-initialised goal.
func (g *Guard) BootstrapGoal(ctx context.Context, goalID string, contract GoalContract) (CurrentGoal, error) {
	if goalID == "" {
		return CurrentGoal{}, fmt.Errorf("%w: goal id is required", ErrInvalidRequest)
	}
	if contract.ExpectedOutcome == "" {
		return CurrentGoal{}, fmt.Errorf("%w: expected outcome is required (TPR-GOAL-006)", ErrInvalidContract)
	}
	var result CurrentGoal
	err := g.store.WithTx(ctx, func(tx *factstore.Tx) error {
		if existing, err := g.currentGoalID(ctx, tx); err == nil && existing != "" {
			return fmt.Errorf("%w: goal %s already exists; bootstrap is only available in the pre-goal state",
				ErrInvalidRequest, existing)
		}
		if err := g.resolveGoalRevision(ctx, tx, goalID, 1, contract, "", 0); err != nil {
			return err
		}
		if err := g.failAt("bootstrap.revision"); err != nil {
			return err
		}
		if err := g.writeCurrentGoalPointer(ctx, tx, goalID); err != nil {
			return err
		}
		if err := g.failAt("bootstrap.pointer"); err != nil {
			return err
		}
		if err := g.failAt("bootstrap.guard_state"); err != nil {
			return err
		}
		if err := g.writeGuardStateProvenance(ctx, tx, goalID, 1, GuardActive, nil, "goal bootstrap"); err != nil {
			return err
		}
		var err error
		result, err = g.currentGoal(ctx, tx)
		return err
	})
	if err != nil {
		return CurrentGoal{}, err
	}
	return result, nil
}

// resolveGoalRevision appends one revision fact and makes it the current goal revision.
func (g *Guard) resolveGoalRevision(ctx context.Context, w factWriter, goalID string, revision int64,
	contract GoalContract, previousFactID string, previousRevision int64) error {
	payload, err := json.Marshal(goalRevisionPayload{
		GoalID: goalID, Revision: revision, Contract: contract, PreviousFactID: previousFactID,
		Previous: previousRevision, CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		return err
	}
	extra := map[string]any{"goal_id": goalID, "revision": revision}
	if previousRevision == 0 {
		extra["path"] = "bootstrap"
		extra["authority"] = "goal-guard bootstrap (pre-goal state)"
	} else {
		extra["expected_revision"] = previousRevision
	}
	prov, err := provenance(KindGoalRevision, extra)
	if err != nil {
		return err
	}
	var relations []factstore.FactRelation
	if previousFactID != "" {
		relations = []factstore.FactRelation{{
			ID:         fmt.Sprintf("goal:%s:supersedes:%d", goalID, revision),
			FromFactID: revisionFactID(goalID, revision), Type: "supersedes", ToFactID: previousFactID,
			Provenance: prov, RecordedAt: time.Now().UTC(),
		}}
	}
	return w.ResolveCurrentFact(ctx, KindGoalRevision, goalID, g.scope, factstore.Fact{
		ID: revisionFactID(goalID, revision), Type: KindGoalRevision, Subject: goalID,
		Scope: g.scope, Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
	}, relations)
}

func (g *Guard) writeCurrentGoalPointer(ctx context.Context, w factWriter, goalID string) error {
	payload, err := json.Marshal(map[string]any{"goal_id": goalID})
	if err != nil {
		return err
	}
	prov, err := provenance(KindCurrentGoal, map[string]any{"goal_id": goalID})
	if err != nil {
		return err
	}
	return w.ResolveCurrentFact(ctx, KindCurrentGoal, currentGoalSubjectKey, g.scope, factstore.Fact{
		ID: "goal:current", Type: KindCurrentGoal, Subject: currentGoalSubjectKey, Scope: g.scope,
		Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
	}, nil)
}

const currentGoalSubjectKey = "current-goal"

// ReviseGoal appends the next revision and makes it current, keeping every earlier revision readable
// (acceptance scenario 2). A stale or missing authority is rejected without side effects (scenario 10).
//
// Atomicity: the new revision, its current projection and the guard-state row become visible together;
// on failure the previous revision stays current and the authority is not consumed.
func (g *Guard) ReviseGoal(ctx context.Context, grant *Grant, contract GoalContract) (CurrentGoal, error) {
	var result CurrentGoal
	err := g.withGovernedMutation(ctx, grant, MutationGoalRevision, func(tx factWriter, current CurrentGoal) error {
		if contract.ExpectedOutcome == "" {
			return fmt.Errorf("%w: expected outcome is required (TPR-GOAL-006)", ErrInvalidContract)
		}
		if current.Revision == 0 {
			return fmt.Errorf("%w: no current revision to revise", ErrNoGoal)
		}
		next := current.Revision + 1
		if err := g.resolveGoalRevision(ctx, tx, current.GoalID, next, contract, current.FactID, current.Revision); err != nil {
			return err
		}
		if err := g.failAt("revise.revision"); err != nil {
			return err
		}
		if err := g.failAt("revise.guard_state"); err != nil {
			return err
		}
		if err := g.writeGuardStateProvenance(ctx, tx, current.GoalID, next, GuardActive, nil,
			"goal revision"); err != nil {
			return err
		}
		var err error
		result, err = g.currentGoal(ctx, tx)
		return err
	})
	if err != nil {
		return CurrentGoal{}, err
	}
	return result, nil
}
