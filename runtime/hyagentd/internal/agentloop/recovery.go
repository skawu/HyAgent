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
	// LegacyCondition marks a historical durable state that recovery refuses to rewrite (R2-P1-4).
	LegacyCondition bool `json:"legacy_condition,omitempty"`
}

// LegacyCondition is one historical invariant violation that recovery refuses to rewrite: a terminal
// execution that still carries an in-flight invocation. It is reported, never repaired in place (#88 R3-P1-3).
type LegacyCondition struct {
	ExecutionID string         `json:"execution_id"`
	State       ExecutionState `json:"state"`
	// InvocationIDs lists the still-in-flight invocations found under the terminal execution.
	InvocationIDs []string `json:"invocation_ids"`
	Reason        string   `json:"reason"`
}

// RecoveryReport is the durable, explainable outcome of one recovery pass.
type RecoveryReport struct {
	WorkID             string               `json:"work_id"`
	GuardState         goalguard.GuardState `json:"guard_state"`
	Entries            []RecoveryEntry      `json:"entries,omitempty"`
	RequiresNewAttempt bool                 `json:"requires_new_attempt"`
	UncertainMutations []string             `json:"uncertain_mutations,omitempty"`
	// LegacyConditions lists historical states recovery refuses to rewrite; the caller must not treat the
	// report as a clean recovery when one is present, and recovery performed no write at all (#88 R3-P1-3).
	LegacyConditions []LegacyCondition `json:"legacy_conditions,omitempty"`
	Notes            []string          `json:"notes,omitempty"`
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
	// Whole-history, read-only preflight: a fatal legacy condition anywhere in the history means recovery
	// writes nothing at all — not even for an earlier interrupted attempt it could otherwise repair
	// (#88 R3-P1-3).
	legacy, err := l.legacyPreflight(ctx, history)
	if err != nil {
		return RecoveryReport{}, err
	}
	if len(legacy) > 0 {
		report.LegacyConditions = legacy
		report.RequiresNewAttempt = true
		report.Notes = append(report.Notes,
			"recovery aborted before any write: a terminal execution in this history still carries an "+
				"in-flight invocation, which needs an accepted reconciliation (or a bounded migration decision)")
		return report, fmt.Errorf("%w: %v", ErrLegacyCancelledInFlight, legacyExecutionIDs(legacy))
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

// legacyPreflight scans the whole execution history read-only and returns every fatal legacy condition. It
// performs no write, so a fatal condition found in a later attempt cannot leave an earlier attempt partially
// repaired (#88 R3-P1-3).
func (l *Loop) legacyPreflight(ctx context.Context, history []Execution) ([]LegacyCondition, error) {
	var out []LegacyCondition
	for _, execution := range history {
		condition, err := l.fatalLegacyCondition(ctx, execution)
		if err != nil {
			return nil, err
		}
		if condition != nil {
			out = append(out, *condition)
		}
	}
	return out, nil
}

// fatalLegacyCondition reports whether one execution violates a durable invariant: a terminal execution that
// still carries an in-flight invocation. The scan is read-only.
func (l *Loop) fatalLegacyCondition(ctx context.Context, execution Execution) (*LegacyCondition, error) {
	if !isTerminalExecutionState(execution.State) {
		return nil, nil
	}
	var started []string
	for _, invocationID := range execution.InvocationIDs {
		invocation, err := l.CurrentInvocation(ctx, invocationID)
		if err != nil {
			return nil, err
		}
		if invocation.State == InvocationStarted {
			started = append(started, invocation.InvocationID)
		}
	}
	if len(started) == 0 {
		return nil, nil
	}
	return &LegacyCondition{ExecutionID: execution.ExecutionID, State: execution.State,
		InvocationIDs: started,
		Reason: fmt.Sprintf(
			"execution %s is %s but still carries in-flight invocation(s) %v; a terminal execution has no "+
				"legal transition, so recovery refuses to rewrite it. The invocation fence stays closed and the "+
				"condition needs an accepted reconciliation (or a bounded migration decision) outside this loop",
			execution.ExecutionID, execution.State, started)}, nil
}

func isTerminalExecutionState(state ExecutionState) bool {
	for _, terminal := range terminalExecutionStates() {
		if state == terminal {
			return true
		}
	}
	return false
}

func legacyExecutionIDs(conditions []LegacyCondition) []string {
	out := make([]string, 0, len(conditions))
	for _, condition := range conditions {
		out = append(out, condition.ExecutionID)
	}
	return out
}

// recoverExecution classifies one execution and, when it was interrupted, moves it to RECOVERY_REQUIRED.
func (l *Loop) recoverExecution(ctx context.Context, execution Execution, guardState goalguard.GuardState) (*RecoveryEntry, error) {
	switch execution.State {
	case ExecSucceeded, ExecFailed, ExecRecoveryRequired, ExecFrozenReplanRequired:
		// terminal or already classified: recovery leaves it exactly as committed. A frozen execution is
		// never turned back into ACTIVE (packet §23 D).
		return nil, nil
	case ExecCancelled:
		// Unreachable after the whole-history preflight; kept as a fail-closed guard so a terminal state can
		// never be rewritten even if this ever runs (R2-P1-4, R3-P1-3).
		condition, err := l.fatalLegacyCondition(ctx, execution)
		if err != nil {
			return nil, err
		}
		if condition != nil {
			return nil, fmt.Errorf("%w: %s", ErrLegacyCancelledInFlight, condition.Reason)
		}
		return nil, nil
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
			// an invocation that is still STARTED is as unproven as one already classified UNCERTAIN, and
			// RECONCILED_APPLIED means the effect happened: none of them may be repeated for this action.
			// NOT_APPLIED is only retryable when a durable reconciliation decision recorded it: a bare
			// NOT_APPLIED (historical or hand-written state) is treated as fenced (#88 R2-P0-2).
			switch invocation.State {
			case InvocationUncertain, InvocationStarted, InvocationReconciledApplied:
			case InvocationNotApplied:
				if invocation.RecoveryDecisionID != "" {
					continue
				}
			default:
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

// ------------------------------------------------------------------------------------------------
// Uncertain-effect reconciliation (#88 R2-P0-1 / R2-P0-2).
//
// Four facts stay separate, and only all four together could release the non-repeat fence:
//
//   ArtifactExists     a file exists / a digest matches            -> provenance only, never authority
//   DecisionAuthorized an accepted gate, scoped to this exact action -> required
//   EffectObserved     a durable observation that discriminates the effect -> required
//   RetryPermitted     a separate decision, never inferred from an exit code, a cancel or APPLIED_RECONCILED
//
// This loop recognises no gate for DecisionAuthorized: no accepted authority in this repository is scoped to
// "this specific uncertain side effect may be retried", and inventing one (IAM/RBAC, a token file, a forged
// Human evidence record, a permissive fallback) is forbidden. Reconciliation therefore fails closed, the
// invocation keeps its fence, and the missing authority path is reported as a residual dependency instead of
// being papered over with a passing test.

// ReconciliationEffect is what an observation established about a fenced action's external effect.
type ReconciliationEffect string

const (
	// ReconciliationObservedNotApplied: the observation established that no side effect occurred.
	ReconciliationObservedNotApplied ReconciliationEffect = "NOT_APPLIED"
	// ReconciliationObservedApplied: the observation established that the side effect occurred.
	ReconciliationObservedApplied ReconciliationEffect = "APPLIED"
	// ReconciliationObservedInconclusive: the observation could not discriminate the effect.
	ReconciliationObservedInconclusive ReconciliationEffect = "INCONCLUSIVE"
)

// ReconciliationObservation is EffectObserved: it must be the durable Result of an observation that was
// actually executed through the loop, not a declaration or a registered-but-never-run tool.
type ReconciliationObservation struct {
	ObservationID string
	// ResultID names the durable Result of the executed observation invocation.
	ResultID string
	// Observed is what that observation established.
	Observed ReconciliationEffect
}

// ReconciliationDecision is DecisionAuthorized: an accepted gate's decision, scoped to this exact action.
type ReconciliationDecision struct {
	DecisionID string
	// Gate must name a gate the loop recognises for this purpose (see RecognisedReconciliationGates).
	Gate string
	// Outcome is what the decision establishes: the effect did not apply, or it applied and was reconciled.
	Outcome ReconciliationEffect
	// Action scoping: the decision must be bound to this goal/work/execution/invocation/action identity.
	GoalID         string
	GoalRevision   int64
	WorkID         string
	ExecutionID    string
	InvocationID   string
	ActionIdentity string
	// DecidedBy is the attributable principal the gate attributes the decision to.
	DecidedBy string
	// AppliedEffect is required when the outcome is APPLIED_RECONCILED: what happened, and how it was handled.
	AppliedEffect string
	Reason        string
}

// ReconciliationRequest is one reconciliation attempt.
type ReconciliationRequest struct {
	Decision    ReconciliationDecision
	Observation ReconciliationObservation
}

// RecognisedReconciliationGates lists the authority gates this loop accepts for releasing an uncertainty
// fence. It is empty on purpose: see the package comment above. When an accepted authority scoped to
// uncertain-effect reconciliation exists, it is added here and nothing else in this file changes.
func RecognisedReconciliationGates() []string { return nil }

// ReconcileUncertainInvocation attempts to release the non-repeat fence of one uncertain invocation. Every
// requirement is verified; when any of them cannot be established the loop writes nothing and the invocation
// stays fenced. An APPLIED_RECONCILED result never becomes "not executed": the durable state records that
// the effect happened, and the same logical action stays forbidden.
func (l *Loop) ReconcileUncertainInvocation(ctx context.Context, invocationID string,
	request ReconciliationRequest) (ToolInvocation, error) {
	invocation, err := l.CurrentInvocation(ctx, invocationID)
	if err != nil {
		return ToolInvocation{}, err
	}
	switch invocation.State {
	case InvocationUncertain, InvocationStarted:
	case InvocationReconciledApplied:
		return ToolInvocation{}, fmt.Errorf(
			"%w: invocation %s is %s: the effect already happened and was reconciled, so the same logical "+
				"action must never run again", ErrNoRetryAuthority, invocationID, invocation.State)
	default:
		return ToolInvocation{}, fmt.Errorf("%w: invocation %s is %s, which is not uncertain",
			ErrInvalidRequest, invocationID, invocation.State)
	}

	// EffectObserved: the observation must be a durable Result of an observation that actually ran.
	observation, err := l.verifyObservation(ctx, request.Observation)
	if err != nil {
		return ToolInvocation{}, err
	}

	// DecisionAuthorized: it must be attributable and bound to this exact action.
	decision := request.Decision
	if decision.DecisionID == "" || decision.DecidedBy == "" || decision.Reason == "" {
		return ToolInvocation{}, fmt.Errorf(
			"%w: a reconciliation decision needs a decision id, an attributable decider and a reason",
			ErrNoRetryAuthority)
	}
	switch decision.Outcome {
	case ReconciliationObservedNotApplied:
	case ReconciliationObservedApplied:
		if decision.AppliedEffect == "" {
			return ToolInvocation{}, fmt.Errorf(
				"%w: an APPLIED_RECONCILED decision must state the effect that was applied and reconciled",
				ErrNoRetryAuthority)
		}
	default:
		return ToolInvocation{}, fmt.Errorf("%w: unknown reconciliation outcome %q", ErrNoRetryAuthority,
			decision.Outcome)
	}
	if decision.Outcome != observation.Observed {
		return ToolInvocation{}, fmt.Errorf(
			"%w: the decision claims %s while the verified observation established %s",
			ErrNoRetryAuthority, decision.Outcome, observation.Observed)
	}
	if err := l.verifyActionScope(ctx, invocation, decision); err != nil {
		return ToolInvocation{}, err
	}

	// the gate: the loop recognises none, so this is where a genuine reconciliation stops today
	gates := RecognisedReconciliationGates()
	recognised := false
	for _, gate := range gates {
		if gate == decision.Gate {
			recognised = true
		}
	}
	if !recognised {
		return ToolInvocation{}, fmt.Errorf(
			"%w: gate %q is not an accepted authority for uncertain-effect reconciliation "+
				"(recognised gates: %v). %s: the loop cannot establish DecisionAuthorized, so invocation %s stays "+
				"UNCERTAIN and the non-repeat fence stays closed. %s: a retry would need an accepted decision "+
				"scoped to this action identity that states the effect state and explicitly permits "+
				"re-execution, and the current observation predicate cannot independently attest a semantically "+
				"matched outcome",
			ErrNoRetryAuthority, decision.Gate, gates, UnsupportedReconciliationAuthority, invocationID,
			PositiveRecoveryAvailability)
	}

	// Unreachable while no gate exists. It is implemented so that adding a gate changes nothing else.
	var updated ToolInvocation
	err = l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		var current ToolInvocation
		if _, err := readFact(ctx, tx, KindToolInvocation, invocationID, l.scope, &current); err != nil {
			return err
		}
		if current.State != InvocationUncertain && current.State != InvocationStarted {
			return fmt.Errorf("%w: invocation %s is %s", ErrInvalidRequest, invocationID, current.State)
		}
		decision.InvocationID = current.InvocationID
		decision.WorkID = current.WorkID
		decision.ExecutionID = current.ExecutionID
		decision.ActionIdentity = current.ActionIdentity
		decision.GoalID = current.GoalID
		record := RecoveryDecision{ReconciliationDecision: decision, Observation: observation,
			RecordedAt: time.Now().UTC()}
		prov, err := provenance(KindRecoveryDecision, map[string]any{
			"decision_id": record.DecisionID, "gate": record.Gate,
			"invocation_id": record.InvocationID, "execution_id": record.ExecutionID,
			"work_id": record.WorkID, "goal_id": record.GoalID, "action_identity": record.ActionIdentity,
			"outcome": string(record.Outcome), "decided_by": record.DecidedBy,
			"applied_effect": record.AppliedEffect, "reason": record.Reason,
			"observation_id": record.Observation.ObservationID, "observation_result": record.Observation.ResultID})
		if err != nil {
			return err
		}
		decisionFactID := uniqueFactID("agent:recovery:" + record.DecisionID)
		if err := tx.ResolveCurrentFact(ctx, KindRecoveryDecision, record.DecisionID, l.scope, factstore.Fact{
			ID: decisionFactID, Type: KindRecoveryDecision, Subject: record.DecisionID, Scope: l.scope,
			Provenance: prov, Payload: mustJSON(record), RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		// NOT_APPLIED may be repeated; APPLIED_RECONCILED must never be repeated. Both are recorded states,
		// never "not executed" (#88 R2-P0-2).
		if record.Outcome == ReconciliationObservedNotApplied {
			current.State = InvocationNotApplied
		} else {
			current.State = InvocationReconciledApplied
		}
		current.StateReason = fmt.Sprintf("%s by %s under gate %s (decision %s): %s",
			record.Outcome, record.DecidedBy, record.Gate, record.DecisionID, record.Reason)
		current.RecoveryDecisionID = record.DecisionID
		current.CompletedAt = time.Now().UTC()
		invocationProv, err := provenance(KindToolInvocation, map[string]any{
			"invocation_id": current.InvocationID, "execution_id": current.ExecutionID,
			"tool_id": current.ToolID, "state": string(current.State),
			"recovery_decision_id": record.DecisionID, "outcome": string(record.Outcome)})
		if err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindToolInvocation, invocationID, l.scope, factstore.Fact{
			ID: uniqueFactID("agent:invocation:" + invocationID + ":reconciled"), Type: KindToolInvocation,
			Subject: invocationID, Scope: l.scope, Provenance: invocationProv, Payload: mustJSON(current),
			RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		updated = current
		return nil
	})
	if err != nil {
		return ToolInvocation{}, err
	}
	return updated, nil
}

// verifyObservation checks EffectObserved: the observation must be the durable Result of an observation
// invocation that was actually executed through the loop, and it must discriminate the effect. A declared
// but never executed observer, a plan or a textual claim is not an observation.
func (l *Loop) verifyObservation(ctx context.Context, observation ReconciliationObservation) (ReconciliationObservation, error) {
	if observation.ResultID == "" {
		return observation, fmt.Errorf(
			"%w: no executed observation is attached, so the effect state cannot be established",
			ErrNoRetryAuthority)
	}
	switch observation.Observed {
	case ReconciliationObservedNotApplied, ReconciliationObservedApplied:
	case ReconciliationObservedInconclusive:
		return observation, fmt.Errorf("%w: the observation is inconclusive about the effect",
			ErrNoRetryAuthority)
	default:
		return observation, fmt.Errorf("%w: unknown observed effect %q", ErrNoRetryAuthority, observation.Observed)
	}
	result, err := l.CurrentResult(ctx, observation.ResultID)
	if err != nil {
		return observation, fmt.Errorf("%w: observation result %s does not exist: %v",
			ErrNoRetryAuthority, observation.ResultID, err)
	}
	if !result.ProcessStarted || result.Resolution != ResolutionResolved {
		return observation, fmt.Errorf(
			"%w: observation result %s is not the outcome of an executed observation", ErrNoRetryAuthority,
			observation.ResultID)
	}
	invocation, err := l.CurrentInvocation(ctx, result.InvocationID)
	if err != nil {
		return observation, fmt.Errorf("%w: %v", ErrNoRetryAuthority, err)
	}
	if !invocation.ReadOnly {
		return observation, fmt.Errorf(
			"%w: result %s belongs to a mutating invocation, so it is not an independent observation",
			ErrNoRetryAuthority, observation.ResultID)
	}
	if !l.tools.Declares(invocation.ToolID) {
		return observation, fmt.Errorf("%w: the observing tool %s is not declared",
			ErrNoRetryAuthority, invocation.ToolID)
	}
	return observation, nil
}

// verifyActionScope checks that the decision is bound to this exact action rather than to a resource, a
// document or a whole work (#88 R2-P0-1).
func (l *Loop) verifyActionScope(ctx context.Context, invocation ToolInvocation,
	decision ReconciliationDecision) error {
	current, err := l.guard.CurrentGoal(ctx)
	if err != nil {
		return err
	}
	switch {
	case decision.InvocationID != "" && decision.InvocationID != invocation.InvocationID:
		return fmt.Errorf("%w: the decision is about invocation %s, not %s", ErrNoRetryAuthority,
			decision.InvocationID, invocation.InvocationID)
	case decision.WorkID != "" && decision.WorkID != invocation.WorkID:
		return fmt.Errorf("%w: the decision is about work %s, not %s", ErrNoRetryAuthority,
			decision.WorkID, invocation.WorkID)
	case decision.ExecutionID != "" && decision.ExecutionID != invocation.ExecutionID:
		return fmt.Errorf("%w: the decision is about execution %s, not %s", ErrNoRetryAuthority,
			decision.ExecutionID, invocation.ExecutionID)
	case decision.ActionIdentity != "" && decision.ActionIdentity != invocation.ActionIdentity:
		return fmt.Errorf("%w: the decision is about a different action identity", ErrNoRetryAuthority)
	case decision.GoalID != "" && decision.GoalID != current.GoalID:
		return fmt.Errorf("%w: the decision is about goal %s, not %s", ErrNoRetryAuthority,
			decision.GoalID, current.GoalID)
	case decision.GoalRevision != 0 && decision.GoalRevision != current.Revision:
		return fmt.Errorf("%w: the decision was taken at goal revision %d but the current revision is %d",
			ErrNoRetryAuthority, decision.GoalRevision, current.Revision)
	}
	if decision.InvocationID == "" || decision.WorkID == "" || decision.ExecutionID == "" ||
		decision.ActionIdentity == "" || decision.GoalID == "" || decision.GoalRevision == 0 {
		return fmt.Errorf(
			"%w: the decision must be scoped to this goal revision, work, execution, invocation and action identity",
			ErrNoRetryAuthority)
	}
	return nil
}

// RecoveryDecision is the durable record of one verified reconciliation decision.
type RecoveryDecision struct {
	ReconciliationDecision
	Observation ReconciliationObservation `json:"observation"`
	RecordedAt  time.Time                 `json:"recorded_at"`
	FactID      string                    `json:"-"`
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
