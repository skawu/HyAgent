package agentloop

import (
	"context"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// Context refresh (packet §25). Every provider turn receives a context rebuilt from durable facts —
// current Goal and revision, Guard state, Allowed Work Set, blocker, the Work, the current Execution, recent
// Results and Produced Evidence, responsibility constraints and requirement status. Session history is an
// input to a provider, never the loop's source of truth.
func (l *Loop) refreshContext(ctx context.Context, work Work, execution Execution, requirementID string) (ContextSnapshot, error) {
	binding, err := l.CurrentGoalBinding(ctx)
	if err != nil {
		return ContextSnapshot{}, err
	}
	guardState, err := l.guard.GuardState(ctx)
	if err != nil {
		return ContextSnapshot{}, err
	}
	snapshot := ContextSnapshot{
		GoalID:           binding.GoalID,
		GoalRevision:     binding.Revision,
		GuardState:       guardState,
		RequiredEvidence: append([]string(nil), binding.Contract.RequiredEvidence...),
		StopConditions:   append([]string(nil), binding.Contract.StopConditions...),
		WorkID:           work.WorkID,
		WorkState:        work.State,
		WorkClass:        work.WorkClass,
		ExecutionID:      execution.ExecutionID,
		ExecutionState:   execution.State,
		Attempt:          execution.Attempt,
		ProducedEvidence: append([]string(nil), execution.ProducedEvidenceIDs...),
		RefreshedAt:      time.Now().UTC(),
		RefreshedFrom: []string{
			"current-goal@" + fmt.Sprint(binding.Revision),
			"guard-state=" + string(guardState),
			"work=" + work.WorkID,
			"execution=" + execution.ExecutionID,
		},
	}
	if binding.AllowedWorkSet != nil {
		snapshot.AllowedWork = append([]string(nil), binding.AllowedWorkSet.AllowedWork...)
		snapshot.ForbiddenWork = append([]string(nil), binding.AllowedWorkSet.ForbiddenWork...)
		snapshot.BlockedWork = append([]string(nil), binding.AllowedWorkSet.BlockedWork...)
		if len(binding.AllowedWorkSet.DerivationBasis) > 0 {
			snapshot.RefreshedFrom = append(snapshot.RefreshedFrom, binding.AllowedWorkSet.DerivationBasis...)
		}
	}
	if binding.BlockingBoundary != nil && !binding.BlockingBoundary.Cleared {
		snapshot.BlockerID = binding.BlockingBoundary.BlockerID
		snapshot.BlockerReason = binding.BlockingBoundary.SafetyAuthorityConsequence
		snapshot.BlockedOutcome = binding.BlockingBoundary.BlockedOutcome
	}
	// recent results/evidence of this execution, newest last
	if len(execution.ResultIDs) > 3 {
		for _, id := range execution.ResultIDs[len(execution.ResultIDs)-3:] {
			result, err := l.CurrentResult(ctx, id)
			if err != nil {
				continue
			}
			snapshot.RecentResults = append(snapshot.RecentResults,
				fmt.Sprintf("%s/%s exit=%d assertion=%s", result.ToolID, result.State, result.ExitStatus,
					result.Assertion))
		}
	} else {
		for _, id := range execution.ResultIDs {
			result, err := l.CurrentResult(ctx, id)
			if err != nil {
				continue
			}
			snapshot.RecentResults = append(snapshot.RecentResults,
				fmt.Sprintf("%s/%s exit=%d", result.ToolID, result.State, result.ExitStatus))
		}
	}
	// responsibility constraints relevant to the resources this work intends to touch
	for _, spec := range l.tools.Specs() {
		for _, check := range spec.ResponsibilityChecks {
			snapshot.ResponsibilityNotes = append(snapshot.ResponsibilityNotes,
				fmt.Sprintf("tool %s requires %s=%s", spec.ToolID, check.Dimension, check.RequiredParty))
		}
	}
	if requirementID != "" {
		accepted, err := l.RequirementAccepted(ctx, requirementID)
		if err == nil {
			status := "NOT_ACCEPTED"
			if accepted {
				status = "ACCEPTED"
			}
			snapshot.RequirementStatus = requirementID + "=" + status
		}
	}
	return snapshot, nil
}

// stopConditionReached reports whether a Goal Contract stop condition already holds. Stop conditions are
// declared by the accepted Goal Contract; the loop only checks the ones it can evaluate deterministically.
func stopConditionReached(contract goalguard.GoalContract, execution Execution) (string, bool) {
	for _, condition := range contract.StopConditions {
		switch condition {
		case "STOP_IF_CANCELLED":
			if execution.CancelRequested {
				return condition, true
			}
		case "STOP_IF_BUDGET_EXHAUSTED":
			// handled by the budget check
		}
	}
	return "", false
}

// isProviderUnavailable reports whether an error is a transient provider/transport failure.
func isProviderUnavailable(err error) bool {
	return err != nil && (containsString(err.Error(), "provider turn failed") ||
		containsString(err.Error(), "session lost"))
}

func containsString(haystack, needle string) bool {
	if needle == "" {
		return true
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
