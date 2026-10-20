package goalguard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Governed mutation classes (P1 rework; Slice 2 adds replan, recovery and evidence). A bounded action
// that changes durable Goal Guard state must declare which governed mutation it intends, obtain an ALLOW
// admission decision for exactly that intent, and present the resulting Grant to the governed mutation
// API.
const (
	MutationGoalRevision     = "goal.revision"
	MutationBlockingBoundary = "blocking.boundary"
	MutationAllowedWorkSet   = "allowed.work.set"
	MutationGuardState       = "guard.state"

	// Slice 2 (#121). Explicit replan is the deterministic escape from FROZEN_REPLAN_REQUIRED
	// (Detailed Design V2 §9 steps 5–8); recovery is the blocked-work path of Detailed Design V2 §7.
	MutationReplanPropose    = "replan.propose"
	MutationReplanAccept     = "replan.accept"
	MutationReplanReject     = "replan.reject"
	MutationBlockingRecovery = "blocking.recovery"
	MutationEvidence         = "evidence.record"
)

// Admission-authority errors. They are all fail-closed: the store is not touched when one is returned.
var (
	ErrAdmissionRequired     = errors.New("goalguard: governed mutation requires an admission grant")
	ErrGrantInvalid          = errors.New("goalguard: admission grant is not valid for this guard instance")
	ErrGrantConsumed         = errors.New("goalguard: admission grant was already consumed")
	ErrMutationClassMismatch = errors.New("goalguard: admission grant does not authorize this mutation class")
	ErrAuthorityNotAllow     = errors.New("goalguard: admission authority does not come from an ALLOW decision")
	ErrStaleAuthority        = errors.New("goalguard: admission grant no longer matches current goal facts")
)

func knownMutationClass(class string) bool {
	switch class {
	case MutationGoalRevision, MutationBlockingBoundary, MutationAllowedWorkSet, MutationGuardState,
		MutationReplanPropose, MutationReplanAccept, MutationReplanReject, MutationBlockingRecovery,
		MutationEvidence:
		return true
	default:
		return false
	}
}

// frozenEscapeClass reports whether a governed mutation class stays reachable while
// FROZEN_REPLAN_REQUIRED. Ordinary mutating work is answered with REQUIRE_REPLAN; two things must remain
// possible, otherwise the guard could only ever leave the frozen state through Human intervention, which
// Detailed Design V2 §9 step 7 forbids for ordinary deterministic transitions:
//
//   - the replan transition itself (propose / accept / reject);
//   - evidence acquisition (Detailed Design V2 §9 step 2, Product Design V5 §13: "证据获取等合法工作"
//     stays legal). It cannot expand the goal: the identity must be declared by the *current* revision's
//     required evidence and the record is bound to the current revision.
func frozenEscapeClass(class string) bool {
	switch class {
	case MutationReplanPropose, MutationReplanAccept, MutationReplanReject, MutationEvidence:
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
//
// Consumption timing (P1 atomicity rework): the authority is consumed only after the governed mutation's
// factstore transaction has committed. A rolled-back or failed mutation leaves the authority usable, so
// a legitimate action stays retryable instead of being burned without a durable effect.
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

// Token is the single-use authority nonce. It is deliberately NOT a secret (see Grant): it exists to make
// bypassing the correct call path structurally impossible, not to defend a process the caller already owns.
// The admitted-Work contract reports it only so a caller can correlate an execution with its authority.
func (g *Grant) Token() string { return g.nonce }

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

// precheckGrant is the read-free authority validation (existence, single-use, mutation class, outcome).
func (g *Guard) precheckGrant(grant *Grant, want string) error {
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
	if grant.outcome != Allow {
		return ErrAuthorityNotAllow
	}
	return nil
}

// verifyGrant re-checks the authority against the current facts and the persisted decision, using the
// caller's reader so the check happens against the same snapshot the mutation writes into.
func (g *Guard) verifyGrant(ctx context.Context, r factReader, grant *Grant, want string, current CurrentGoal) error {
	if want != "" && grant.mutationClass != want {
		return ErrMutationClassMismatch
	}
	if grant.goalID != current.GoalID || grant.revision != current.Revision ||
		grant.guardState != current.GuardState {
		return ErrStaleAuthority
	}
	// Durable re-verification: the authority must still be backed by the persisted ALLOW decision.
	fact, err := r.GetFact(ctx, grant.decisionFact)
	if err != nil {
		return ErrGrantInvalid
	}
	var payload admissionPayload
	if err := json.Unmarshal(fact.Payload, &payload); err != nil {
		return ErrGrantInvalid
	}
	if payload.Decision != Allow || payload.Request.GoalID != grant.goalID ||
		payload.Revision != grant.revision || payload.GuardState != grant.guardState ||
		payload.Request.ActionID != grant.actionID ||
		payload.Request.MutationClass != grant.mutationClass {
		return ErrGrantInvalid
	}
	return nil
}

// burnGrant consumes an authority after its mutation committed.
func (g *Guard) burnGrant(grant *Grant) {
	if grant == nil {
		return
	}
	grant.consumed = true
	delete(g.grants, grant.nonce)
}

// withGovernedMutation runs one governed mutation as a single factstore transaction:
//
//   - the authority is validated before anything is written;
//   - the current facts are read inside the transaction and the authority is re-verified against them,
//     so wrong goal / stale revision / wrong action / wrong class / non-ALLOW / guard-state mismatch all
//     fail closed with zero side effect;
//   - fn performs every write of the logical mutation through the transaction handle;
//   - only a committed mutation consumes the authority. A returned error means rollback, so the
//     authority stays usable and the call is retryable.
func (g *Guard) withGovernedMutation(ctx context.Context, grant *Grant, want string,
	fn func(tx factWriter, current CurrentGoal) error) error {
	if err := g.precheckGrant(grant, want); err != nil {
		return err
	}
	if err := g.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := g.currentGoal(ctx, tx)
		if err != nil {
			return err
		}
		if err := g.verifyGrant(ctx, tx, grant, want, current); err != nil {
			return err
		}
		return fn(tx, current)
	}); err != nil {
		return err
	}
	g.burnGrant(grant)
	return nil
}

// VerifyGrant is a read-only authority check used by tests and diagnostics; it does not consume the
// authority and does not write anything.
func (g *Guard) VerifyGrant(ctx context.Context, grant *Grant, want string) error {
	if err := g.precheckGrant(grant, want); err != nil {
		return err
	}
	current, err := g.currentGoal(ctx, g.store)
	if err != nil {
		return err
	}
	return g.verifyGrant(ctx, g.store, grant, want, current)
}

// grantNonceCounter makes authority handles unique within a process. A clause derived from the clock
// alone is not enough: two grants minted in the same clock tick would collide and the second would
// silently displace the first in the registry, which would let a stale authority be reported as invalid
// instead of stale (and would lose an otherwise valid authority).
var grantNonceCounter atomic.Uint64

func newNonce() string {
	return fmt.Sprintf("%d-%d", time.Now().UTC().UnixNano(), grantNonceCounter.Add(1))
}
