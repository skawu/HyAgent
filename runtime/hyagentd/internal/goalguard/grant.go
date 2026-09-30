package goalguard

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// Governed mutation classes (P1 rework). A bounded action that changes durable Goal Guard state must
// declare which governed mutation it intends, obtain an ALLOW admission decision for exactly that
// intent, and present the resulting Grant to the governed mutation API.
const (
	MutationGoalRevision     = "goal.revision"
	MutationBlockingBoundary = "blocking.boundary"
	MutationAllowedWorkSet   = "allowed.work.set"
	MutationGuardState       = "guard.state"
)

// Admission-authority errors. They are all fail-closed: the store is not touched when one is returned.
var (
	ErrAdmissionRequired     = errors.New("goalguard: governed mutation requires an admission grant")
	ErrGrantInvalid          = errors.New("goalguard: admission grant is not valid for this guard instance")
	ErrGrantConsumed         = errors.New("goalguard: admission grant was already consumed")
	ErrMutationClassMismatch = errors.New("goalguard: admission grant does not authorize this mutation class")
	ErrStaleAuthority        = errors.New("goalguard: admission grant no longer matches current goal facts")
)

func knownMutationClass(class string) bool {
	switch class {
	case MutationGoalRevision, MutationBlockingBoundary, MutationAllowedWorkSet, MutationGuardState:
		return true
	default:
		return false
	}
}

// Grant is the mechanical authority artifact for one governed mutation. Its fields are unexported, so
// ordinary callers cannot fabricate one by constructing a struct literal: the only producer is an
// ALLOW admission decision evaluated by this package.
//
// A Grant is bound to the goal identity, goal revision, action id, mutation class and guard state that
// the decision was made under, and it is single-use. It is deliberately NOT a secret/token security
// system; the purpose is to make bypassing the correct call path structurally impossible, not to
// defend against an adversary who already has write access to the process.
type Grant struct {
	nonce         string
	goalID        string
	revision      int64
	actionID      string
	mutationClass string
	guardState    GuardState
	outcome       AdmissionOutcome
	decisionFact  string
	consumed      bool
}

// GoalID is the goal the authority was granted for.
func (g *Grant) GoalID() string { return g.goalID }

// Revision is the goal revision the authority was granted under.
func (g *Grant) Revision() int64 { return g.revision }

// ActionID is the admitted action this authority belongs to.
func (g *Grant) ActionID() string { return g.actionID }

// MutationClass is the governed mutation class the authority authorizes.
func (g *Grant) MutationClass() string { return g.mutationClass }

// GuardState is the guard state the decision was evaluated under.
func (g *Grant) GuardState() GuardState { return g.guardState }

// Outcome is the admission outcome (only ALLOW produces a usable Grant).
func (g *Grant) Outcome() AdmissionOutcome { return g.outcome }

// DecisionFactID is the persisted admission decision that backs this authority.
func (g *Grant) DecisionFactID() string { return g.decisionFact }

// Consumed reports whether the authority has already been used.
func (g *Grant) Consumed() bool { return g.consumed }

// issueGrant registers a single-use authority artifact for an ALLOW decision.
func (g *Guard) issueGrant(decision AdmissionDecision, mutationClass string) *Grant {
	if decision.Outcome != Allow || mutationClass == "" {
		return nil
	}
	grant := &Grant{
		nonce:         newNonce(),
		goalID:        decision.GoalID,
		revision:      decision.Revision,
		actionID:      decision.ActionID,
		mutationClass: mutationClass,
		guardState:    decision.GuardState,
		outcome:       decision.Outcome,
		decisionFact:  decision.FactID,
	}
	if g.grants == nil {
		g.grants = map[string]*Grant{}
	}
	g.grants[grant.nonce] = grant
	return grant
}

// consumeGrant validates an authority artifact against the current facts and burns it. Every rejection
// returns before any store write, so a refused mutation has provably zero side effect.
func (g *Guard) consumeGrant(ctx context.Context, grant *Grant, want string) (CurrentGoal, error) {
	if grant == nil {
		return CurrentGoal{}, ErrAdmissionRequired
	}
	if grant.consumed {
		return CurrentGoal{}, ErrGrantConsumed
	}
	registered, ok := g.grants[grant.nonce]
	if !ok || registered != grant {
		return CurrentGoal{}, ErrGrantInvalid
	}
	if want != "" && grant.mutationClass != want {
		return CurrentGoal{}, ErrMutationClassMismatch
	}
	if grant.outcome != Allow {
		return CurrentGoal{}, ErrMutationClassMismatch
	}
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return CurrentGoal{}, err
	}
	if current.GoalID != grant.goalID {
		return CurrentGoal{}, ErrStaleAuthority
	}
	if current.Revision != grant.revision {
		return CurrentGoal{}, ErrStaleAuthority
	}
	if current.GuardState != grant.guardState {
		return CurrentGoal{}, ErrStaleAuthority
	}
	// Durable re-verification: the authority must still be backed by the persisted ALLOW decision.
	fact, err := g.store.GetFact(ctx, grant.decisionFact)
	if err != nil {
		return CurrentGoal{}, ErrGrantInvalid
	}
	var payload admissionPayload
	if err := json.Unmarshal(fact.Payload, &payload); err != nil {
		return CurrentGoal{}, ErrGrantInvalid
	}
	if payload.Decision != Allow || payload.Request.GoalID != grant.goalID ||
		payload.Revision != grant.revision || payload.GuardState != grant.guardState ||
		payload.Request.ActionID != grant.actionID ||
		payload.Request.MutationClass != grant.mutationClass {
		return CurrentGoal{}, ErrGrantInvalid
	}
	grant.consumed = true
	delete(g.grants, grant.nonce)
	return current, nil
}

func newNonce() string {
	return time.Now().UTC().Format("20060102T150405.000000000") + "-" + pseudoRandom()
}

func pseudoRandom() string {
	// Local, non-security nonce source: uniqueness is what the single-use registry needs.
	n := time.Now().UnixNano()
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	var out [8]byte
	for i := range out {
		out[i] = digits[n%int64(len(digits))]
		n /= int64(len(digits))
	}
	return string(out[:])
}

// VerifyGrant is a read-only check used by tests and diagnostics; it does not consume the authority.
func (g *Guard) VerifyGrant(ctx context.Context, grant *Grant, want string) error {
	if grant == nil {
		return ErrAdmissionRequired
	}
	if grant.consumed {
		return ErrGrantConsumed
	}
	if registered, ok := g.grants[grant.nonce]; !ok || registered != grant {
		return ErrGrantInvalid
	}
	if want != "" && grant.mutationClass != want {
		return ErrMutationClassMismatch
	}
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return err
	}
	if current.GoalID != grant.goalID || current.Revision != grant.revision ||
		current.GuardState != grant.guardState {
		return ErrStaleAuthority
	}
	return nil
}
