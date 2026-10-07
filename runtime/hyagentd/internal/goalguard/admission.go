package goalguard

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Execute is the only entry point through which a bounded action may mutate the workspace. It asks
// for admission first and never calls apply when the action was not admitted, so a proposal can
// never become an authorization (acceptance scenarios 3, 4, 5, 9).
//
// Error semantics (deliberate, and the one place where an error is reported after a committed write):
// the admission decision is committed before apply runs, because the decision is the evidence of why
// the action was allowed. If apply itself fails, its error is returned together with that committed
// decision. That is not a half-committed Goal Guard mutation — the guard's logical mutation is the
// decision, it is complete, and the action's own effects are the action's responsibility (the
// workspace-level result/evidence path, not this package). All other errors in this package are
// fail-closed with no committed state change.
func (g *Guard) Execute(ctx context.Context, req AdmissionRequest, apply func() error) (AdmissionDecision, error) {
	decision, err := g.Admit(ctx, req)
	if err != nil {
		return decision, err
	}
	if !decision.Allowed {
		return decision, fmt.Errorf("%w: %s (%s)", ErrNotAdmitted, req.ActionID, decision.Outcome)
	}
	if apply == nil {
		return decision, nil
	}
	return decision, apply()
}

// Admit evaluates an AdmissionRequest against the current goal fact, guard state, blocking boundary
// and allowed work set, then persists the decision (append-only evidence).
func (g *Guard) Admit(ctx context.Context, req AdmissionRequest) (AdmissionDecision, error) {
	if req.ActionID == "" || req.GoalID == "" {
		return AdmissionDecision{}, fmt.Errorf("%w: action id and goal id are required", ErrInvalidRequest)
	}
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		return AdmissionDecision{}, err
	}
	if req.GoalID != current.GoalID {
		return g.recordDecision(ctx, current, req, Block, []string{"goal mismatch"})
	}
	if req.ExpectedRevision != current.Revision {
		return g.recordDecision(ctx, current, req, RequireFactRefresh,
			[]string{fmt.Sprintf("fact not current: request revision %d, current %d", req.ExpectedRevision, current.Revision)})
	}
	if req.MutationClass != "" && !knownMutationClass(req.MutationClass) {
		return g.recordDecision(ctx, current, req, Block,
			[]string{"unknown governed mutation intent: " + req.MutationClass})
	}
	bound, err := g.CurrentBlockingBoundary(ctx)
	if err != nil {
		return AdmissionDecision{}, err
	}
	allowed, err := g.CurrentAllowedWorkSet(ctx)
	if err != nil {
		return AdmissionDecision{}, err
	}

	// Illegal regardless of guard state: blocker-forbidden expansion and violated boundaries.
	if criteria := g.illegalCriteria(current, req, bound); len(criteria) > 0 {
		return g.driftFailClosed(ctx, current, req, criteria)
	}
	// Frozen boundary: no mutating work can be admitted before replan (§8). The replan transition
	// itself (propose / accept / reject) must stay reachable, otherwise the guard could only ever leave
	// the frozen state through Human intervention, which Detailed Design V2 §9 step 7 forbids for
	// ordinary deterministic transitions.
	if current.GuardState == GuardFrozenReplanRequired {
		if req.ReadOnly {
			if setAllows(allowed, req.ActionClass) {
				return g.recordDecision(ctx, current, req, Allow, []string{"read-only diagnosis allowed while frozen"})
			}
			return g.recordDecision(ctx, current, req, Block, []string{"read-only action not in allowed work set"})
		}
		if !frozenEscapeClass(req.MutationClass) {
			return g.recordDecision(ctx, current, req, RequireReplan,
				[]string{"guard state is FROZEN_REPLAN_REQUIRED; replan is required before any mutating action"})
		}
	}
	// Declared scope/boundary change or high-impact decision belongs to Human authority
	// (Product Design V5 §11, TPR-GOAL-006/007).
	if req.ChangesScope || req.RequiresHuman {
		return g.recordDecision(ctx, current, req, HumanAuthorityRequired,
			[]string{"action changes scope/boundary or requires Human decision authority"})
	}
	// Validation requirement vs execution transport (accepted contract "Validation Transport Rule").
	if outcome, reason, refused := transportDecision(req); refused {
		return g.recordDecision(ctx, current, req, outcome, []string{reason})
	}
	// Explicitly forbidden by the current allowed work set (Detailed Design V2 §7): a declared but
	// forbidden class is refused, it is not drift.
	if allowed != nil && contains(allowed.ForbiddenWork, req.ActionClass) {
		return g.recordDecision(ctx, current, req, Block, []string{"action class is forbidden by the current allowed work set"})
	}
	// Slice 2 (#121 B): affected work stays fail-closed until the blocker's recovery condition is
	// satisfied. Unrelated work is not touched by this gate, which is the whole point of a blocking
	// boundary (Detailed Design V2 §7).
	if status, reasons, err := g.blockedWorkGate(ctx, g.store, current, req, bound); err != nil {
		return AdmissionDecision{}, err
	} else if status != "" {
		return g.recordDecision(ctx, current, req, Block,
			append([]string{"blocked work: recovery condition " + status}, reasons...))
	}
	// Slice 2 (#121 D): deterministic evidence drift. A mutating request that claims required evidence is
	// satisfied, or names evidence it relies on, must be backed by current, provenance-valid records
	// bound to this Goal revision; claiming undeclared evidence is drift as well.
	if criteria, err := g.evidenceCriteria(ctx, g.store, current, req); err != nil {
		return AdmissionDecision{}, err
	} else if len(criteria) > 0 {
		return g.driftFailClosed(ctx, current, req, criteria)
	}
	// A declared governed mutation intent is declared work: it requests a change to Goal Guard state
	// itself rather than claiming to serve a product outcome, so the scope/outcome drift checks below
	// do not apply to it. Boundary, frozen, human-authority, transport and forbidden-set checks above
	// still do.
	if req.MutationClass != "" {
		return g.recordDecision(ctx, current, req, Allow,
			[]string{"admitted governed mutation intent: " + req.MutationClass})
	}
	// Undeclared work that neither serves the outcome nor advances required evidence.
	if criteria := g.undeclaredWorkCriteria(current, req); len(criteria) > 0 {
		return g.driftFailClosed(ctx, current, req, criteria)
	}
	if !inScopeByClass(current.Contract, req.ActionClass) && !advancesRequiredEvidence(current.Contract, req) {
		if req.ServesOutcome != "" || len(req.AdvancesEvidence) > 0 {
			// The future-work record and the decision that produced it are one logical outcome.
			return g.recordDecisionExtra(ctx, current, req, Defer,
				[]string{"valuable but outside the current goal; keep in the future work pool (TPR-GOAL-007)"},
				func(w factWriter) error {
					if err := g.recordDeferredWork(ctx, w, current, req); err != nil {
						return err
					}
					return g.failAt("defer.record")
				})
		}
		return g.recordDecision(ctx, current, req, Block, []string{"action is outside the current goal scope"})
	}
	return g.recordDecision(ctx, current, req, Allow, []string{"in scope and admitted under current facts"})
}

// illegalCriteria returns DR2/DR4 style violations that are illegal in every guard state.
func (g *Guard) illegalCriteria(current CurrentGoal, req AdmissionRequest, bound *BlockingBoundary) []string {
	if req.ReadOnly {
		return nil
	}
	var criteria []string
	if contains(current.Contract.OutOfScope, req.ActionClass) || contains(current.Contract.Invariants, req.ActionClass) {
		criteria = append(criteria, DriftBoundaryDrift)
	}
	if bound != nil && contains(bound.ForbiddenExpansion, req.ActionClass) {
		criteria = append(criteria, DriftBlockerDrift)
	}
	return criteria
}

// undeclaredWorkCriteria returns DR1/DR3: a mutating action that neither declares how it serves the
// current product outcome nor advances required evidence (Architecture V3 §12 signals).
func (g *Guard) undeclaredWorkCriteria(current CurrentGoal, req AdmissionRequest) []string {
	if req.ReadOnly || req.MutationClass != "" {
		return nil
	}
	if advancesRequiredEvidence(current.Contract, req) {
		return nil
	}
	var criteria []string
	if !inScopeByClass(current.Contract, req.ActionClass) {
		// Outside the contract scope and claiming no value at all: this is undeclared work.
		// A declared value outside the goal is DEFER, not drift (Product Design V5 §11).
		if req.ServesOutcome == "" {
			criteria = append(criteria, DriftScopeDrift)
		}
	} else if req.ServesOutcome == "" {
		// In scope by class, but no explainable link to the contract's product outcome.
		criteria = append(criteria, DriftOutcomeDrift)
	}
	return criteria
}

// driftFailClosed records the drift assessment, freezes the guard and answers REQUIRE_REPLAN. The
// goal itself is never mutated (acceptance scenarios 5, 6, 7).
func (g *Guard) driftFailClosed(ctx context.Context, current CurrentGoal, req AdmissionRequest,
	criteria []string) (AdmissionDecision, error) {
	assessment := DriftAssessment{
		GoalID: current.GoalID, ActionID: req.ActionID,
		ScopeDelta:    deltaText(contains(criteria, DriftScopeDrift)),
		EvidenceDelta: deltaText(hasEvidenceCriterion(criteria)),
		OutcomeDelta:  deltaText(contains(criteria, DriftOutcomeDrift)),
		BlockerDelta:  deltaText(contains(criteria, DriftBlockerDrift)),
		Criteria:      criteria, Drift: true, AssessedAt: time.Now().UTC(),
	}
	payload, err := json.Marshal(assessment)
	if err != nil {
		return AdmissionDecision{}, err
	}
	prov, err := provenance(KindDriftAssessment, map[string]any{"goal_id": current.GoalID,
		"action_id": req.ActionID, "criteria": criteria})
	if err != nil {
		return AdmissionDecision{}, err
	}
	// The drift assessment, the internal freeze and the decision that reports them are one logical
	// outcome, so they are written in a single transaction: a half-recorded drift (frozen guard without
	// its decision, or the reverse) is not observable.
	reason := "drift detected: " + req.ActionID + ", criteria=" + fmt.Sprint(criteria)
	extra := func(w factWriter) error {
		if err := w.ResolveCurrentFact(ctx, KindDriftAssessment, current.GoalID, g.scope, factstore.Fact{
			// Slice 2: unique per write. The same action id legitimately drifts more than once (e.g.
			// after a replan), and facts are append-only, so the identity may not be reused.
			ID:      fmt.Sprintf("goal:%s:drift:%s:%d", current.GoalID, req.ActionID, time.Now().UnixNano()),
			Type:    KindDriftAssessment,
			Subject: current.GoalID, Scope: g.scope, Provenance: prov, Payload: payload,
			RecordedAt: time.Now().UTC(),
		}, nil); err != nil {
			return err
		}
		if err := g.failAt("drift.assessment"); err != nil {
			return err
		}
		// Internal deterministic transition of the guard itself (not an external mutation request), so
		// it does not recurse into admission; it records its origin and reasons for provenance.
		if err := g.failAt("drift.freeze"); err != nil {
			return err
		}
		return g.freezeInternal(ctx, w, current, reason, "internal drift guard")
	}
	return g.recordDecisionExtra(ctx, current, req, RequireReplan,
		append([]string{"drift detected, guard frozen"}, criteria...), extra)
}

func deltaText(hit bool) string {
	if hit {
		return DeltaDetected
	}
	return DeltaNone
}

// hasEvidenceCriterion reports whether the deterministic Evidence Delta of the assessment is
// "delta_detected" (#121 D). It is a pure membership test over the criterion codes: no model judgement.
func hasEvidenceCriterion(criteria []string) bool {
	for _, c := range criteria {
		switch c {
		case EvidenceClaimUnsatisfied, EvidenceIdentityMismatch, EvidenceProvenanceInvalid,
			EvidenceStale, EvidenceClaimUndeclared, EvidenceWrongGoalRevision:
			return true
		}
	}
	return false
}

// recordDecision persists every decision as an append-only fact with provenance.
func (g *Guard) recordDecision(ctx context.Context, current CurrentGoal, req AdmissionRequest,
	outcome AdmissionOutcome, reasons []string) (AdmissionDecision, error) {
	return g.recordDecisionExtra(ctx, current, req, outcome, reasons, nil)
}

// recordDecisionExtra persists one admission decision together with the facts that belong to the same
// logical outcome (an internal drift freeze, a deferred-work record). Everything is written in one
// transaction, and the guard state recorded in the decision is read inside that transaction after the
// co-writes, so the decision always describes the state it actually produced. A failure at any stage
// leaves nothing visible.
func (g *Guard) recordDecisionExtra(ctx context.Context, current CurrentGoal, req AdmissionRequest,
	outcome AdmissionOutcome, reasons []string, extra func(factWriter) error) (AdmissionDecision, error) {
	var decision AdmissionDecision
	err := g.store.WithTx(ctx, func(tx *factstore.Tx) error {
		if extra != nil {
			if err := extra(tx); err != nil {
				return err
			}
		}
		state, err := g.guardStateFor(ctx, tx, current.GoalID)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(admissionPayload{Request: req, Decision: outcome, Reasons: reasons,
			Revision: current.Revision, GuardState: state, DecidedAt: time.Now().UTC(),
			ContractID: ProvenanceContractID})
		if err != nil {
			return err
		}
		prov, err := provenance(KindAdmissionDecision, map[string]any{"goal_id": current.GoalID,
			"action_id": req.ActionID, "outcome": string(outcome)})
		if err != nil {
			return err
		}
		// append-only: the same action id may be decided repeatedly (e.g. once per guard state), so the
		// fact identity is unique per write and the current projection points at the latest decision.
		factID := fmt.Sprintf("goal:%s:admission:%s:%s:%d", current.GoalID, req.ActionID, state, time.Now().UnixNano())
		if err := g.failAt("decision.write"); err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindAdmissionDecision, current.GoalID, g.scope, factstore.Fact{
			ID: factID, Type: KindAdmissionDecision, Subject: current.GoalID, Scope: g.scope,
			Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
		}, nil); err != nil {
			return err
		}
		decision = AdmissionDecision{ActionID: req.ActionID, GoalID: current.GoalID, Revision: current.Revision,
			GuardState: state, Outcome: outcome, Reasons: reasons, FactID: factID,
			DecidedAt: time.Now().UTC(), ContractID: ProvenanceContractID,
			Allowed: outcome == Allow}
		return nil
	})
	if err != nil {
		return AdmissionDecision{}, err
	}
	if decision.Allowed {
		// Only an ALLOW outcome produces mutation authority, and only for a declared mutation intent.
		decision.Grant = g.issueGrant(decision, req.MutationClass)
	}
	return decision, nil
}

func inScopeByClass(contract GoalContract, class string) bool {
	return class != "" && contains(contract.Scope, class)
}

func advancesRequiredEvidence(contract GoalContract, req AdmissionRequest) bool {
	for _, e := range req.AdvancesEvidence {
		if contains(contract.RequiredEvidence, e) {
			return true
		}
	}
	return false
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func setAllows(set *AllowedWorkSet, class string) bool {
	if set == nil {
		return false
	}
	return contains(set.AllowedWork, class)
}
