package agentloop

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// Durable storage for Goal-relative Work, Execution, Session, ProviderTurn, ToolInvocation, Result and
// Produced Evidence.
//
// Identity separation (packet §4) is structural here: a Work has its own identity, an Execution is one
// attempt of a Work, a Session is disposable provider state, and an invocation/result/evidence identity is
// scoped to an execution. Nothing is collapsed into a single "task" object.
//
// Child identity lists (Work.ExecutionIDs, Execution.InvocationIDs/TurnIDs/ResultIDs) are updated inside the
// same transaction as the child write, so a reader never observes a half-linked child. This loop is
// single-writer per Work/Execution; concurrent multi-agent scheduling is explicitly out of scope (#88 has
// no multi-agent scheduler, and packet §35 forbids one).

// relation types used for auditability of the durable graph
const (
	relationExecutionOfWork    = "execution_of_work"
	relationTurnOfExecution    = "provider_turn_of_execution"
	relationInvocationOfExec   = "tool_invocation_of_execution"
	relationResultOfInvocation = "result_of_invocation"
	relationEvidenceOfResult   = "produced_evidence_of_result"
	relationSessionOfExecution = "session_of_execution"
)

// --- Goal binding -----------------------------------------------------------------------------------------

// GoalBinding is the current durable Goal state the loop must obey before doing anything.
type GoalBinding struct {
	GoalID           string
	Revision         int64
	Contract         goalguard.GoalContract
	AllowedWorkSet   *goalguard.AllowedWorkSet
	BlockingBoundary *goalguard.BlockingBoundary
}

// CurrentGoalBinding fresh-reads the current Goal, Allowed Work Set and Blocking Boundary from the Guard.
// It is called before every execution step and before every retry: the loop never caches the allowed work
// set for the lifetime of a run (packet §8).
func (l *Loop) CurrentGoalBinding(ctx context.Context) (GoalBinding, error) {
	current, err := l.guard.CurrentGoal(ctx)
	if err != nil {
		return GoalBinding{}, err
	}
	if current.GoalID == "" || current.Revision == 0 {
		return GoalBinding{}, fmt.Errorf("%w: no current goal", ErrNotFound)
	}
	binding := GoalBinding{GoalID: current.GoalID, Revision: current.Revision, Contract: current.Contract}
	allowed, err := l.guard.CurrentAllowedWorkSet(ctx)
	if err != nil {
		return GoalBinding{}, err
	}
	binding.AllowedWorkSet = allowed
	blocker, err := l.guard.CurrentBlockingBoundary(ctx)
	if err != nil {
		return GoalBinding{}, err
	}
	binding.BlockingBoundary = blocker
	return binding, nil
}

// --- Work -------------------------------------------------------------------------------------------------

// RegisterWork records one bounded unit of work under the current Goal. It fails closed when the Goal does
// not exist or the declared Goal identity is not the current one, because a Work is never goal-free.
func (l *Loop) RegisterWork(ctx context.Context, work Work) (Work, error) {
	if work.WorkID == "" || work.Title == "" {
		return Work{}, fmt.Errorf("%w: work id and title are required", ErrInvalidRequest)
	}
	var result Work
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := l.guard.CurrentGoal(ctx)
		if err != nil {
			return err
		}
		if work.GoalID == "" {
			work.GoalID = current.GoalID
		}
		if work.GoalID != current.GoalID {
			return fmt.Errorf("%w: work %s targets goal %s but the current goal is %s",
				ErrInvalidRequest, work.WorkID, work.GoalID, current.GoalID)
		}
		existing, err := l.currentWork(ctx, tx, work.WorkID)
		if err == nil {
			return fmt.Errorf("%w: work %s already exists", ErrInvalidRequest, existing.WorkID)
		}
		work.State = WorkPending
		work.Revision = 1
		work.GoalRevisionAtRegistration = current.Revision
		work.RecordedAt = time.Now().UTC()
		work.ExecutionIDs = nil
		prov, err := provenance(KindWork, map[string]any{"work_id": work.WorkID, "goal_id": work.GoalID,
			"work_class": work.WorkClass, "state": string(work.State)})
		if err != nil {
			return err
		}
		factID := uniqueFactID("agent:work:" + work.WorkID)
		if err := tx.ResolveCurrentFact(ctx, KindWork, work.WorkID, l.scope, factstore.Fact{
			ID: factID, Type: KindWork, Subject: work.WorkID, Scope: l.scope, Provenance: prov,
			Payload: mustJSON(work), RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		if err := l.failAt("work.register"); err != nil {
			return err
		}
		work.FactID = factID
		result = work
		return nil
	})
	if err != nil {
		return Work{}, err
	}
	return result, nil
}

func (l *Loop) CurrentWork(ctx context.Context, workID string) (Work, error) {
	return l.currentWork(ctx, l.store, workID)
}

func (l *Loop) currentWork(ctx context.Context, rd factReader, workID string) (Work, error) {
	if workID == "" {
		return Work{}, fmt.Errorf("%w: work id is required", ErrInvalidRequest)
	}
	var work Work
	fact, err := readFact(ctx, rd, KindWork, workID, l.scope, &work)
	if err != nil {
		return Work{}, fmt.Errorf("%w: work %s", ErrNotFound, workID)
	}
	if work.WorkID == "" {
		return Work{}, fmt.Errorf("%w: fact %s is not a work", ErrInvalidRequest, fact.ID)
	}
	work.FactID = fact.ID
	return work, nil
}

// updateWork applies a work change inside the caller's transaction.
func (l *Loop) updateWork(ctx context.Context, tx *factstore.Tx, work Work, origin string) (Work, error) {
	work.Revision++
	work.RecordedAt = time.Now().UTC()
	prov, err := provenance(KindWork, map[string]any{"work_id": work.WorkID, "goal_id": work.GoalID,
		"state": string(work.State), "origin": origin})
	if err != nil {
		return Work{}, err
	}
	factID := uniqueFactID("agent:work:" + work.WorkID)
	if err := tx.ResolveCurrentFact(ctx, KindWork, work.WorkID, l.scope, factstore.Fact{
		ID: factID, Type: KindWork, Subject: work.WorkID, Scope: l.scope, Provenance: prov,
		Payload: mustJSON(work), RecordedAt: time.Now().UTC()}, nil); err != nil {
		return Work{}, err
	}
	work.FactID = factID
	return work, nil
}

// setWorkState moves one Work to a new durable state with a reason.
func (l *Loop) setWorkState(ctx context.Context, workID string, state WorkState, reason string) (Work, error) {
	var result Work
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		work, err := l.currentWork(ctx, tx, workID)
		if err != nil {
			return err
		}
		work.State = state
		work.StateReason = reason
		updated, err := l.updateWork(ctx, tx, work, "state:"+string(state))
		if err != nil {
			return err
		}
		if err := l.failAt("work.state"); err != nil {
			return err
		}
		result = updated
		return nil
	})
	if err != nil {
		return Work{}, err
	}
	return result, nil
}

// --- Execution --------------------------------------------------------------------------------------------

// createExecution opens a new attempt for one Work inside the caller's transaction. A retry is always a new
// Execution identity with the same Work identity (packet §12).
func (l *Loop) createExecution(ctx context.Context, tx *factstore.Tx, work Work, retryReason string,
	previous *Execution, retryClass RetryClass) (Execution, Work, error) {
	attempt := len(work.ExecutionIDs) + 1
	execution := Execution{
		ExecutionID:  fmt.Sprintf("%s#%d", work.WorkID, attempt),
		WorkID:       work.WorkID,
		GoalID:       work.GoalID,
		GoalRevision: work.GoalRevisionAtRegistration,
		Attempt:      attempt,
		RetryReason:  retryReason,
		RetryClass:   retryClass,
		State:        ExecCreated,
		StateReason:  "attempt created",
		RecordedAt:   time.Now().UTC(),
	}
	if previous != nil {
		execution.PreviousExecutionID = previous.ExecutionID
		execution.GoalRevision = previous.GoalRevision
	}
	prov, err := provenance(KindExecution, map[string]any{"execution_id": execution.ExecutionID,
		"work_id": work.WorkID, "attempt": attempt, "state": string(execution.State),
		"retry_reason": retryReason})
	if err != nil {
		return Execution{}, Work{}, err
	}
	factID := uniqueFactID("agent:execution:" + execution.ExecutionID)
	if err := tx.ResolveCurrentFact(ctx, KindExecution, execution.ExecutionID, l.scope, factstore.Fact{
		ID: factID, Type: KindExecution, Subject: execution.ExecutionID, Scope: l.scope, Provenance: prov,
		Payload: mustJSON(execution), RecordedAt: time.Now().UTC()}, []factstore.FactRelation{{
		ID: uniqueFactID("agent:rel:execution-work:" + execution.ExecutionID), FromFactID: factID,
		Type: relationExecutionOfWork, ToFactID: work.FactID, Provenance: prov, RecordedAt: time.Now().UTC(),
	}}); err != nil {
		return Execution{}, Work{}, err
	}
	work.ExecutionIDs = append(work.ExecutionIDs, execution.ExecutionID)
	work.State = WorkInProgress
	work.StateReason = "attempt " + fmt.Sprint(attempt) + " created"
	updatedWork, err := l.updateWork(ctx, tx, work, "attempt-created")
	if err != nil {
		return Execution{}, Work{}, err
	}
	execution.FactID = factID
	return execution, updatedWork, nil
}

func (l *Loop) CurrentExecution(ctx context.Context, executionID string) (Execution, error) {
	return l.currentExecution(ctx, l.store, executionID)
}

func (l *Loop) currentExecution(ctx context.Context, rd factReader, executionID string) (Execution, error) {
	if executionID == "" {
		return Execution{}, fmt.Errorf("%w: execution id is required", ErrInvalidRequest)
	}
	var execution Execution
	fact, err := readFact(ctx, rd, KindExecution, executionID, l.scope, &execution)
	if err != nil {
		return Execution{}, fmt.Errorf("%w: execution %s", ErrNotFound, executionID)
	}
	if execution.ExecutionID == "" {
		return Execution{}, fmt.Errorf("%w: fact %s is not an execution", ErrInvalidRequest, fact.ID)
	}
	execution.FactID = fact.ID
	return execution, nil
}

// ExecutionHistory returns every execution attempt of one Work in attempt order.
func (l *Loop) ExecutionHistory(ctx context.Context, workID string) ([]Execution, error) {
	work, err := l.CurrentWork(ctx, workID)
	if err != nil {
		return nil, err
	}
	out := make([]Execution, 0, len(work.ExecutionIDs))
	for _, id := range work.ExecutionIDs {
		execution, err := l.CurrentExecution(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, execution)
	}
	return out, nil
}

// updateExecution persists an execution change inside the caller's transaction, validating the transition
// (packet §15: illegal transitions fail closed).
func (l *Loop) updateExecution(ctx context.Context, tx *factstore.Tx, execution Execution,
	to ExecutionState, reason string, origin string) (Execution, error) {
	if execution.State != to {
		if !transitionAllowed(execution.State, to) {
			return Execution{}, fmt.Errorf("%w: %s -> %s", ErrIllegalTransition, execution.State, to)
		}
	}
	execution.State = to
	execution.StateReason = reason
	if to == ExecRunning && execution.StartedAt.IsZero() {
		execution.StartedAt = time.Now().UTC()
	}
	for _, terminal := range terminalExecutionStates() {
		if to == terminal {
			execution.FinishedAt = time.Now().UTC()
		}
	}
	prov, err := provenance(KindExecution, map[string]any{"execution_id": execution.ExecutionID,
		"work_id": execution.WorkID, "state": string(to), "origin": origin, "reason": reason})
	if err != nil {
		return Execution{}, err
	}
	factID := uniqueFactID("agent:execution:" + execution.ExecutionID)
	if err := tx.ResolveCurrentFact(ctx, KindExecution, execution.ExecutionID, l.scope, factstore.Fact{
		ID: factID, Type: KindExecution, Subject: execution.ExecutionID, Scope: l.scope, Provenance: prov,
		Payload: mustJSON(execution), RecordedAt: time.Now().UTC()}, nil); err != nil {
		return Execution{}, err
	}
	execution.FactID = factID
	return execution, nil
}

// --- Invocation / Result / Evidence ------------------------------------------------------------------------

// startInvocation writes the execution transition and the invocation STARTED marker in one transaction
// (packet §30). The external side effect happens after this commit, so a crash inside that window is
// detectable as UNCERTAIN rather than being mistaken for "not executed".
func (l *Loop) startInvocation(ctx context.Context, execution Execution, invocation ToolInvocation) (Execution, ToolInvocation, error) {
	var updatedExec Execution
	var updatedInv ToolInvocation
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := l.currentExecution(ctx, tx, execution.ExecutionID)
		if err != nil {
			return err
		}
		invocation.RecordedAt = time.Now().UTC()
		invocation.State = InvocationStarted
		prov, err := provenance(KindToolInvocation, map[string]any{
			"invocation_id": invocation.InvocationID, "execution_id": invocation.ExecutionID,
			"tool_id": invocation.ToolID, "action_id": invocation.ActionID,
			"capability": string(invocation.Capability), "target_resource_id": invocation.TargetResource,
			"identity": invocation.Identity, "state": string(invocation.State),
			"admission_decision_fact_id": invocation.AdmissionFactID,
			"responsibility_gate":        invocation.ResponsibilityGate})
		if err != nil {
			return err
		}
		invFactID := uniqueFactID("agent:invocation:" + invocation.InvocationID)
		if err := tx.ResolveCurrentFact(ctx, KindToolInvocation, invocation.InvocationID, l.scope, factstore.Fact{
			ID: invFactID, Type: KindToolInvocation, Subject: invocation.InvocationID, Scope: l.scope,
			Provenance: prov, Payload: mustJSON(invocation), RecordedAt: time.Now().UTC()},
			[]factstore.FactRelation{{
				ID:         uniqueFactID("agent:rel:invocation-execution:" + invocation.InvocationID),
				FromFactID: invFactID, Type: relationInvocationOfExec, ToFactID: current.FactID,
				Provenance: prov, RecordedAt: time.Now().UTC(),
			}}); err != nil {
			return err
		}
		current.InvocationIDs = append(current.InvocationIDs, invocation.InvocationID)
		current.InvocationCount++
		current.StartedAt = time.Now().UTC()
		next, err := l.updateExecution(ctx, tx, current, ExecWaitingTool, "tool invocation started",
			"invocation-started")
		if err != nil {
			return err
		}
		if err := l.failAt("invocation.start"); err != nil {
			return err
		}
		invocation.FactID = invFactID
		updatedInv = invocation
		updatedExec = next
		return nil
	})
	if err != nil {
		return Execution{}, ToolInvocation{}, err
	}
	return updatedExec, updatedInv, nil
}

// completeInvocation persists the Result, the Produced Evidence links and the invocation/execution state in
// one transaction (packet §30), so a Result is never visible without its execution state.
func (l *Loop) completeInvocation(ctx context.Context, execution Execution, invocation ToolInvocation,
	result Result, evidence []ProducedEvidence, invocationState InvocationState, execState ExecutionState,
	reason string) (Execution, ToolInvocation, Result, error) {
	var (
		updatedExec Execution
		updatedInv  ToolInvocation
		updatedRes  Result
	)
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := l.currentExecution(ctx, tx, execution.ExecutionID)
		if err != nil {
			return err
		}
		result.RecordedAt = time.Now().UTC()
		// the evidence identities are folded into the Result before it is written, so the Result fact is
		// written exactly once (a second write of the same fact identity would violate immutability)
		for _, link := range evidence {
			result.ProducedEvidenceIDs = appendUnique(result.ProducedEvidenceIDs, link.EvidenceID)
			current.ProducedEvidenceIDs = appendUnique(current.ProducedEvidenceIDs, link.EvidenceID)
		}
		prov, err := provenance(KindResult, map[string]any{"result_id": result.ResultID,
			"invocation_id": result.InvocationID, "execution_id": result.ExecutionID,
			"result_state": string(result.State), "exit_status": result.ExitStatus,
			"tool_id": result.ToolID, "transport": result.Transport,
			"resolved_executable": result.ResolvedExecutable,
			"stdout_digest":       result.StdoutDigest, "stderr_digest": result.StderrDigest,
			"goal_revision": result.GoalRevision})
		if err != nil {
			return err
		}
		resFactID := uniqueFactID("agent:result:" + result.ResultID)
		if err := tx.ResolveCurrentFact(ctx, KindResult, result.ResultID, l.scope, factstore.Fact{
			ID: resFactID, Type: KindResult, Subject: result.ResultID, Scope: l.scope,
			Provenance: prov, Payload: mustJSON(result), RecordedAt: time.Now().UTC()},
			[]factstore.FactRelation{{
				ID: uniqueFactID("agent:rel:result-invocation:" + result.ResultID), FromFactID: resFactID,
				Type: relationResultOfInvocation, ToFactID: invocation.FactID, Provenance: prov,
				RecordedAt: time.Now().UTC(),
			}}); err != nil {
			return err
		}
		current.ResultIDs = append(current.ResultIDs, result.ResultID)
		for _, link := range evidence {
			link.RecordedAt = time.Now().UTC()
			linkProv, err := provenance(KindProducedEvidence, map[string]any{"link_id": link.LinkID,
				"evidence_id": link.EvidenceID, "result_id": link.ResultID, "execution_id": link.ExecutionID,
				"digest": link.Digest, "recorded_into_goal": link.RecordedIntoGoal})
			if err != nil {
				return err
			}
			linkFactID := uniqueFactID("agent:evidence:" + link.LinkID)
			if err := tx.ResolveCurrentFact(ctx, KindProducedEvidence, link.LinkID, l.scope, factstore.Fact{
				ID: linkFactID, Type: KindProducedEvidence, Subject: link.LinkID, Scope: l.scope,
				Provenance: linkProv, Payload: mustJSON(link), RecordedAt: time.Now().UTC()},
				[]factstore.FactRelation{{
					ID: uniqueFactID("agent:rel:evidence-result:" + link.LinkID), FromFactID: linkFactID,
					Type: relationEvidenceOfResult, ToFactID: resFactID, Provenance: linkProv,
					RecordedAt: time.Now().UTC(),
				}}); err != nil {
				return err
			}
		}
		invocation.State = invocationState
		invocation.StateReason = reason
		invocation.ResultID = result.ResultID
		invocation.ProducedEvidenceIDs = result.ProducedEvidenceIDs
		invocation.CompletedAt = time.Now().UTC()
		invProv, err := provenance(KindToolInvocation, map[string]any{
			"invocation_id": invocation.InvocationID, "execution_id": invocation.ExecutionID,
			"tool_id": invocation.ToolID, "state": string(invocation.State), "result_id": result.ResultID})
		if err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindToolInvocation, invocation.InvocationID, l.scope, factstore.Fact{
			ID: uniqueFactID("agent:invocation:" + invocation.InvocationID), Type: KindToolInvocation,
			Subject: invocation.InvocationID, Scope: l.scope, Provenance: invProv, Payload: mustJSON(invocation),
			RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		// A cancel, freeze or recovery that arrived while the tool was running must not reject the real
		// result: the execution keeps that phase, the Result and Evidence are committed, and the finalizer
		// decides what the phase means (#88 B3).
		target := execState
		switch current.State {
		case ExecCancelRequested, ExecFrozenReplanRequired, ExecRecoveryRequired:
			target = current.State
		}
		next, err := l.updateExecution(ctx, tx, current, target, reason, "invocation-completed")
		if err != nil {
			return err
		}
		if err := l.failAt("invocation.complete"); err != nil {
			return err
		}
		result.FactID = resFactID
		updatedRes = result
		updatedInv = invocation
		updatedExec = next
		return nil
	})
	if err != nil {
		return Execution{}, ToolInvocation{}, Result{}, err
	}
	return updatedExec, updatedInv, updatedRes, nil
}

// currentInvocation resolves one invocation projection.
func (l *Loop) currentInvocation(ctx context.Context, invocationID string) (ToolInvocation, error) {
	var invocation ToolInvocation
	fact, err := readFact(ctx, l.store, KindToolInvocation, invocationID, l.scope, &invocation)
	if err != nil {
		return ToolInvocation{}, fmt.Errorf("%w: invocation %s", ErrNotFound, invocationID)
	}
	invocation.FactID = fact.ID
	return invocation, nil
}

// CurrentInvocation exposes one invocation (used by ExplainExecution and by the recovery proof).
func (l *Loop) CurrentInvocation(ctx context.Context, invocationID string) (ToolInvocation, error) {
	return l.currentInvocation(ctx, invocationID)
}

// CurrentResult resolves one result projection.
func (l *Loop) CurrentResult(ctx context.Context, resultID string) (Result, error) {
	var result Result
	fact, err := readFact(ctx, l.store, KindResult, resultID, l.scope, &result)
	if err != nil {
		return Result{}, fmt.Errorf("%w: result %s", ErrNotFound, resultID)
	}
	result.FactID = fact.ID
	return result, nil
}

// CurrentProducedEvidence resolves one produced-evidence link.
func (l *Loop) CurrentProducedEvidence(ctx context.Context, linkID string) (ProducedEvidence, error) {
	var link ProducedEvidence
	fact, err := readFact(ctx, l.store, KindProducedEvidence, linkID, l.scope, &link)
	if err != nil {
		return ProducedEvidence{}, fmt.Errorf("%w: evidence link %s", ErrNotFound, linkID)
	}
	link.FactID = fact.ID
	return link, nil
}

// --- Session / turn ---------------------------------------------------------------------------------------

// openSession records a provider session for one execution. A session identity never replaces a Work or
// Execution identity (packet §4).
func (l *Loop) openSession(ctx context.Context, execution Execution, sessionID, providerName string) (Session, Execution, error) {
	var (
		session Session
		updated Execution
	)
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := l.currentExecution(ctx, tx, execution.ExecutionID)
		if err != nil {
			return err
		}
		session = Session{SessionID: sessionID, WorkID: current.WorkID, ExecutionID: current.ExecutionID,
			Provider: providerName, State: SessionOpen, OpenedAt: time.Now().UTC()}
		prov, err := provenance(KindSession, map[string]any{"session_id": sessionID,
			"execution_id": current.ExecutionID, "provider": providerName, "state": string(SessionOpen)})
		if err != nil {
			return err
		}
		sessFactID := uniqueFactID("agent:session:" + sessionID)
		if err := tx.ResolveCurrentFact(ctx, KindSession, sessionID, l.scope, factstore.Fact{
			ID: sessFactID, Type: KindSession, Subject: sessionID, Scope: l.scope, Provenance: prov,
			Payload: mustJSON(session), RecordedAt: time.Now().UTC()}, []factstore.FactRelation{{
			ID: uniqueFactID("agent:rel:session-execution:" + sessionID), FromFactID: sessFactID,
			Type: relationSessionOfExecution, ToFactID: current.FactID, Provenance: prov,
			RecordedAt: time.Now().UTC(),
		}}); err != nil {
			return err
		}
		current.SessionID = sessionID
		next, err := l.updateExecution(ctx, tx, current, current.State, "session opened", "session-opened")
		if err != nil {
			return err
		}
		session.FactID = sessFactID
		updated = next
		return nil
	})
	if err != nil {
		return Session{}, Execution{}, err
	}
	return session, updated, nil
}

// markSessionLost records that a provider session disappeared. Goal, Work and Execution facts are untouched.
func (l *Loop) markSessionLost(ctx context.Context, sessionID, reason string) (Session, error) {
	var session Session
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		var current Session
		if _, err := readFact(ctx, tx, KindSession, sessionID, l.scope, &current); err != nil {
			return fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
		}
		current.State = SessionLost
		current.Reason = reason
		current.ClosedAt = time.Now().UTC()
		prov, err := provenance(KindSession, map[string]any{"session_id": sessionID,
			"execution_id": current.ExecutionID, "state": string(SessionLost), "reason": reason})
		if err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindSession, sessionID, l.scope, factstore.Fact{
			ID: uniqueFactID("agent:session:" + sessionID + ":lost"), Type: KindSession, Subject: sessionID,
			Scope: l.scope, Provenance: prov, Payload: mustJSON(current),
			RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		if err := l.failAt("session.lost"); err != nil {
			return err
		}
		session = current
		return nil
	})
	if err != nil {
		return Session{}, err
	}
	return session, nil
}

// CurrentSession resolves one session projection.
func (l *Loop) CurrentSession(ctx context.Context, sessionID string) (Session, error) {
	var session Session
	fact, err := readFact(ctx, l.store, KindSession, sessionID, l.scope, &session)
	if err != nil {
		return Session{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	session.FactID = fact.ID
	return session, nil
}

// recordTurn persists one provider turn record and links it to the execution.
func (l *Loop) recordTurn(ctx context.Context, execution Execution, turn ProviderTurn) (Execution, ProviderTurn, error) {
	var (
		updated Execution
		record  ProviderTurn
	)
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := l.currentExecution(ctx, tx, execution.ExecutionID)
		if err != nil {
			return err
		}
		turn.WorkID = current.WorkID
		turn.RecordedAt = time.Now().UTC()
		prov, err := provenance(KindProviderTurn, map[string]any{"turn_id": turn.TurnID,
			"execution_id": turn.ExecutionID, "turn_number": turn.TurnNumber,
			"purpose": turn.Purpose, "proposal_count": turn.ProposalCount,
			"context_facts": turn.ContextFacts})
		if err != nil {
			return err
		}
		turnFactID := uniqueFactID("agent:turn:" + turn.TurnID)
		if err := tx.ResolveCurrentFact(ctx, KindProviderTurn, turn.TurnID, l.scope, factstore.Fact{
			ID: turnFactID, Type: KindProviderTurn, Subject: turn.TurnID, Scope: l.scope, Provenance: prov,
			Payload: mustJSON(turn), RecordedAt: time.Now().UTC()}, []factstore.FactRelation{{
			ID: uniqueFactID("agent:rel:turn-execution:" + turn.TurnID), FromFactID: turnFactID,
			Type: relationTurnOfExecution, ToFactID: current.FactID, Provenance: prov,
			RecordedAt: time.Now().UTC(),
		}}); err != nil {
			return err
		}
		current.TurnIDs = append(current.TurnIDs, turn.TurnID)
		current.TurnCount++
		// a recorded turn only returns the execution to RUNNING when it was actually waiting for a provider;
		// a cancel request, a freeze or a recovery state must not be overwritten by bookkeeping
		target := current.State
		if current.State == ExecWaitingProvider && !current.CancelRequested {
			target = ExecRunning
		}
		next, err := l.updateExecution(ctx, tx, current, target, "provider turn recorded", "turn-recorded")
		if err != nil {
			return err
		}
		turn.FactID = turnFactID
		record = turn
		updated = next
		return nil
	})
	if err != nil {
		return Execution{}, ProviderTurn{}, err
	}
	return updated, record, nil
}

// CurrentTurn resolves one provider turn projection.
func (l *Loop) CurrentTurn(ctx context.Context, turnID string) (ProviderTurn, error) {
	var turn ProviderTurn
	fact, err := readFact(ctx, l.store, KindProviderTurn, turnID, l.scope, &turn)
	if err != nil {
		return ProviderTurn{}, fmt.Errorf("%w: turn %s", ErrNotFound, turnID)
	}
	turn.FactID = fact.ID
	return turn, nil
}

func mustJSON(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(`{}`)
	}
	return raw
}

// factReader is the read surface shared by the store and an open transaction.
type factReader interface {
	GetFact(ctx context.Context, id string) (factstore.Fact, error)
	CurrentFact(ctx context.Context, kind, subjectKey, scope string) (factstore.Fact, error)
}
