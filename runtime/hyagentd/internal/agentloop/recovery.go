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
	case ExecSucceeded, ExecFailed, ExecCancelled, ExecRecoveryRequired, ExecFrozenReplanRequired:
		// terminal or already classified: recovery leaves it exactly as committed. A frozen execution is
		// never turned back into ACTIVE (packet §23 D).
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

// ResolveUncertainInvocation is the *explicit* resolution of an uncertain side effect: an operator (or a
// later accepted authority) states that it did not take effect (or that it has been reconciled outside the
// loop) and the action may be attempted again. The loop never performs this resolution itself.
func (l *Loop) ResolveUncertainInvocation(ctx context.Context, invocationID, resolution string) (ToolInvocation, error) {
	if resolution == "" {
		return ToolInvocation{}, fmt.Errorf("%w: an explicit resolution is required", ErrInvalidRequest)
	}
	var updated ToolInvocation
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		var current ToolInvocation
		if _, err := readFact(ctx, tx, KindToolInvocation, invocationID, l.scope, &current); err != nil {
			return fmt.Errorf("%w: invocation %s", ErrNotFound, invocationID)
		}
		if current.State != InvocationUncertain {
			return fmt.Errorf("%w: invocation %s is %s, not uncertain", ErrInvalidRequest, invocationID,
				current.State)
		}
		current.State = InvocationNotRun
		current.StateReason = "explicitly resolved: " + resolution
		current.CompletedAt = time.Now().UTC()
		prov, err := provenance(KindToolInvocation, map[string]any{"invocation_id": current.InvocationID,
			"execution_id": current.ExecutionID, "tool_id": current.ToolID, "state": string(current.State),
			"resolved": true, "resolution": resolution})
		if err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindToolInvocation, invocationID, l.scope, factstore.Fact{
			ID: uniqueFactID("agent:invocation:" + invocationID + ":resolved"), Type: KindToolInvocation,
			Subject: invocationID, Scope: l.scope, Provenance: prov, Payload: mustJSON(current),
			RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		if err := l.failAt("recovery.resolve"); err != nil {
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
