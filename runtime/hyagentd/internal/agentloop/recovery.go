package agentloop

import (
	"context"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// Crash / restart recovery (packet §23/§24, TP-12).
//
// The loop never claims that every external mutation is exactly-once. Durable internal transitions are
// atomic (one Factstore transaction), but the external side effect itself is outside any database
// transaction. Therefore:
//
//   - an invocation that reached STARTED and whose tool never reported completion is UNCERTAIN when it was
//     a mutation: recovery must not repeat a high-risk side effect blindly;
//   - an execution that was AUTHORIZED but whose tool never started is never presented as executed;
//   - a completed Result/Evidence pair is intact and is not re-executed;
//   - a frozen guard stays frozen (FROZEN_REPLAN_REQUIRED never silently becomes ACTIVE).

// RecoveryEntry describes what happened to one execution during recovery.
type RecoveryEntry struct {
	ExecutionID            string         `json:"execution_id"`
	PreviousState          ExecutionState `json:"previous_state"`
	CurrentState           ExecutionState `json:"current_state"`
	UncertainInvocationIDs []string       `json:"uncertain_invocation_ids,omitempty"`
	NotExecutedIDs         []string       `json:"not_executed_invocation_ids,omitempty"`
	Reason                 string         `json:"reason"`
}

// RecoveryReport is the durable, explainable outcome of one recovery pass.
type RecoveryReport struct {
	WorkID             string               `json:"work_id"`
	GuardState         goalguard.GuardState `json:"guard_state"`
	Entries            []RecoveryEntry      `json:"entries,omitempty"`
	RequiresNewAttempt bool                 `json:"requires_new_attempt"`
	UncertainMutations []string             `json:"uncertain_mutations,omitempty"`
	Notes              []string             `json:"notes,omitempty"`
}

// RecoverWork reconciles the durable state of one Work after a crash or a restart. It performs no external
// side effect of its own: it only classifies what is certain and what is not.
func (l *Loop) RecoverWork(ctx context.Context, workID string) (RecoveryReport, error) {
	work, err := l.CurrentWork(ctx, workID)
	if err != nil {
		return RecoveryReport{}, err
	}
	guardState, err := l.guard.GuardState(ctx)
	if err != nil {
		return RecoveryReport{}, err
	}
	report := RecoveryReport{WorkID: workID, GuardState: guardState,
		Notes: []string{"work " + work.WorkID + " is " + string(work.State)}}
	history, err := l.ExecutionHistory(ctx, workID)
	if err != nil {
		return RecoveryReport{}, err
	}
	for _, execution := range history {
		entry, err := l.recoverExecution(ctx, execution, guardState)
		if err != nil {
			return RecoveryReport{}, err
		}
		if entry == nil {
			continue
		}
		report.Entries = append(report.Entries, *entry)
		report.RequiresNewAttempt = true
		report.UncertainMutations = append(report.UncertainMutations, entry.UncertainInvocationIDs...)
	}
	if guardState == goalguard.GuardFrozenReplanRequired {
		report.Notes = append(report.Notes,
			"guard is FROZEN_REPLAN_REQUIRED: recovery does not unfreeze it; an accepted replan is required")
	}
	if report.RequiresNewAttempt {
		report.Notes = append(report.Notes,
			"interrupted executions are never resumed in place: a new attempt is a new Execution identity with a new admission")
	}
	if len(report.Entries) == 0 {
		report.Notes = append(report.Notes, "no interrupted execution required recovery")
	}
	return report, nil
}

// recoverExecution classifies one execution and, when it was interrupted, moves it to RECOVERY_REQUIRED.
func (l *Loop) recoverExecution(ctx context.Context, execution Execution, guardState goalguard.GuardState) (*RecoveryEntry, error) {
	switch execution.State {
	case ExecSucceeded, ExecFailed, ExecRecoveryRequired, ExecFrozenReplanRequired:
		// terminal or already classified: recovery leaves it exactly as committed. A frozen execution is
		// never turned back into ACTIVE (packet §23 D).
		return nil, nil
	case ExecCancelled:
		// Defensive: a cancelled execution must not hide an in-flight mutation. Cancellation itself never
		// writes CANCELLED while a mutation is in flight (#88 B3), so this only has to classify state that
		// was written before that rule existed.
		if len(execution.InvocationIDs) == 0 {
			return nil, nil
		}
		uncertain, err := l.inFlightUncertain(ctx, execution)
		if err != nil {
			return nil, err
		}
		if len(uncertain) == 0 {
			return nil, nil
		}
		reason := errReason(ErrRecoveryRequired,
			"cancelled execution still carries in-flight mutation(s) %v; they may already have taken effect",
			uncertain)
		if _, err := l.classifyInFlight(ctx, execution, reason); err != nil {
			return nil, err
		}
		updated, err := l.transition(ctx, execution, ExecRecoveryRequired, reason, "recovery")
		if err != nil {
			return nil, err
		}
		if _, err := l.setWorkState(ctx, execution.WorkID, WorkFailed, reason); err != nil {
			return nil, err
		}
		return &RecoveryEntry{ExecutionID: execution.ExecutionID, PreviousState: execution.State,
			CurrentState: updated.State, UncertainInvocationIDs: uncertain, Reason: reason}, nil
	}
	entry := &RecoveryEntry{ExecutionID: execution.ExecutionID, PreviousState: execution.State}
	for _, invocationID := range execution.InvocationIDs {
		invocation, err := l.CurrentInvocation(ctx, invocationID)
		if err != nil {
			return nil, err
		}
		if invocation.State != InvocationStarted {
			continue
		}
		// STARTED means the side effect may have begun
		next := InvocationNotRun
		reason := "read-only invocation did not report completion; it is safe to re-run and is recorded as not executed"
		if invocation.Capability == CapabilityMutation {
			next = InvocationUncertain
			reason = "mutating invocation may already have taken effect; it must not be retried blindly"
			entry.UncertainInvocationIDs = append(entry.UncertainInvocationIDs, invocation.InvocationID)
		} else {
			entry.NotExecutedIDs = append(entry.NotExecutedIDs, invocation.InvocationID)
		}
		if err := l.markInvocationPostRecovery(ctx, invocation, next, reason); err != nil {
			return nil, err
		}
	}
	reason := fmt.Sprintf("interrupted while %s; %d uncertain mutation(s), %d safe-to-repeat invocation(s)",
		execution.State, len(entry.UncertainInvocationIDs), len(entry.NotExecutedIDs))
	if len(entry.UncertainInvocationIDs) > 0 {
		reason = fmt.Sprintf(
			"external side effect uncertain: %v may already have taken effect; recovery fails closed and requires an explicit new attempt",
			entry.UncertainInvocationIDs)
	}
	if execution.State == ExecAuthorized && len(entry.UncertainInvocationIDs) == 0 && len(entry.NotExecutedIDs) == 0 {
		reason = "authorized but the tool never started; the run is not presented as executed"
	}
	if guardState == goalguard.GuardFrozenReplanRequired {
		reason += "; guard is frozen, replan is required"
	}
	updated, err := l.transition(ctx, execution, ExecRecoveryRequired, reason, "recovery")
	if err != nil {
		return nil, err
	}
	entry.CurrentState = updated.State
	entry.Reason = reason
	if _, err := l.setWorkState(ctx, execution.WorkID, WorkFailed, reason); err != nil {
		return nil, err
	}
	return entry, nil
}

// uncertainAncestor reports an invocation of an *earlier* attempt of the same Work whose side effect is still
// uncertain for the same logical action. It is the fence that stops a new attempt from blindly repeating a
// mutation the loop cannot prove happened (packet §23 C / §24).
func (l *Loop) uncertainAncestor(ctx context.Context, workID, currentExecutionID, actionIdentity string) (string, error) {
	history, err := l.ExecutionHistory(ctx, workID)
	if err != nil {
		return "", err
	}
	for _, execution := range history {
		if execution.ExecutionID == currentExecutionID {
			continue
		}
		for _, invocationID := range execution.InvocationIDs {
			invocation, err := l.CurrentInvocation(ctx, invocationID)
			if err != nil {
				continue
			}
			// an invocation that is still STARTED is as unproven as one already classified UNCERTAIN:
			// the loop never observed a completion, so it cannot claim the side effect did not happen
			if invocation.State != InvocationUncertain && invocation.State != InvocationStarted {
				continue
			}
			identity := invocation.ActionIdentity
			if identity == "" {
				identity = workActionIdentity(invocation.ActionID, invocation.ToolID, invocation.TargetResource, nil)
			}
			if identity == actionIdentity {
				return invocation.InvocationID, nil
			}
		}
	}
	return "", nil
}

// RecoveryOutcome distinguishes the two and only two honest outcomes of reconciling an uncertain side
// effect: it provably did not happen, or it happened and has been reconciled. There is no third "assume it
// is fine" outcome.
type RecoveryOutcome string

const (
	// RecoveryNotApplied: the effect provably did not happen (the process never started), so the action may
	// be attempted again.
	RecoveryNotApplied RecoveryOutcome = "NOT_APPLIED"
	// RecoveryAppliedReconciled: the effect happened and has been reconciled outside the loop; the action is
	// not re-attempted blindly.
	RecoveryAppliedReconciled RecoveryOutcome = "APPLIED_RECONCILED"
)

// RecoveryEvidenceKind is the kind of verifiable basis a reconciliation decision rests on.
type RecoveryEvidenceKind string

const (
	// RecoveryEvidenceHumanDecision: a Human decision artifact (resolved under the canonical evidence dir).
	RecoveryEvidenceHumanDecision RecoveryEvidenceKind = "HUMAN_DECISION"
	// RecoveryEvidenceAcceptedAuthority: an accepted product/architecture/technology artifact in the repo.
	RecoveryEvidenceAcceptedAuthority RecoveryEvidenceKind = "ACCEPTED_AUTHORITY"
	// RecoveryEvidenceToolObservation: an observation made with a declared tool of this loop.
	RecoveryEvidenceToolObservation RecoveryEvidenceKind = "TOOL_OBSERVATION"
	// RecoveryEvidenceInvocationNotStarted: the durable invocation record itself proves the process never
	// started (a committed result with ProcessStarted=false).
	RecoveryEvidenceInvocationNotStarted RecoveryEvidenceKind = "INVOCATION_NOT_STARTED"
)

// RecoveryEvidence is one verifiable basis item. The loop checks it; a free-form string is not evidence.
type RecoveryEvidence struct {
	EvidenceID string               `json:"evidence_id"`
	Kind       RecoveryEvidenceKind `json:"kind"`
	// Locator names where the basis can be checked: an authority/Human-evidence reference, a declared tool id
	// (for TOOL_OBSERVATION), or the invocation id (for INVOCATION_NOT_STARTED).
	Locator string `json:"locator"`
	Detail  string `json:"detail,omitempty"`
	// ResolvedDigest / ResolvedPath are filled by the loop when it verifies the locator.
	ResolvedDigest string `json:"resolved_digest,omitempty"`
	ResolvedPath   string `json:"resolved_path,omitempty"`
}

// RecoveryDecision is the durable, attributable reconciliation decision that may release an uncertainty
// fence. It is written as an append-only fact together with the invocation state change.
type RecoveryDecision struct {
	DecisionID   string          `json:"decision_id"`
	InvocationID string          `json:"invocation_id"`
	WorkID       string          `json:"work_id"`
	ExecutionID  string          `json:"execution_id"`
	Outcome      RecoveryOutcome `json:"outcome"`
	// ResolvedBy is the attributable principal that made the decision (audit metadata; it is not an identity
	// or permission system).
	ResolvedBy string `json:"resolved_by"`
	// AuthorizationRef names the accepted authority that permits the reconciliation. It must resolve in this
	// workspace; an unresolvable reference authorizes nothing.
	AuthorizationRef  string `json:"authorization_ref"`
	AuthorizationPath string `json:"authorization_path,omitempty"`
	// AppliedEffect is required when the outcome is APPLIED_RECONCILED: what happened, and how it was handled.
	AppliedEffect string `json:"applied_effect,omitempty"`
	// Evidence is the verifiable basis. At least one item is required, and every item must verify.
	Evidence   []RecoveryEvidence `json:"evidence"`
	Reason     string             `json:"reason"`
	RecordedAt time.Time          `json:"recorded_at"`
	FactID     string             `json:"-"`
}

// ReconcileUncertainInvocation releases an uncertainty fence, but only on a durable, attributable and
// *verifiable* basis (#88 B2). An arbitrary string is not enough: the loop requires a resolvable
// authorization, at least one verifiable evidence item, and an explicit distinction between "the effect did
// not happen" and "the effect happened and was reconciled". If any requirement fails, the fence stays
// closed and the invocation stays UNCERTAIN.
func (l *Loop) ReconcileUncertainInvocation(ctx context.Context, invocationID string,
	decision RecoveryDecision) (ToolInvocation, RecoveryDecision, error) {
	if decision.DecisionID == "" || decision.ResolvedBy == "" || decision.Reason == "" {
		return ToolInvocation{}, RecoveryDecision{}, fmt.Errorf(
			"%w: a reconciliation needs a decision id, an attributable resolver and a reason", ErrInvalidRequest)
	}
	switch decision.Outcome {
	case RecoveryNotApplied:
	case RecoveryAppliedReconciled:
		if decision.AppliedEffect == "" {
			return ToolInvocation{}, RecoveryDecision{}, fmt.Errorf(
				"%w: an APPLIED_RECONCILED decision must state the effect that was applied and reconciled",
				ErrInvalidRequest)
		}
	default:
		return ToolInvocation{}, RecoveryDecision{}, fmt.Errorf(
			"%w: unknown reconciliation outcome %q", ErrInvalidRequest, decision.Outcome)
	}
	if len(decision.Evidence) == 0 {
		return ToolInvocation{}, RecoveryDecision{}, fmt.Errorf(
			"%w: a reconciliation needs verifiable evidence, not a statement", ErrInvalidRequest)
	}

	var (
		updated ToolInvocation
		stored  RecoveryDecision
	)
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		var current ToolInvocation
		if _, err := readFact(ctx, tx, KindToolInvocation, invocationID, l.scope, &current); err != nil {
			return fmt.Errorf("%w: invocation %s", ErrNotFound, invocationID)
		}
		if current.State != InvocationUncertain {
			return fmt.Errorf("%w: invocation %s is %s, not uncertain", ErrInvalidRequest, invocationID,
				current.State)
		}
		// the authorization must resolve in this workspace
		authority, err := l.ResolveAuthority(ctx, decision.AuthorizationRef)
		if err != nil {
			return fmt.Errorf("%w: reconciliation authorization does not resolve: %v", ErrInvalidRequest, err)
		}
		decision.AuthorizationPath = authority.Path
		// every evidence item must verify, and the loop records what it verified
		verified := make([]RecoveryEvidence, 0, len(decision.Evidence))
		for _, item := range decision.Evidence {
			checked, err := l.verifyRecoveryEvidence(ctx, tx, current, item)
			if err != nil {
				return err
			}
			verified = append(verified, checked)
		}
		decision.Evidence = verified
		decision.InvocationID = current.InvocationID
		decision.WorkID = current.WorkID
		decision.ExecutionID = current.ExecutionID
		decision.RecordedAt = time.Now().UTC()

		prov, err := provenance(KindRecoveryDecision, map[string]any{
			"decision_id": decision.DecisionID, "invocation_id": decision.InvocationID,
			"execution_id": decision.ExecutionID, "outcome": string(decision.Outcome),
			"resolved_by": decision.ResolvedBy, "authorization_ref": decision.AuthorizationRef,
			"authorization_path": authority.Path, "authorization_digest": authority.Digest,
			"applied_effect": decision.AppliedEffect, "reason": decision.Reason,
			"evidence": decision.Evidence})
		if err != nil {
			return err
		}
		decisionFactID := uniqueFactID("agent:recovery:" + decision.DecisionID)
		if err := tx.ResolveCurrentFact(ctx, KindRecoveryDecision, decision.DecisionID, l.scope, factstore.Fact{
			ID: decisionFactID, Type: KindRecoveryDecision, Subject: decision.DecisionID, Scope: l.scope,
			Provenance: prov, Payload: mustJSON(decision), RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}

		current.State = InvocationNotRun
		current.StateReason = fmt.Sprintf("reconciled as %s by %s under authority %s (decision %s): %s",
			decision.Outcome, decision.ResolvedBy, decision.AuthorizationRef, decision.DecisionID,
			decision.Reason)
		current.RecoveryDecisionID = decision.DecisionID
		current.CompletedAt = time.Now().UTC()
		invocationProv, err := provenance(KindToolInvocation, map[string]any{
			"invocation_id": current.InvocationID, "execution_id": current.ExecutionID,
			"tool_id": current.ToolID, "state": string(current.State),
			"recovery_decision_id": decision.DecisionID, "outcome": string(decision.Outcome)})
		if err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindToolInvocation, invocationID, l.scope, factstore.Fact{
			ID: uniqueFactID("agent:invocation:" + invocationID + ":reconciled"), Type: KindToolInvocation,
			Subject: invocationID, Scope: l.scope, Provenance: invocationProv, Payload: mustJSON(current),
			RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		if err := l.failAt("recovery.resolve"); err != nil {
			return err
		}
		decision.FactID = decisionFactID
		stored = decision
		updated = current
		return nil
	})
	if err != nil {
		return ToolInvocation{}, RecoveryDecision{}, err
	}
	return updated, stored, nil
}

// verifyRecoveryEvidence checks one evidence item against durable facts and resolvable artifacts. It fails
// closed: an item that cannot be verified refuses the whole reconciliation.
func (l *Loop) verifyRecoveryEvidence(ctx context.Context, tx *factstore.Tx, invocation ToolInvocation,
	item RecoveryEvidence) (RecoveryEvidence, error) {
	if item.EvidenceID == "" || item.Locator == "" {
		return RecoveryEvidence{}, fmt.Errorf("%w: every reconciliation evidence needs an id and a locator",
			ErrInvalidRequest)
	}
	switch item.Kind {
	case RecoveryEvidenceHumanDecision, RecoveryEvidenceAcceptedAuthority:
		resolved, err := l.ResolveAuthority(ctx, item.Locator)
		if err != nil {
			return RecoveryEvidence{}, fmt.Errorf("%w: evidence %s does not resolve: %v", ErrInvalidRequest,
				item.EvidenceID, err)
		}
		if item.Kind == RecoveryEvidenceHumanDecision && resolved.Kind != "HUMAN_EVIDENCE" {
			return RecoveryEvidence{}, fmt.Errorf(
				"%w: evidence %s claims a Human decision but %s is not Human evidence", ErrInvalidRequest,
				item.EvidenceID, resolved.Path)
		}
		item.ResolvedPath = resolved.Path
		item.ResolvedDigest = resolved.Digest
		return item, nil
	case RecoveryEvidenceToolObservation:
		// an observation is only verifiable when the tool that made it is declared by this loop
		if !l.tools.Declares(item.Locator) {
			return RecoveryEvidence{}, fmt.Errorf(
				"%w: evidence %s claims an observation with %q, which is not a declared tool", ErrInvalidRequest,
				item.EvidenceID, item.Locator)
		}
		return item, nil
	case RecoveryEvidenceInvocationNotStarted:
		// this is the one basis the loop can verify entirely by itself: a committed result that proves the
		// process never started means the external side effect provably did not happen
		if !invocationProvablyNotStarted(ctx, tx, l, invocation) {
			return RecoveryEvidence{}, fmt.Errorf(
				"%w: evidence %s claims the invocation never started, but the durable facts do not prove it",
				ErrInvalidRequest, item.EvidenceID)
		}
		return item, nil
	default:
		return RecoveryEvidence{}, fmt.Errorf("%w: unknown reconciliation evidence kind %q", ErrInvalidRequest,
			item.Kind)
	}
}

// invocationProvablyNotStarted reports whether durable facts prove that no process was started.
func invocationProvablyNotStarted(ctx context.Context, tx *factstore.Tx, l *Loop, invocation ToolInvocation) bool {
	if invocation.ResultID == "" {
		return false
	}
	var result Result
	if _, err := readFact(ctx, tx, KindResult, invocation.ResultID, l.scope, &result); err != nil {
		return false
	}
	return !result.ProcessStarted
}

// CurrentRecoveryDecision resolves one durable reconciliation decision (restart-safe audit surface).
func (l *Loop) CurrentRecoveryDecision(ctx context.Context, decisionID string) (RecoveryDecision, error) {
	var decision RecoveryDecision
	fact, err := readFact(ctx, l.store, KindRecoveryDecision, decisionID, l.scope, &decision)
	if err != nil {
		return RecoveryDecision{}, fmt.Errorf("%w: recovery decision %s", ErrNotFound, decisionID)
	}
	decision.FactID = fact.ID
	return decision, nil
}

// markInvocationPostRecovery records the post-crash classification of one invocation. It changes no
// execution state and produces no side effect.
func (l *Loop) markInvocationPostRecovery(ctx context.Context, invocation ToolInvocation,
	state InvocationState, reason string) error {
	return l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		var current ToolInvocation
		if _, err := readFact(ctx, tx, KindToolInvocation, invocation.InvocationID, l.scope, &current); err != nil {
			return err
		}
		current.State = state
		current.StateReason = reason
		current.CompletedAt = time.Now().UTC()
		prov, err := provenance(KindToolInvocation, map[string]any{
			"invocation_id": current.InvocationID, "execution_id": current.ExecutionID,
			"tool_id": current.ToolID, "state": string(state), "recovered": true, "reason": reason})
		if err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindToolInvocation, current.InvocationID, l.scope, factstore.Fact{
			ID:   uniqueFactID("agent:invocation:" + current.InvocationID + ":recovered"),
			Type: KindToolInvocation, Subject: current.InvocationID, Scope: l.scope, Provenance: prov,
			Payload: mustJSON(current), RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		return l.failAt("recovery.invocation")
	})
}

// ResumeProviderSession opens a fresh provider session for a new attempt after a session loss. The Goal,
// Work and Execution history are untouched: a session is disposable (packet §4, TP-12 proof A).
func (l *Loop) ResumeProviderSession(ctx context.Context, executionID string) (Session, error) {
	execution, err := l.CurrentExecution(ctx, executionID)
	if err != nil {
		return Session{}, err
	}
	if execution.SessionID != "" {
		if session, err := l.CurrentSession(ctx, execution.SessionID); err == nil && session.State == SessionOpen {
			return session, nil
		}
		if _, err := l.markSessionLost(ctx, execution.SessionID, "session abandoned before resume"); err != nil {
			return Session{}, err
		}
	}
	sessionID := fmt.Sprintf("session:%s:resume:%d", execution.ExecutionID, execution.TurnCount+1)
	session, _, err := l.openSession(ctx, execution, sessionID, "fixture-provider")
	if err != nil {
		return Session{}, err
	}
	return session, nil
}
