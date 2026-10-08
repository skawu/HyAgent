package agentloop

import (
	"context"
	"fmt"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// Minimal query surface (packet §27). Every answer is derived from durable facts, and every explanation
// carries the chain Goal → Work → Admission → Tool Invocation → Result → Evidence. A blocked run explains
// its blocker; a run refused by responsibility explains which resource and dimension refused it.

// InvocationDetail is one invocation with its authorization, result and evidence.
type InvocationDetail struct {
	Invocation ToolInvocation     `json:"invocation"`
	Result     *Result            `json:"result,omitempty"`
	Evidence   []ProducedEvidence `json:"produced_evidence,omitempty"`
	Executed   bool               `json:"executed"`
}

// Barrier explains what stopped a run.
type Barrier struct {
	Kind       string `json:"kind"`
	BlockerID  string `json:"blocker_id,omitempty"`
	ResourceID string `json:"resource_id,omitempty"`
	Dimension  string `json:"dimension,omitempty"`
	Detail     string `json:"detail"`
}

// Explanation is the full explanation of one execution.
type Explanation struct {
	Execution         Execution          `json:"execution"`
	Work              Work               `json:"work"`
	GoalID            string             `json:"goal_id"`
	GoalRevision      int64              `json:"goal_revision"`
	GuardState        string             `json:"guard_state"`
	Chain             []string           `json:"chain"`
	Turns             []ProviderTurn     `json:"provider_turns,omitempty"`
	Invocations       []InvocationDetail `json:"invocations,omitempty"`
	Barrier           *Barrier           `json:"barrier,omitempty"`
	Reasons           []string           `json:"reasons"`
	AcceptanceClaimed bool               `json:"acceptance_claimed"`
	Notes             []string           `json:"notes,omitempty"`
}

// ExplainExecution explains one execution attempt: what it was for, what it was allowed to do, what it
// actually did, what it produced, and what stopped it.
func (l *Loop) ExplainExecution(ctx context.Context, executionID string) (Explanation, error) {
	execution, err := l.CurrentExecution(ctx, executionID)
	if err != nil {
		return Explanation{}, err
	}
	work, err := l.CurrentWork(ctx, execution.WorkID)
	if err != nil {
		return Explanation{}, err
	}
	guardState, err := l.guard.GuardState(ctx)
	if err != nil {
		return Explanation{}, err
	}
	explanation := Explanation{Execution: execution, Work: work, GoalID: execution.GoalID,
		GoalRevision: execution.GoalRevision, GuardState: string(guardState),
		Chain: []string{fmt.Sprintf("goal %s@r%d", execution.GoalID, execution.GoalRevision),
			fmt.Sprintf("work %s (%s)", work.WorkID, work.State),
			fmt.Sprintf("execution %s attempt %d (%s)", execution.ExecutionID, execution.Attempt, execution.State)}}
	explanation.Reasons = append(explanation.Reasons,
		fmt.Sprintf("stop reason %s: %s", stopText(execution.StopReason), execution.StateReason))
	// The loop has no acceptance capability at all: this is a structural statement, not a claim about a
	// particular run.
	explanation.AcceptanceClaimed = false
	explanation.Notes = append(explanation.Notes,
		"this loop produces Results and Produced Evidence only; acceptance can only come from the accepted Requirement Realization authority path")

	for _, turnID := range execution.TurnIDs {
		turn, err := l.CurrentTurn(ctx, turnID)
		if err == nil {
			explanation.Turns = append(explanation.Turns, turn)
		}
	}
	for _, invocationID := range execution.InvocationIDs {
		invocation, err := l.CurrentInvocation(ctx, invocationID)
		if err != nil {
			continue
		}
		detail := InvocationDetail{Invocation: invocation,
			Executed: invocation.State == InvocationCompleted || invocation.State == InvocationFailed ||
				invocation.State == InvocationUncertain}
		if invocation.ResultID != "" {
			if result, err := l.CurrentResult(ctx, invocation.ResultID); err == nil {
				detail.Result = &result
			}
		}
		for _, evidenceID := range invocation.ProducedEvidenceIDs {
			linkID := fmt.Sprintf("%s:evidence:%s", invocation.InvocationID, evidenceID)
			if link, err := l.CurrentProducedEvidence(ctx, linkID); err == nil {
				detail.Evidence = append(detail.Evidence, link)
			}
		}
		explanation.Invocations = append(explanation.Invocations, detail)
		explanation.Chain = append(explanation.Chain, fmt.Sprintf(
			"action %s tool %s admission=%s invocation=%s executed=%t",
			invocation.ActionID, invocation.ToolID, valueOr(invocation.AdmissionOutcome, "(not asked)"),
			invocation.State, detail.Executed))
		if detail.Result != nil {
			explanation.Chain = append(explanation.Chain, fmt.Sprintf(
				"result %s exit=%d state=%s executable=%s transport=%s",
				detail.Result.ResultID, detail.Result.ExitStatus, detail.Result.State,
				detail.Result.ResolvedExecutable, detail.Result.Transport))
		}
		for _, link := range detail.Evidence {
			explanation.Chain = append(explanation.Chain, fmt.Sprintf(
				"evidence %s (recorded into goal: %t)", link.EvidenceID, link.RecordedIntoGoal))
		}
		if explanation.Barrier == nil {
			explanation.Barrier = barrierFromInvocation(invocation)
		}
	}
	if explanation.Barrier == nil {
		explanation.Barrier = l.barrierFromGuard(ctx)
	}
	return explanation, nil
}

// barrierFromInvocation turns a refused invocation into an explicit barrier, naming the resource and
// dimension when responsibility was the reason (packet §27). Responsibility is only ever the reason when
// admission itself allowed the action: otherwise the barrier is an admission outcome.
func barrierFromInvocation(invocation ToolInvocation) *Barrier {
	responsibilityDecided := invocation.AdmissionOutcome == string(goalguard.Allow)
	switch {
	case responsibilityDecided && containsString(invocation.StateReason, "UNKNOWN"):
		return &Barrier{Kind: "RESPONSIBILITY_UNKNOWN", ResourceID: invocation.TargetResource,
			Dimension: dimensionFromReason(invocation.StateReason), Detail: invocation.StateReason}
	case responsibilityDecided && containsString(invocation.StateReason, "CONFLICT"):
		return &Barrier{Kind: "RESPONSIBILITY_CONFLICT", ResourceID: invocation.TargetResource,
			Dimension: dimensionFromReason(invocation.StateReason), Detail: invocation.StateReason}
	case invocation.State == InvocationDenied:
		return &Barrier{Kind: "ADMISSION_" + valueOr(invocation.AdmissionOutcome, "DENIED"),
			Detail: invocation.StateReason}
	case invocation.State == InvocationUncertain:
		return &Barrier{Kind: "SIDE_EFFECT_UNCERTAIN", Detail: invocation.StateReason}
	default:
		return nil
	}
}

func (l *Loop) barrierFromGuard(ctx context.Context) *Barrier {
	blocker, err := l.guard.CurrentBlockingBoundary(ctx)
	if err != nil || blocker == nil || blocker.Cleared {
		return nil
	}
	return &Barrier{Kind: "BLOCKING_BOUNDARY", BlockerID: blocker.BlockerID, Detail: blocker.SafetyAuthorityConsequence}
}

// dimensionFromReason extracts the dimension name mentioned by a responsibility refusal.
func dimensionFromReason(reason string) string {
	for _, dimension := range responsibility.AllDimensions() {
		if containsString(reason, string(dimension)) {
			return string(dimension)
		}
	}
	return ""
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func stopText(stop StopReason) string {
	if stop == "" {
		return "(still running)"
	}
	return string(stop)
}

// CurrentWorkState is a small convenience query used by callers and tests.
func (l *Loop) CurrentWorkState(ctx context.Context, workID string) (WorkState, error) {
	work, err := l.CurrentWork(ctx, workID)
	if err != nil {
		return "", err
	}
	return work.State, nil
}
