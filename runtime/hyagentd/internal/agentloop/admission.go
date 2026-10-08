package agentloop

import (
	"context"
	"fmt"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// The admission boundary (packet §5/§6/§20). Every action that could have a side effect goes through the
// Goal Guard *before* it runs, and a resource mutation additionally goes through the accepted
// Responsibility runtime. The loop has no code path that executes a proposal and records the decision
// afterwards.

// ActionDecision is the loop's record of one admission attempt, bound to the execution that requested it.
// The grant itself is never persisted or reused: it is consumed by the governed mutation it authorizes, and
// a retry always asks for a new admission.
type ActionDecision struct {
	ActionID       string
	GoalID         string
	GoalRevision   int64
	Outcome        goalguard.AdmissionOutcome
	Allowed        bool
	Reasons        []string
	DecisionFactID string
	ExecutionID    string
	Responsibility []string
	Executed       bool
}

// buildAdmissionRequest derives the admission request from durable Work/Execution facts and the proposal.
// It never invents authority: it states what the action claims to serve and what it intends to mutate.
func (l *Loop) buildAdmissionRequest(ctx context.Context, work Work, execution Execution,
	proposal ToolProposal, spec ToolSpec) (goalguard.AdmissionRequest, error) {
	current, err := l.guard.CurrentGoal(ctx)
	if err != nil {
		return goalguard.AdmissionRequest{}, err
	}
	readOnly := spec.Capability == CapabilityReadOnly
	request := goalguard.AdmissionRequest{
		ActionID:         proposal.ActionID,
		GoalID:           current.GoalID,
		ExpectedRevision: current.Revision,
		ServesOutcome:    work.ServesOutcome,
		AdvancesEvidence: work.AdvancesEvidence,
		ActionClass:      work.ActionClass,
		ReadOnly:         readOnly,
		MutatesWorkspace: !readOnly,
		ChangesScope:     work.ChangesScope,
		RequiresHuman:    work.RequiresHuman,
	}
	if !readOnly && spec.GovernedMutationClass != "" {
		// only a governed Goal Guard mutation carries a governed mutation class; an ordinary workspace
		// action is a declared action (ServesOutcome + ActionClass + AdvancesEvidence + MutatesWorkspace)
		request.MutationClass = spec.GovernedMutationClass
	}
	if work.MutatesWorkspace && readOnly {
		// a work that mutates the workspace may not be satisfied by a read-only action alone
		request.MutatesWorkspace = false
	}
	if len(work.AdvancesEvidence) > 0 {
		// The requirement says what evidence is needed; the transport says where it is produced. Local
		// execution is the accepted default machine-validation path (AGENTS.md), and the local transport is
		// the one this loop can actually provide.
		request.RequiresEvidence = true
		request.ValidationRequirement = "REQUIRED_EVIDENCE"
		request.ExecutionTransport = goalguard.TransportLocal
		request.TransportAuthorized = true
		request.TransportAvailable = true
	}
	_ = execution
	return request, nil
}

// admitAction asks the Goal Guard for admission for exactly one proposal.
func (l *Loop) admitAction(ctx context.Context, work Work, execution Execution, proposal ToolProposal,
	spec ToolSpec) (ActionDecision, *goalguard.AdmissionDecision, error) {
	request, err := l.buildAdmissionRequest(ctx, work, execution, proposal, spec)
	if err != nil {
		return ActionDecision{}, nil, err
	}
	decision, err := l.guard.Admit(ctx, request)
	if err != nil {
		return ActionDecision{}, nil, err
	}
	binding := ActionDecision{ActionID: proposal.ActionID, GoalID: decision.GoalID,
		GoalRevision: decision.Revision, Outcome: decision.Outcome, Allowed: decision.Allowed,
		Reasons: decision.Reasons, DecisionFactID: decision.FactID, ExecutionID: execution.ExecutionID}
	return binding, &decision, nil
}

// checkResponsibility consults the accepted Responsibility runtime for every declared dimension of a
// resource mutation. It answers "may we mutate this resource?" — and it fails closed on UNKNOWN and
// CONFLICT alike, because an unresolved responsibility is not permission (packet §20/§21/§22, TPR-MODEL-005).
func (l *Loop) checkResponsibility(ctx context.Context, spec ToolSpec, targetResource string) ([]string, error) {
	if !spec.RequiresResource {
		return nil, nil
	}
	if targetResource == "" {
		return nil, fmt.Errorf("%w: tool %s acts on a resource but the proposal named none",
			ErrResponsibilityGate, spec.ToolID)
	}
	if l.responsibility == nil {
		return nil, fmt.Errorf("%w: no responsibility runtime is configured for resource mutation %s",
			ErrResponsibilityGate, targetResource)
	}
	notes := []string{"resource " + targetResource}
	for _, check := range spec.ResponsibilityChecks {
		entry, err := l.responsibility.WhoIsResponsible(ctx, targetResource, check.Dimension)
		if err != nil {
			return nil, fmt.Errorf("%w: %s/%s: %v", ErrResponsibilityGate, targetResource, check.Dimension, err)
		}
		switch entry.State {
		case responsibility.StateKnown:
			if check.RequiredParty != "" && entry.Party != check.RequiredParty {
				return nil, fmt.Errorf("%w: %s/%s is KNOWN to belong to %s, not %s",
					ErrResponsibilityGate, targetResource, check.Dimension, entry.Party, check.RequiredParty)
			}
			notes = append(notes, fmt.Sprintf("%s=KNOWN(%s) basis %q", check.Dimension, entry.Party, entry.Basis))
		case responsibility.StateConflict:
			return nil, fmt.Errorf("%w: %s/%s is CONFLICT; a contested responsibility must not be mutated",
				ErrResponsibilityGate, targetResource, check.Dimension)
		default:
			return nil, fmt.Errorf(
				"%w: %s/%s is UNKNOWN; a deployment location or a call is not ownership evidence",
				ErrResponsibilityGate, targetResource, check.Dimension)
		}
	}
	return notes, nil
}

// classificationForExecution maps an admission outcome to the durable invocation/execution outcome. It is
// the single place where "the model proposed something" becomes "the loop may do something".
func (l *Loop) classificationForExecution(decision ActionDecision) (invocationState InvocationState,
	execState ExecutionState, retryClass RetryClass, workState WorkState, stop StopReason, reason string) {
	switch decision.Outcome {
	case goalguard.Allow:
		return InvocationAdmitted, ExecAuthorized, "", "", "", "admitted"
	case goalguard.Block:
		return InvocationDenied, ExecRunning, NonRetryable, WorkBlocked, StopBlocked,
			"admission denied: " + joinReasons(decision.Reasons)
	case goalguard.Defer:
		return InvocationDenied, ExecRunning, NonRetryable, WorkDeferred, StopDeferred,
			"admission deferred: " + joinReasons(decision.Reasons)
	case goalguard.RequireReplan:
		return InvocationDenied, ExecFrozenReplanRequired, ReplanRequired, WorkReplanRequired, StopFrozen,
			"replan required: " + joinReasons(decision.Reasons)
	case goalguard.RequireFactRefresh:
		return InvocationDenied, ExecRunning, NonRetryable, WorkFailed, StopFailed,
			"facts must be refreshed before proceeding: " + joinReasons(decision.Reasons)
	case goalguard.HumanAuthorityRequired:
		return InvocationDenied, ExecRunning, NonRetryable, WorkBlocked, StopHumanAuthority,
			"human authority required: " + joinReasons(decision.Reasons)
	default:
		return InvocationDenied, ExecRunning, NonRetryable, WorkFailed, StopFailed,
			"unrecognized admission outcome: " + string(decision.Outcome)
	}
}

func joinReasons(reasons []string) string {
	out := ""
	for i, reason := range reasons {
		if i > 0 {
			out += "; "
		}
		out += reason
	}
	if out == "" {
		out = "no reason recorded"
	}
	return out
}

// classifyRunError converts a provider/transport failure into a retry class (packet §13).
func classifyRunError(err error) RetryClass {
	if err == nil {
		return ""
	}
	if isProviderUnavailable(err) {
		return Retryable
	}
	return NonRetryable
}

// ClassifyRetry exposes the retry classification so callers and tests can assert it directly.
func ClassifyRetry(err error) RetryClass { return classifyRunError(err) }
