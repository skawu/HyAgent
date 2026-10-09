package agentloop

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// The loop (packet §17). One provider turn produces zero or more proposals; each proposal is admitted
// before it may run; each authorised invocation is recorded, executed and turned into a durable Result plus
// Produced Evidence; the context is refreshed from durable facts before the next turn. Termination is
// bounded: max turns, max tool invocations, Goal Stop Conditions, cancellation, blocker/replan stop.

// RunWork starts one execution attempt for one Work and runs until a durable stop.
func (l *Loop) RunWork(ctx context.Context, workID string, budget Budget) (RunOutcome, error) {
	return l.runWork(ctx, workID, budget, "", nil)
}

// RetryWork starts a new execution attempt for the same Work (packet §12: same Work identity, new Execution
// identity, new admission). It never reuses a previous grant.
func (l *Loop) RetryWork(ctx context.Context, workID, reason string, budget Budget) (RunOutcome, error) {
	retryClass := Retryable
	return l.runWork(ctx, workID, budget, reason, &retryClass)
}

func (l *Loop) runWork(ctx context.Context, workID string, budget Budget, retryReason string,
	retryClass *RetryClass) (RunOutcome, error) {
	budget = budget.withDefaults()
	work, err := l.CurrentWork(ctx, workID)
	if err != nil {
		return RunOutcome{}, err
	}
	switch work.State {
	case WorkSucceeded, WorkCancelled:
		return RunOutcome{WorkID: work.WorkID, WorkState: work.State, StopReason: StopCompleted,
			Reasons: []string{"work is already in terminal state " + string(work.State)}}, nil
	}
	binding, err := l.CurrentGoalBinding(ctx)
	if err != nil {
		return RunOutcome{}, err
	}
	if binding.GoalID != work.GoalID {
		return RunOutcome{}, fmt.Errorf("%w: work %s belongs to goal %s but the current goal is %s",
			ErrInvalidRequest, work.WorkID, work.GoalID, binding.GoalID)
	}

	// a new attempt: same Work identity, new Execution identity
	var (
		execution Execution
		previous  *Execution
	)
	history, err := l.ExecutionHistory(ctx, workID)
	if err != nil {
		return RunOutcome{}, err
	}
	if len(history) > 0 {
		previous = &history[len(history)-1]
	}
	class := RetryClass("")
	if retryClass != nil {
		class = *retryClass
	}
	err = l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := l.currentWork(ctx, tx, workID)
		if err != nil {
			return err
		}
		created, updated, err := l.createExecution(ctx, tx, current, retryReason, previous, class)
		if err != nil {
			return err
		}
		execution = created
		work = updated
		return l.failAt("execution.create")
	})
	if err != nil {
		return RunOutcome{}, err
	}

	sessionID := fmt.Sprintf("session:%s", execution.ExecutionID)
	session, execution, err := l.openSession(ctx, execution, sessionID, "fixture-provider")
	if err != nil {
		return RunOutcome{}, err
	}
	_ = session

	invocations := 0
	for turn := 0; turn < budget.MaxTurns; turn++ {
		// fresh read before every turn: the loop must never run on cached guard truth (packet §8)
		execution, err = l.CurrentExecution(ctx, execution.ExecutionID)
		if err != nil {
			return RunOutcome{}, err
		}
		if execution.CancelRequested {
			return l.finishCancelled(ctx, work, execution, "cancel requested before the next turn")
		}
		work, err = l.CurrentWork(ctx, work.WorkID)
		if err != nil {
			return RunOutcome{}, err
		}
		binding, err = l.CurrentGoalBinding(ctx)
		if err != nil {
			return RunOutcome{}, err
		}
		if condition, hit := stopConditionReached(binding.Contract, execution); hit {
			return l.finalize(ctx, work, execution, StopConditionHit, WorkBlocked, ExecFailed,
				"goal stop condition reached: "+condition, "")
		}
		guardState, err := l.guard.GuardState(ctx)
		if err != nil {
			return RunOutcome{}, err
		}
		if guardState == goalguard.GuardFrozenReplanRequired {
			// the guard is frozen: the loop stops expanding and hands control to the explicit replan path
			return l.finalize(ctx, work, execution, StopFrozen, WorkReplanRequired,
				ExecFrozenReplanRequired, "guard is FROZEN_REPLAN_REQUIRED: explicit replan is required",
				ReplanRequired)
		}

		snapshot, err := l.refreshContext(ctx, work, execution, work.RequirementID)
		if err != nil {
			return RunOutcome{}, err
		}
		execution, err = l.transition(ctx, execution, ExecWaitingProvider, "awaiting provider turn",
			"turn-start")
		if err != nil {
			return RunOutcome{}, err
		}
		response, turnErr := l.provider.Turn(ctx, ProviderRequest{
			SessionID: execution.SessionID, ExecutionID: execution.ExecutionID, WorkID: work.WorkID,
			GoalID: binding.GoalID, GoalRevision: binding.Revision, TurnNumber: turn, Context: snapshot,
			Tools: l.tools.Specs(),
		})
		if turnErr != nil {
			return l.handleProviderFailure(ctx, work, execution, turnErr)
		}
		turnRecord := ProviderTurn{
			TurnID:        fmt.Sprintf("%s:turn:%d", execution.ExecutionID, turn+1),
			ExecutionID:   execution.ExecutionID,
			SessionID:     response.SessionID,
			GoalRevision:  binding.Revision,
			TurnNumber:    turn,
			Purpose:       "provider turn " + fmt.Sprint(turn+1),
			ProposalCount: len(response.Proposals),
			Summary:       response.Summary,
			ContextFacts:  snapshot.RefreshedFrom,
		}
		if turnRecord.SessionID == "" {
			turnRecord.SessionID = execution.SessionID
		}
		execution, _, err = l.recordTurn(ctx, execution, turnRecord)
		if err != nil {
			return RunOutcome{}, err
		}
		if len(response.Proposals) == 0 || response.Final {
			return l.finalizeWork(ctx, work, execution, response.Summary)
		}
		for _, proposal := range response.Proposals {
			invocations++
			if invocations > budget.MaxToolInvocations {
				return l.finalize(ctx, work, execution, StopBudget, WorkFailed, ExecRetryPending,
					"bounded tool invocation budget exhausted", Retryable)
			}
			outcome, stop := l.handleProposal(ctx, work, execution, proposal)
			if stop != nil {
				if stop.stopReason == StopCancelled {
					return l.finishCancelled(ctx, outcome.work, outcome.execution, stop.reason)
				}
				return l.finalize(ctx, outcome.work, outcome.execution, stop.stopReason, stop.workState,
					stop.execState, stop.reason, stop.retryClass)
			}
			work, execution = outcome.work, outcome.execution
		}
	}
	return l.finalize(ctx, work, execution, StopBudget, WorkFailed, ExecRetryPending,
		"bounded turn budget exhausted", Retryable)
}

type proposalStop struct {
	stopReason StopReason
	workState  WorkState
	execState  ExecutionState
	retryClass RetryClass
	reason     string
}

type proposalOutcome struct {
	work      Work
	execution Execution
}

// handleProposal admits, gates and (only then) executes one proposal. It returns either the updated
// Work/Execution, or a stop condition that ends the run.
func (l *Loop) handleProposal(ctx context.Context, work Work, execution Execution,
	proposal ToolProposal) (proposalOutcome, *proposalStop) {
	spec, ok := l.tools.Get(proposal.ToolID)
	if !ok {
		return proposalOutcome{work, execution}, &proposalStop{stopReason: StopFailed, workState: WorkFailed,
			execState: ExecFailed, retryClass: NonRetryable,
			reason: errReason(ErrToolNotDeclared, "tool %s is not declared", proposal.ToolID)}
	}
	toolSpec := spec.Spec()
	identity := invocationIdentity(execution.ExecutionID, proposal.ActionID, proposal.ToolID,
		proposal.TargetResourceID, proposal.Args)
	actionIdentity := workActionIdentity(proposal.ActionID, proposal.ToolID, proposal.TargetResourceID,
		proposal.Args)

	// A mutating action whose earlier attempt left an uncertain side effect must not be repeated: the loop
	// cannot prove whether it already happened, so it fails closed until an explicit resolution exists
	// (packet §23 C / §24).
	if toolSpec.Capability == CapabilityMutation {
		if uncertain, err := l.uncertainAncestor(ctx, work.WorkID, execution.ExecutionID, actionIdentity); err != nil {
			return proposalOutcome{work, execution}, &proposalStop{stopReason: StopFailed, workState: WorkFailed,
				execState: ExecFailed, reason: err.Error()}
		} else if uncertain != "" {
			return proposalOutcome{work, execution}, &proposalStop{stopReason: StopRecovery, workState: WorkFailed,
				execState: ExecRecoveryRequired, retryClass: NonRetryable,
				reason: errReason(ErrRecoveryRequired, "action %s may already have taken effect in an earlier "+
					"attempt (invocation %s); explicit resolution is required before it may run again",
					proposal.ActionID, uncertain)}
		}
	}

	// dedupe: an identical proposal inside one execution is never executed twice (packet §17, §19)
	if existing, found := l.findInvocationByIdentity(execution, identity); found {
		switch existing.State {
		case InvocationCompleted:
			updated := work
			updated.StateReason = "duplicate proposal " + proposal.ActionID + " already completed; not re-executed"
			return proposalOutcome{updated, execution}, nil
		case InvocationUncertain, InvocationStarted:
			return proposalOutcome{work, execution}, &proposalStop{stopReason: StopRecovery,
				workState: WorkFailed, execState: ExecRecoveryRequired, retryClass: NonRetryable,
				reason: errReason(ErrRecoveryRequired, "invocation %s may already have taken effect",
					existing.InvocationID)}
		default:
			return proposalOutcome{work, execution}, &proposalStop{stopReason: StopFailed,
				workState: WorkFailed, execState: ExecFailed, retryClass: NonRetryable,
				reason: errReason(ErrProposalNotAllowed, "proposal %s already recorded as %s",
					proposal.ActionID, existing.State)}
		}
	}

	// cancel check before any new mutating tool starts (packet §14)
	latest, err := l.CurrentExecution(ctx, execution.ExecutionID)
	if err != nil {
		return proposalOutcome{work, execution}, &proposalStop{stopReason: StopFailed, workState: WorkFailed,
			execState: ExecFailed, reason: err.Error()}
	}
	if latest.CancelRequested {
		return proposalOutcome{work, latest}, &proposalStop{stopReason: StopCancelled, workState: WorkCancelled,
			execState: ExecCancelRequested, reason: "cancel requested: no new tool starts"}
	}

	// ADMISSION_PENDING / AUTHORIZED are real durable phases: an action that was admitted but never ran is
	// distinguishable after a crash from one that was never admitted (packet §15, TP-12 proof B).
	latest, err = l.transition(ctx, latest, ExecAdmissionPending, "awaiting admission for "+proposal.ActionID,
		"admission-pending")
	if err != nil {
		return proposalOutcome{work, latest}, &proposalStop{stopReason: StopFailed, workState: WorkFailed,
			execState: ExecFailed, reason: err.Error()}
	}
	decision, raw, err := l.admitAction(ctx, work, latest, proposal, toolSpec)
	if err != nil {
		return proposalOutcome{work, latest}, &proposalStop{stopReason: StopFailed, workState: WorkFailed,
			execState: ExecFailed, retryClass: NonRetryable, reason: "admission error: " + err.Error()}
	}
	if !decision.Allowed {
		invState, execState, retryClass, workState, stop, reason := l.classificationForExecution(decision)
		denied, updatedExec, err := l.recordDeniedInvocation(ctx, latest, work, proposal, toolSpec, identity,
			decision, invState, execState, reason)
		if err != nil {
			return proposalOutcome{work, latest}, &proposalStop{stopReason: StopFailed, workState: WorkFailed,
				execState: ExecFailed, reason: err.Error()}
		}
		_ = denied
		return proposalOutcome{work, updatedExec}, &proposalStop{stopReason: stop, workState: workState,
			execState: execState, retryClass: retryClass, reason: reason}
	}

	// ALLOW: record the authorized phase durably before anything else may happen, so an action that was
	// admitted but never ran is distinguishable from one that was never admitted (TP-12 proof B). The
	// execution also records the revision it is actually running under.
	latest, err = l.transition(ctx, latest, ExecAuthorized, "admitted by decision "+decision.DecisionFactID,
		"authorized", func(e *Execution) { e.GoalRevision = decision.GoalRevision })
	if err != nil {
		return proposalOutcome{work, latest}, &proposalStop{stopReason: StopFailed, workState: WorkFailed,
			execState: ExecFailed, reason: err.Error()}
	}

	// authorized: resource mutations additionally need responsibility authority (packet §20)
	notes, gateErr := l.checkResponsibility(ctx, toolSpec, proposal.TargetResourceID)
	if gateErr != nil {
		reason := "responsibility gate refused the mutation: " + gateErr.Error()
		_, updatedExec, err := l.recordDeniedInvocation(ctx, latest, work, proposal, toolSpec, identity,
			decision, InvocationDenied, ExecRunning, reason)
		if err != nil {
			return proposalOutcome{work, latest}, &proposalStop{stopReason: StopFailed, workState: WorkFailed,
				execState: ExecFailed, reason: err.Error()}
		}
		return proposalOutcome{work, updatedExec}, &proposalStop{stopReason: StopFailed, workState: WorkFailed,
			execState: ExecFailed, retryClass: NonRetryable, reason: reason}
	}
	decision.Responsibility = notes

	// last cancel check immediately before the side effect
	latest, err = l.CurrentExecution(ctx, execution.ExecutionID)
	if err != nil {
		return proposalOutcome{work, execution}, &proposalStop{stopReason: StopFailed, workState: WorkFailed,
			execState: ExecFailed, reason: err.Error()}
	}
	if latest.CancelRequested && !toolSpec.readOnly() {
		return proposalOutcome{work, latest}, &proposalStop{stopReason: StopCancelled, workState: WorkCancelled,
			execState: ExecCancelRequested, reason: "cancel requested before the mutating tool started"}
	}

	outcome, err := l.executeInvocation(ctx, work, latest, proposal, toolSpec, identity, decision, raw)
	if err != nil {
		if errors.Is(err, ErrRecoveryRequired) {
			// an unfinished mutation may already have taken effect: stop the run and require recovery instead
			// of continuing on an unproven side effect
			return proposalOutcome{work, latest}, &proposalStop{stopReason: StopRecovery, workState: WorkFailed,
				execState: ExecRecoveryRequired, retryClass: NonRetryable, reason: err.Error()}
		}
		return proposalOutcome{work, latest}, &proposalStop{stopReason: StopFailed, workState: WorkFailed,
			execState: ExecFailed, retryClass: NonRetryable, reason: err.Error()}
	}
	return outcome, nil
}

func (s ToolSpec) readOnly() bool { return s.Capability == CapabilityReadOnly }

// findInvocationByIdentity looks up a previous invocation of this execution with the same dedupe identity.
func (l *Loop) findInvocationByIdentity(execution Execution, identity string) (ToolInvocation, bool) {
	for _, id := range execution.InvocationIDs {
		invocation, err := l.CurrentInvocation(context.Background(), id)
		if err != nil {
			continue
		}
		if invocation.Identity == identity {
			return invocation, true
		}
	}
	return ToolInvocation{}, false
}

// recordDeniedInvocation records a proposal that was not executed, so the refusal is durable and
// explainable (packet §29: BLOCK / REQUIRE_REPLAN / HUMAN_AUTHORITY_REQUIRED never invoke the tool).
func (l *Loop) recordDeniedInvocation(ctx context.Context, execution Execution, work Work, proposal ToolProposal,
	spec ToolSpec, identity string, decision ActionDecision, state InvocationState, execState ExecutionState,
	reason string) (ToolInvocation, Execution, error) {
	invocation := ToolInvocation{
		InvocationID:   "inv:" + identity,
		Identity:       identity,
		ActionIdentity: workActionIdentity(proposal.ActionID, proposal.ToolID, proposal.TargetResourceID, proposal.Args),
		// the unambiguous fingerprint of the exact admitted arguments, additive and independent of the legacy
		// identity (#90 R3-P0-1): a consumer that must prove the exact payload verifies this as well
		AuthorizedArgsDigest: CanonicalActionArgsDigest(proposal.Args),
		ExecutionID:          execution.ExecutionID,
		WorkID:               work.WorkID,
		GoalID:               work.GoalID,
		GoalRevision:         decision.GoalRevision,
		ActionID:             proposal.ActionID,
		ToolID:               proposal.ToolID,
		Capability:           spec.Capability,
		MutationKind:         spec.MutationKind,
		MutationClass:        spec.GovernedMutationClass,
		TargetResource:       proposal.TargetResourceID,
		ReadOnly:             spec.readOnly(),
		State:                state,
		StateReason:          reason,
		AdmissionOutcome:     string(decision.Outcome),
		AdmissionFactID:      decision.DecisionFactID,
		RecordedAt:           time.Now().UTC(),
	}
	var updated Execution
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := l.currentExecution(ctx, tx, execution.ExecutionID)
		if err != nil {
			return err
		}
		prov, err := provenance(KindToolInvocation, map[string]any{
			"invocation_id": invocation.InvocationID, "execution_id": invocation.ExecutionID,
			"tool_id": invocation.ToolID, "action_id": invocation.ActionID, "state": string(state),
			"admission_outcome": string(decision.Outcome), "admission_decision_fact_id": decision.DecisionFactID,
			"executed": false})
		if err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindToolInvocation, invocation.InvocationID, l.scope,
			factstore.Fact{ID: uniqueFactID("agent:invocation:" + invocation.InvocationID),
				Type: KindToolInvocation, Subject: invocation.InvocationID, Scope: l.scope, Provenance: prov,
				Payload: mustJSON(invocation), RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		current.InvocationIDs = append(current.InvocationIDs, invocation.InvocationID)
		current.InvocationCount++
		current.AdmissionDecisionFactID = decision.DecisionFactID
		next, err := l.updateExecution(ctx, tx, current, execState, reason, "invocation-denied")
		if err != nil {
			return err
		}
		if err := l.failAt("invocation.denied"); err != nil {
			return err
		}
		updated = next
		return nil
	})
	if err != nil {
		return ToolInvocation{}, Execution{}, err
	}
	invocation.FactID = "resp:invocation:" + invocation.InvocationID
	return invocation, updated, nil
}

// executeInvocation runs the authorized tool exactly once, records the Result and the Produced Evidence in
// one transaction with the invocation/execution state, and returns the updated work/execution.
func (l *Loop) executeInvocation(ctx context.Context, work Work, execution Execution, proposal ToolProposal,
	spec ToolSpec, identity string, decision ActionDecision, raw *goalguard.AdmissionDecision) (proposalOutcome, error) {
	tool, ok := l.tools.Get(proposal.ToolID)
	if !ok {
		return proposalOutcome{work, execution}, fmt.Errorf("%w: tool %s", ErrToolNotDeclared, proposal.ToolID)
	}
	invocation := ToolInvocation{
		InvocationID:   "inv:" + identity,
		Identity:       identity,
		ActionIdentity: workActionIdentity(proposal.ActionID, proposal.ToolID, proposal.TargetResourceID, proposal.Args),
		// the unambiguous fingerprint of the exact admitted arguments, additive and independent of the legacy
		// identity (#90 R3-P0-1): a consumer that must prove the exact payload verifies this as well
		AuthorizedArgsDigest: CanonicalActionArgsDigest(proposal.Args),
		ExecutionID:          execution.ExecutionID,
		WorkID:               work.WorkID,
		GoalID:               work.GoalID,
		GoalRevision:         decision.GoalRevision,
		ActionID:             proposal.ActionID,
		ToolID:               proposal.ToolID,
		Capability:           spec.Capability,
		MutationKind:         spec.MutationKind,
		MutationClass:        spec.GovernedMutationClass,
		TargetResource:       proposal.TargetResourceID,
		ReadOnly:             spec.readOnly(),
		AdmissionOutcome:     string(decision.Outcome),
		AdmissionFactID:      decision.DecisionFactID,
	}
	if len(decision.Responsibility) > 0 {
		invocation.ResponsibilityGate = joinReasons(decision.Responsibility)
	}
	if !decision.Allowed {
		return proposalOutcome{work, execution}, fmt.Errorf("%w: %s", ErrNotAuthorized, proposal.ToolID)
	}
	if spec.GovernedMutationClass != "" && (raw == nil || raw.Grant == nil) {
		// a governed Goal Guard mutation is only permitted by an admission Grant
		return proposalOutcome{work, execution}, fmt.Errorf(
			"%w: governed mutation %s has no admission grant", ErrNotAuthorized, spec.GovernedMutationClass)
	}
	// the authority must still describe current facts: a decision taken at an older Goal revision is stale
	if current, err := l.guard.CurrentGoal(ctx); err != nil {
		return proposalOutcome{work, execution}, err
	} else if current.Revision != decision.GoalRevision {
		return proposalOutcome{work, execution}, fmt.Errorf(
			"%w: admission was decided at goal revision %d but the current revision is %d",
			ErrNotAuthorized, decision.GoalRevision, current.Revision)
	}

	startedExec, startedInv, err := l.startInvocation(ctx, execution, invocation)
	if err != nil {
		return proposalOutcome{work, execution}, err
	}
	started := time.Now().UTC()
	outcome := tool.Invoke(ctx, ToolRequest{
		InvocationID:     startedInv.InvocationID,
		ExecutionID:      execution.ExecutionID,
		WorkID:           work.WorkID,
		GoalID:           work.GoalID,
		GoalRevision:     decision.GoalRevision,
		ActionID:         proposal.ActionID,
		TargetResourceID: proposal.TargetResourceID,
		Args:             proposal.Args,
	})
	finished := time.Now().UTC()

	result := Result{
		ResultID:           fmt.Sprintf("%s:result:%d", startedInv.InvocationID, len(startedExec.ResultIDs)+1),
		InvocationID:       startedInv.InvocationID,
		ExecutionID:        startedExec.ExecutionID,
		WorkID:             work.WorkID,
		GoalID:             work.GoalID,
		GoalRevision:       decision.GoalRevision,
		ToolID:             proposal.ToolID,
		ResolvedExecutable: outcome.ResolvedExecutable,
		Transport:          outcome.Transport,
		ExitStatus:         outcome.ExitStatus,
		StdoutDigest:       digestText(outcome.Stdout),
		StderrDigest:       digestText(outcome.Stderr),
		StdoutExcerpt:      excerpt(outcome.Stdout, 256),
		StderrExcerpt:      excerpt(outcome.Stderr, 256),
		Assertion:          outcome.Assertion,
		Summary:            outcome.Summary,
		Resolution:         outcome.Resolution,
		ProcessStarted:     outcome.Started,
		AssertionSatisfied: outcome.AssertionSatisfied,
		DeclaredSideEffect: outcome.SideEffect,
		StartedAt:          started,
		FinishedAt:         finished,
	}
	result.State = classifyResult(outcome)
	// only the state the loop can justify is acted on: a started action's self-declared "no effect" is kept as
	// provenance and never lets the invocation out of the fence (#88 R3-P0-2)
	result.SideEffect, result.SideEffectBasis = TrustedSideEffect(outcome, result.State)

	invocationState := InvocationCompleted
	execState := ExecRunning
	switch {
	case result.State == ResultPass:
		invocationState = InvocationCompleted
	case spec.Capability == CapabilityMutation && outcome.Started:
		// A started mutation that did not pass may have partially changed external state — including a command
		// that exited non-zero. The Result stays truthful (COMMAND_FAILED / ASSERTION_FAILED) while the side
		// effect is UNCERTAIN and the non-repeat fence is closed (#88 R2-P0-3). A tool's self-declared
		// "no effect" cannot change this: the loop has no independent accepted proof of a no-effect outcome
		// (#88 R3-P0-2).
		invocationState = InvocationUncertain
		execState = ExecRecoveryRequired
	default:
		// nothing was started (unresolved command, refused start, unconfigured transport): a plain failure
		invocationState = InvocationFailed
	}

	var links []ProducedEvidence
	for _, evidenceID := range outcome.ProducedEvidence {
		links = append(links, ProducedEvidence{
			LinkID:       fmt.Sprintf("%s:evidence:%s", startedInv.InvocationID, evidenceID),
			EvidenceID:   evidenceID,
			ResultID:     result.ResultID,
			InvocationID: startedInv.InvocationID,
			ExecutionID:  startedExec.ExecutionID,
			WorkID:       work.WorkID,
			GoalID:       work.GoalID,
			GoalRevision: decision.GoalRevision,
			Digest:       result.StdoutDigest,
			Source:       proposal.ToolID,
		})
	}

	startedInv.Resolution = outcome.Resolution
	startedInv.ProcessStarted = outcome.Started
	startedInv.AssertionSatisfied = outcome.AssertionSatisfied
	startedInv.SideEffect = result.SideEffect
	startedInv.SideEffectBasis = result.SideEffectBasis
	startedInv.ExitStatus = outcome.ExitStatus
	reason := "invocation " + string(invocationState) + " (" + string(result.State) + ")"
	execution, invocation, result, err = l.completeInvocation(ctx, startedExec, startedInv, result, links,
		invocationState, execState, reason)
	if err != nil {
		return proposalOutcome{work, execution}, err
	}
	_ = invocation

	// produced evidence that the goal contract requires is recorded into the guard through the accepted
	// admission path; a denial simply leaves the requirement unsatisfied
	if len(links) > 0 && result.State == ResultPass {
		if _, err := l.recordGoalEvidence(ctx, work, execution, links); err != nil {
			return proposalOutcome{work, execution}, err
		}
		execution, err = l.CurrentExecution(ctx, execution.ExecutionID)
		if err != nil {
			return proposalOutcome{work, execution}, err
		}
	}

	work, err = l.CurrentWork(ctx, work.WorkID)
	if err != nil {
		return proposalOutcome{work, execution}, err
	}
	if invocationState == InvocationUncertain {
		return proposalOutcome{work, execution}, fmt.Errorf(
			"%w: invocation %s started and did not complete; it may already have taken effect",
			ErrRecoveryRequired, invocation.InvocationID)
	}
	if result.State != ResultPass {
		// a failed action does not fail the Goal: the Work records the failure and the loop decides next
		work.StateReason = "last action " + proposal.ToolID + " finished as " + string(result.State)
		if updated, err := l.setWorkState(ctx, work.WorkID, work.State, work.StateReason); err == nil {
			work = updated
		}
	}
	return proposalOutcome{work, execution}, nil
}

// classifyInFlightInvocations classifies every invocation of an execution that is still STARTED. A
// mutating invocation becomes UNCERTAIN and is reported, because the loop never observed its completion; a
// read-only invocation is safe to repeat and is recorded as not executed. It is used by run finalization,
// by cancellation and by recovery, so all three agree on the same rule.
func (l *Loop) classifyInFlightInvocations(ctx context.Context, tx *factstore.Tx, execution Execution) ([]string, error) {
	var uncertain []string
	for _, invocationID := range execution.InvocationIDs {
		invocation, err := l.currentInvocationTx(ctx, tx, invocationID)
		if err != nil || invocation.State != InvocationStarted {
			continue
		}
		next := InvocationNotRun
		note := "read-only invocation did not report completion; it may safely run again"
		if invocation.Capability == CapabilityMutation {
			next = InvocationUncertain
			note = "mutating invocation did not report completion; it may already have taken effect"
			uncertain = append(uncertain, invocation.InvocationID)
		}
		invocation.State = next
		invocation.StateReason = note
		invocation.CompletedAt = time.Now().UTC()
		invocationProv, err := provenance(KindToolInvocation, map[string]any{
			"invocation_id": invocation.InvocationID, "execution_id": invocation.ExecutionID,
			"tool_id": invocation.ToolID, "state": string(next), "classified_at": "in-flight-classification"})
		if err != nil {
			return nil, err
		}
		if err := tx.ResolveCurrentFact(ctx, KindToolInvocation, invocation.InvocationID, l.scope,
			factstore.Fact{ID: uniqueFactID("agent:invocation:" + invocation.InvocationID + ":classified"),
				Type: KindToolInvocation, Subject: invocation.InvocationID, Scope: l.scope,
				Provenance: invocationProv, Payload: mustJSON(invocation),
				RecordedAt: time.Now().UTC()}, nil); err != nil {
			return nil, err
		}
	}
	return uncertain, nil
}

// classifyInFlight persists the classification of the still-STARTED invocations of one execution in its own
// transaction. Recovery uses it for state written before the cancellation rule existed.
func (l *Loop) classifyInFlight(ctx context.Context, execution Execution, _ string) ([]string, error) {
	var uncertain []string
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := l.currentExecution(ctx, tx, execution.ExecutionID)
		if err != nil {
			return err
		}
		uncertain, err = l.classifyInFlightInvocations(ctx, tx, current)
		return err
	})
	if err != nil {
		return nil, err
	}
	return uncertain, nil
}

// inFlightUncertain reports the still-STARTED mutating invocations of one execution, without changing state.
func (l *Loop) inFlightUncertain(ctx context.Context, execution Execution) ([]string, error) {
	var uncertain []string
	for _, invocationID := range execution.InvocationIDs {
		invocation, err := l.CurrentInvocation(ctx, invocationID)
		if err != nil {
			return nil, err
		}
		if invocation.State == InvocationStarted && invocation.Capability == CapabilityMutation {
			uncertain = append(uncertain, invocation.InvocationID)
		}
	}
	return uncertain, nil
}

// currentInvocationTx reads one invocation through an open transaction.
func (l *Loop) currentInvocationTx(ctx context.Context, tx *factstore.Tx, invocationID string) (ToolInvocation, error) {
	var invocation ToolInvocation
	if _, err := readFact(ctx, tx, KindToolInvocation, invocationID, l.scope, &invocation); err != nil {
		return ToolInvocation{}, err
	}
	return invocation, nil
}

// classifyResult applies the accepted validation-command truthfulness rule (#104/#105, AGENTS.md):
// command resolution → process invocation → exit-code validation → semantic assertion evaluation.
//
// The outcomes stay mutually distinguishable and never collapse into PASS:
//
//	TOOL_NOT_FOUND   the executable could not be resolved
//	COMMAND_FAILED   nothing was started, or the exit status was rejected
//	ASSERTION_FAILED the command ran and exited acceptably but the assertion did not hold
//	PASS             resolved + started + exit accepted + assertion satisfied
//
// A tool that does not attest resolution or start cannot be PASS, and a satisfied assertion with empty
// output is a legitimate PASS: empty output is not absence of execution.
func classifyResult(outcome ToolOutcome) ResultState {
	switch outcome.Resolution {
	case ResolutionNotFound:
		return ResultToolNotFound
	case ResolutionResolved:
		// continue with the invocation and assertion gates
	default:
		// no resolution attestation at all: nothing was proven to exist, so nothing can be PASS
		return ResultCommandFailed
	}
	if !outcome.Started || outcome.ResolvedExecutable == "" {
		return ResultCommandFailed
	}
	if outcome.Err != nil {
		return ResultCommandFailed
	}
	if outcome.Inconclusive {
		return ResultInconclusive
	}
	if outcome.ExitStatus != 0 {
		return ResultCommandFailed
	}
	if !outcome.AssertionSatisfied {
		return ResultAssertionFailed
	}
	return ResultPass
}

// recordGoalEvidence records required produced evidence into the Goal Guard through admission.
func (l *Loop) recordGoalEvidence(ctx context.Context, work Work, execution Execution,
	links []ProducedEvidence) ([]ProducedEvidence, error) {
	current, err := l.guard.CurrentGoal(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ProducedEvidence, 0, len(links))
	for _, link := range links {
		if !contains(work.RequiredEvidence, link.EvidenceID) {
			// evidence the current Work does not require: recorded as a link only, and remembered as a
			// deferred/future candidate by the guard's own drift rules if it is not required at all
			out = append(out, link)
			continue
		}
		if existing, err := l.guard.CurrentEvidence(ctx, link.EvidenceID); err == nil && existing != nil {
			// the goal already holds current evidence for this identity at this revision: an evidence record
			// is immutable per (goal, evidence, revision), so it is not written twice
			link.RecordedIntoGoal = true
			if err := l.updateProducedEvidenceLink(ctx, link); err != nil {
				return nil, err
			}
			out = append(out, link)
			continue
		}
		decision, raw, err := l.admitAction(ctx, work, execution, ToolProposal{
			ActionID: "evidence:" + link.EvidenceID, ToolID: "evidence.record",
		}, ToolSpec{ToolID: "evidence.record", Capability: CapabilityMutation,
			GovernedMutationClass: goalguard.MutationEvidence})
		if err != nil {
			return nil, err
		}
		if !decision.Allowed || raw == nil || raw.Grant == nil {
			link.RecordedIntoGoal = false
			out = append(out, link)
			continue
		}
		record := goalguard.EvidenceRecord{
			EvidenceID: link.EvidenceID,
			GoalID:     current.GoalID,
			Revision:   current.Revision,
			Source:     link.Source,
			Detail:     "produced by tool invocation " + link.InvocationID + " (digest " + link.Digest + ")",
		}
		if _, err := l.guard.RecordEvidence(ctx, raw.Grant, record); err != nil {
			return nil, err
		}
		link.RecordedIntoGoal = true
		// The link flag is a cached projection of the authoritative guard fact: the Goal Guard stays the
		// only truth for whether required evidence exists, and a failed update leaves the flag false, which
		// is the fail-closed direction.
		if err := l.updateProducedEvidenceLink(ctx, link); err != nil {
			return nil, err
		}
		out = append(out, link)
	}
	return out, nil
}

// updateProducedEvidenceLink persists a new revision of one produced-evidence link.
func (l *Loop) updateProducedEvidenceLink(ctx context.Context, link ProducedEvidence) error {
	return l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		linkProv, err := provenance(KindProducedEvidence, map[string]any{"link_id": link.LinkID,
			"evidence_id": link.EvidenceID, "result_id": link.ResultID, "execution_id": link.ExecutionID,
			"digest": link.Digest, "recorded_into_goal": link.RecordedIntoGoal, "revision": "update"})
		if err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindProducedEvidence, link.LinkID, l.scope, factstore.Fact{
			ID: uniqueFactID("agent:evidence:" + link.LinkID + ":goal"), Type: KindProducedEvidence,
			Subject: link.LinkID, Scope: l.scope, Provenance: linkProv, Payload: mustJSON(link),
			RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		return l.failAt("evidence.link.update")
	})
}

// handleProviderFailure classifies a turn failure and stops the run accordingly.
func (l *Loop) handleProviderFailure(ctx context.Context, work Work, execution Execution,
	turnErr error) (RunOutcome, error) {
	if errors.Is(turnErr, context.Canceled) || ctx.Err() != nil {
		return l.finishCancelled(ctx, work, execution, "context cancelled during a provider turn")
	}
	class := classifyRunError(turnErr)
	if class == Retryable {
		// a lost session is durable provider state; the Goal, Work and Execution history are untouched
		if execution.SessionID != "" {
			if _, err := l.markSessionLost(ctx, execution.SessionID, turnErr.Error()); err != nil {
				return RunOutcome{}, err
			}
		}
		return l.finalize(ctx, work, execution, StopRetryPending, WorkInProgress, ExecRetryPending,
			"transient provider failure: "+turnErr.Error(), Retryable)
	}
	return l.finalize(ctx, work, execution, StopFailed, WorkFailed, ExecFailed,
		"provider failure: "+turnErr.Error(), NonRetryable)
}

// finalizeWork decides whether the Work may be closed successfully. A provider turn that says it is done is
// not a completion basis: the Work needs a durable, auditable basis (#88 B4, R3-P0-1):
//
//	EVIDENCE_BACKED    every required evidence identity is current in the Goal Guard
//	ACTION_BACKED      results mapped to this Work's declared obligations: an admitted mutating action whose
//	                   effect was applied and which produced the evidence the Work declared
//	AUTHORIZED_NO_OP   requires an accepted Work-satisfaction authority; none exists, so it fails closed with
//	                   UnsupportedNoOpAuthorityPath (#88 R3-P0-1)
//
// Anything else fails and the reason names what is missing.
func (l *Loop) finalizeWork(ctx context.Context, work Work, execution Execution, summary string) (RunOutcome, error) {
	basis, authority, facts, err := l.completionBasis(ctx, work, execution)
	if err != nil {
		return l.finalize(ctx, work, execution, StopFailed, WorkFailed, ExecFailed, err.Error(), NonRetryable)
	}
	reason := "work completed"
	if summary != "" {
		reason = "work completed: " + summary
	}
	reason += " [" + string(basis) + "]"
	return l.finalize(ctx, work, execution, StopCompleted, WorkSucceeded, ExecSucceeded, reason, "",
		func(w *Work) {
			w.CompletionBasis = basis
			w.CompletionAuthority = authority
			w.CompletionFacts = facts
		})
}

// completionBasis determines the durable, auditable basis for closing a Work, or explains why it cannot be
// closed. It never consults the provider's self-report.
func (l *Loop) completionBasis(ctx context.Context, work Work, execution Execution) (CompletionBasis, string, []string, error) {
	if len(work.RequiredEvidence) > 0 {
		missing, err := l.missingRequiredEvidence(ctx, work)
		if err != nil {
			return "", "", nil, err
		}
		if len(missing) > 0 {
			return "", "", nil, fmt.Errorf("%w: %v", ErrMissingEvidence, missing)
		}
		facts := make([]string, 0, len(work.RequiredEvidence))
		for _, evidenceID := range work.RequiredEvidence {
			if record, err := l.guard.CurrentEvidence(ctx, evidenceID); err == nil && record != nil {
				facts = append(facts, evidenceID+"@"+record.FactID)
			}
		}
		return CompletionEvidenceBacked, "", facts, nil
	}
	// No-op completion: the caller's declaration and an accepted *requirement* are not Work completion
	// authority. Closing a Work without new action needs an accepted authority scoped to this Work's declared
	// outcome, action class and goal revision; the loop recognises none, so it fails closed and names the gap
	// instead of authorizing completion from a bool plus a related requirement (#88 R3-P0-1).
	if work.NoOpCompletion {
		return "", "", nil, fmt.Errorf(
			"%w: %s: a no-op completion needs an accepted Work-satisfaction authority scoped to goal %s "+
				"revision %d, work %s, action class %q and the declared outcome %q; Requirement Realization "+
				"acceptance is requirement truth, not a Work completion grant, so this Work cannot be closed "+
				"as satisfied by declaration",
			ErrNoCompletionBasis, UnsupportedNoOpAuthorityPath, work.GoalID,
			work.GoalRevisionAtRegistration, work.WorkID, work.ActionClass, work.ServesOutcome)
	}
	return l.actionBackedBasis(ctx, work, execution)
}

// actionBackedBasis closes a Work that declared no required evidence from results that are semantically mapped
// to what the Work declared (#88 R3-P0-1). A result qualifies only when it is a PASS from an invocation that
// Goal Guard admitted for this Work, whose capability satisfies the Work's declared mutation obligation, whose
// effect was actually applied, and which produced the evidence the Work declared it would advance. A read-only
// pass can therefore never close a Work that promised a workspace change, and an unrelated action cannot close
// a Work whose declared evidence it did not produce.
func (l *Loop) actionBackedBasis(ctx context.Context, work Work,
	execution Execution) (CompletionBasis, string, []string, error) {
	current, err := l.CurrentExecution(ctx, execution.ExecutionID)
	if err != nil {
		return "", "", nil, err
	}
	var facts, rejected []string
	for _, resultID := range current.ResultIDs {
		result, err := l.CurrentResult(ctx, resultID)
		if err != nil {
			continue
		}
		if result.State != ResultPass {
			continue
		}
		invocation, err := l.CurrentInvocation(ctx, result.InvocationID)
		if err != nil {
			continue
		}
		switch {
		case invocation.State != InvocationCompleted:
			rejected = append(rejected, resultID+" (invocation is "+string(invocation.State)+")")
			continue
		case invocation.AdmissionOutcome != string(goalguard.Allow) || invocation.AdmissionFactID == "":
			rejected = append(rejected, resultID+" (the action was not admitted for this work)")
			continue
		case work.MutatesWorkspace && invocation.ReadOnly:
			rejected = append(rejected, resultID+" (read-only: the work declared a workspace change)")
			continue
		case work.MutatesWorkspace && result.SideEffect != SideEffectApplied:
			rejected = append(rejected, resultID+" (no trusted evidence that the change was applied)")
			continue
		}
		if len(work.AdvancesEvidence) > 0 {
			produced := map[string]bool{}
			for _, evidenceID := range result.ProducedEvidenceIDs {
				produced[evidenceID] = true
			}
			matched := ""
			for _, evidenceID := range work.AdvancesEvidence {
				if produced[evidenceID] {
					matched = evidenceID
					break
				}
			}
			if matched == "" {
				rejected = append(rejected, resultID+" (it did not produce the evidence this work declared: "+
					fmt.Sprint(work.AdvancesEvidence)+")")
				continue
			}
			facts = append(facts, resultID+"@"+string(result.State)+" evidence="+matched+
				" invocation="+invocation.InvocationID+" decision="+invocation.AdmissionFactID)
			continue
		}
		facts = append(facts, resultID+"@"+string(result.State)+" invocation="+invocation.InvocationID+
			" decision="+invocation.AdmissionFactID)
	}
	if len(facts) == 0 {
		detail := "no result was mapped to this work's declared obligations"
		if len(rejected) > 0 {
			detail = "no result was mapped to this work's declared obligations; rejected: " + fmt.Sprint(rejected)
		}
		return "", "", nil, fmt.Errorf(
			"%w: %s (the work declares no required evidence, has no Work-satisfaction authority and produced "+
				"no obligation-mapped successful action result)", ErrNoCompletionBasis, detail)
	}
	return CompletionActionBacked, "", facts, nil
}

func (l *Loop) missingRequiredEvidence(ctx context.Context, work Work) ([]string, error) {
	var missing []string
	for _, evidenceID := range work.RequiredEvidence {
		record, err := l.guard.CurrentEvidence(ctx, evidenceID)
		if err != nil || record == nil {
			missing = append(missing, evidenceID)
		}
	}
	return missing, nil
}

// finalize writes the durable end state for one run in one transaction. Optional mutators adjust the Work
// inside the same transaction, so a completion basis is committed together with the state it explains.
func (l *Loop) finalize(ctx context.Context, work Work, execution Execution, stop StopReason,
	workState WorkState, execState ExecutionState, reason string, retryClass RetryClass,
	mutate ...func(*Work)) (RunOutcome, error) {
	var (
		updatedWork      Work
		updatedExecution Execution
	)
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		currentWork, err := l.currentWork(ctx, tx, work.WorkID)
		if err != nil {
			return err
		}
		currentExec, err := l.currentExecution(ctx, tx, execution.ExecutionID)
		if err != nil {
			return err
		}
		currentExec.StopReason = stop
		currentExec.RetryClass = retryClass
		// No path may present an unfinished external side effect as done or as safely cancelled: an
		// invocation that is still STARTED is classified before the run state is written (packet §23 C/§24,
		// #88 B3).
		uncertain, err := l.classifyInFlightInvocations(ctx, tx, currentExec)
		if err != nil {
			return err
		}
		if len(uncertain) > 0 {
			execState = ExecRecoveryRequired
			reason = errReason(ErrRecoveryRequired,
				"%s; uncertain mutation(s) %v require an explicit decision before the action runs again",
				reason, uncertain)
		}
		nextExec, err := l.updateExecution(ctx, tx, currentExec, execState, reason, "run-finalized")
		if err != nil {
			return err
		}
		currentWork.State = workState
		currentWork.StateReason = reason
		for _, apply := range mutate {
			apply(&currentWork)
		}
		nextWork, err := l.updateWork(ctx, tx, currentWork, "run-finalized")
		if err != nil {
			return err
		}
		if err := l.failAt("run.finalize"); err != nil {
			return err
		}
		updatedExecution = nextExec
		updatedWork = nextWork
		return nil
	})
	if err != nil {
		return RunOutcome{}, err
	}
	outcome := RunOutcome{WorkID: updatedWork.WorkID, ExecutionID: updatedExecution.ExecutionID,
		Attempt: updatedExecution.Attempt, WorkState: updatedWork.State,
		Execution: updatedExecution.State, StopReason: stop, RetryClass: retryClass,
		CompletionBasis: updatedWork.CompletionBasis, CompletionFacts: updatedWork.CompletionFacts,
		Reasons: []string{reason}}
	if blocker, err := l.guard.CurrentBlockingBoundary(ctx); err == nil && blocker != nil {
		outcome.BlockedWork = blocker.AffectedWork
	}
	return outcome, nil
}

// finishCancelled records a durable cancel outcome. Cancelling never erases execution history (packet §14),
// and it never hides an unfinished mutation: the finalizer classifies in-flight invocations and turns the
// execution into RECOVERY_REQUIRED instead of terminal CANCELLED when a mutation may already have taken
// effect (#88 B3).
func (l *Loop) finishCancelled(ctx context.Context, work Work, execution Execution, reason string) (RunOutcome, error) {
	latest, err := l.CurrentExecution(ctx, execution.ExecutionID)
	if err != nil {
		return RunOutcome{}, err
	}
	if latest.State != ExecCancelRequested && latest.State != ExecCancelled {
		latest, err = l.transition(ctx, latest, ExecCancelRequested, reason, "cancel-requested")
		if err != nil {
			return RunOutcome{}, err
		}
	}
	uncertain, err := l.inFlightUncertain(ctx, latest)
	if err != nil {
		return RunOutcome{}, err
	}
	if len(uncertain) > 0 {
		stopReason := errReason(ErrRecoveryRequired,
			"cancel observed while %v may already have taken effect; the execution requires recovery", uncertain)
		return l.finalize(ctx, work, latest, StopRecovery, WorkFailed, ExecRecoveryRequired, stopReason,
			NonRetryable)
	}
	if latest.State != ExecCancelled {
		latest, err = l.transition(ctx, latest, ExecCancelled, reason, "cancelled")
		if err != nil {
			return RunOutcome{}, err
		}
	}
	return l.finalize(ctx, work, latest, StopCancelled, WorkCancelled, ExecCancelled, reason, "")
}

// transition applies one single execution transition in its own transaction. Optional mutators adjust the
// execution inside the same transaction, so a field that describes the phase (the revision an attempt runs
// under) is committed together with the phase itself.
func (l *Loop) transition(ctx context.Context, execution Execution, to ExecutionState, reason string,
	origin string, mutate ...func(*Execution)) (Execution, error) {
	var updated Execution
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := l.currentExecution(ctx, tx, execution.ExecutionID)
		if err != nil {
			return err
		}
		for _, apply := range mutate {
			apply(&current)
		}
		next, err := l.updateExecution(ctx, tx, current, to, reason, origin)
		if err != nil {
			return err
		}
		if err := l.failAt("execution.transition"); err != nil {
			return err
		}
		updated = next
		return nil
	})
	if err != nil {
		return Execution{}, err
	}
	return updated, nil
}

// RequestCancel records CANCEL_REQUESTED durably (packet §14). The next loop check stops the run; an
// already committed side effect is never presented as if it had not happened.
func (l *Loop) RequestCancel(ctx context.Context, executionID, reason string) (Execution, error) {
	var updated Execution
	err := l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := l.currentExecution(ctx, tx, executionID)
		if err != nil {
			return err
		}
		current.CancelRequested = true
		next, err := l.updateExecution(ctx, tx, current, ExecCancelRequested, reason, "cancel-requested")
		if err != nil {
			return err
		}
		if err := l.failAt("cancel.request"); err != nil {
			return err
		}
		updated = next
		return nil
	})
	if err != nil {
		return Execution{}, err
	}
	return updated, nil
}

// CancelExecution finalizes a requested cancel. A cancel must not become a terminal CANCELLED while a
// mutating invocation is still in flight: the side effect may already have happened, so the execution moves
// to RECOVERY_REQUIRED and the uncertainty fence stays closed (#88 B3).
func (l *Loop) CancelExecution(ctx context.Context, executionID, reason string) (Execution, error) {
	execution, err := l.CurrentExecution(ctx, executionID)
	if err != nil {
		return Execution{}, err
	}
	if !execution.CancelRequested {
		if execution, err = l.RequestCancel(ctx, executionID, reason); err != nil {
			return Execution{}, err
		}
	}
	if execution.State == ExecCancelled || execution.State == ExecRecoveryRequired {
		return execution, nil
	}
	var (
		updated   Execution
		uncertain []string
	)
	err = l.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := l.currentExecution(ctx, tx, executionID)
		if err != nil {
			return err
		}
		uncertain, err = l.classifyInFlightInvocations(ctx, tx, current)
		if err != nil {
			return err
		}
		target := ExecCancelled
		reasonText := reason
		if len(uncertain) > 0 {
			target = ExecRecoveryRequired
			reasonText = errReason(ErrRecoveryRequired,
				"cancellation cannot complete: %v may already have taken effect", uncertain)
		}
		next, err := l.updateExecution(ctx, tx, current, target, reasonText, "cancelled")
		if err != nil {
			return err
		}
		if err := l.failAt("cancel.finalize"); err != nil {
			return err
		}
		updated = next
		return nil
	})
	if err != nil {
		return Execution{}, err
	}
	if len(uncertain) > 0 {
		return updated, fmt.Errorf("%w: %v may already have taken effect", ErrRecoveryRequired, uncertain)
	}
	return updated, nil
}
