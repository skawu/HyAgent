package main

import (
    "time"

    hyagentv1 "github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc/gen/hyagentv1"
)

// Snapshot is a read-only, bearer-free DTO. UI has no canonical product facts
// of its own and must never infer SUCCESS from a connected socket.
type Snapshot struct {
    Connection string `json:"connection"`
    Detail string `json:"detail"`
    Workspace string `json:"workspace"`
    WorkspaceID string `json:"workspaceId"`
    RuntimeID string `json:"runtimeId"`
    ObservedAt string `json:"observedAt"`
    Goal GoalView `json:"goal"`
    Work WorkView `json:"work"`
    Attention AttentionView `json:"attention"`
    AllowedWork []string `json:"allowedWork"`
    Resources []ResourceView `json:"resources"`
    Budget BudgetView `json:"budget"`
}

type GoalView struct {
    ID string `json:"id"`
    Revision int64 `json:"revision"`
    State string `json:"state"`
    Why string `json:"why"`
    Outcome string `json:"outcome"`
    Boundary string `json:"boundary"`
    Evidence []string `json:"evidence"`
    HumanDecisions []string `json:"humanDecisions"`
}
type WorkView struct {
    Present bool `json:"present"`
    ID string `json:"id"`
    Title string `json:"title"`
    State string `json:"state"`
    WorkClass string `json:"workClass"`
    ExecutionState string `json:"executionState"`
    ResultState string `json:"resultState"`
    StopReason string `json:"stopReason"`
    Evidence []string `json:"evidence"`
}
type AttentionView struct {
    Required bool `json:"required"`
    Reasons []string `json:"reasons"`
    Blockers []string `json:"blockers"`
    Recovery string `json:"recovery"`
    Deferred []string `json:"deferred"`
}
type ResourceView struct {
    ID string `json:"id"`
    Purpose string `json:"purpose"`
    WorkID string `json:"workId"`
    State string `json:"state"`
    OwnerState string `json:"ownerState"`
    PID int32 `json:"pid"`
    CPU int64 `json:"cpuMillis"`
    RSS uint64 `json:"rssBytes"`
    Sampled bool `json:"sampled"`
}
type BudgetView struct {
    Running uint32 `json:"running"`
    Limit uint32 `json:"limit"`
    Queued uint32 `json:"queued"`
    Throttled uint64 `json:"throttled"`
    Rejected uint64 `json:"rejected"`
}

func projectSnapshot(workspace string, s *hyagentv1.StatusResponse) Snapshot {
    result := Snapshot{Connection: "DISCONNECTED", Workspace: workspace,
        AllowedWork: []string{}, Resources: []ResourceView{}}
    if s == nil {
        result.Detail = "Runtime 未返回事实投影"
        return result
    }
    if code := s.GetErrorCategory(); code != hyagentv1.ErrorCategory_ERROR_CATEGORY_OK &&
        code != hyagentv1.ErrorCategory_ERROR_CATEGORY_UNSPECIFIED {
        result.Connection = "ERROR"
        result.Detail = s.GetErrorDetail()
        return result
    }
    result.Connection = "CONNECTED"
    result.WorkspaceID = s.GetWorkspaceId()
    result.RuntimeID = s.GetRuntimeInstanceId()
    if millis := s.GetObservedUnixMs(); millis > 0 {
        result.ObservedAt = time.UnixMilli(millis).Format(time.RFC3339)
    }
    result.AllowedWork = append(result.AllowedWork, s.GetAllowedWork()...)
    if goal := s.GetGoal(); goal != nil {
        result.Goal = GoalView{ID: goal.GetGoalId(), Revision: goal.GetRevision(),
            State: goal.GetGuardState(), Why: goal.GetWhy(),
            Outcome: goal.GetExpectedOutcome(), Boundary: goal.GetBlockingBoundary(),
            Evidence: append([]string{}, goal.GetRequiredEvidence()...),
            HumanDecisions: append([]string{}, goal.GetHumanDecisions()...)}
    }
    if work := s.GetWork(); work != nil {
        result.Work = WorkView{Present: work.GetPresent(), ID: work.GetWorkId(),
            Title: work.GetTitle(), State: work.GetState(),
            WorkClass: work.GetWorkClass(), ExecutionState: work.GetExecutionState(),
            ResultState: work.GetResultState(), StopReason: work.GetStopReason(),
            Evidence: append([]string{}, work.GetProducedEvidenceIds()...)}
    }
    if attention := s.GetAttention(); attention != nil {
        result.Attention = AttentionView{Required: attention.GetRequired(),
            Reasons: append([]string{}, attention.GetReasons()...),
            Blockers: append([]string{}, attention.GetBlockers()...),
            Recovery: attention.GetRecoveryStatus(),
            Deferred: append([]string{}, attention.GetDeferredWork()...)}
    }
    if budget := s.GetBudget(); budget != nil {
        result.Budget = BudgetView{Running: budget.GetGlobalInUse(),
            Limit: budget.GetGlobalLimit(), Queued: budget.GetGlobalQueued(),
            Throttled: budget.GetThrottleEvents(), Rejected: budget.GetRejectedRequests()}
    }
    for _, resource := range s.GetResources() {
        result.Resources = append(result.Resources, ResourceView{
            ID: resource.GetResourceId(), Purpose: resource.GetPurpose(),
            WorkID: resource.GetWorkId(), State: resource.GetState(),
            OwnerState: resource.GetOwnerState(), PID: resource.GetPid(),
            CPU: resource.GetCpuMillis(), RSS: resource.GetRssBytes(),
            Sampled: resource.GetSampled(),
        })
    }
    return result
}


// projectAuthorizedSnapshot is the final renderer boundary. FocusWork checks
// allowed Work at selection time, but the Goal Guard may revoke that choice
// before any subsequent poll. Never serialize a revoked Work or its evidence
// from a retained native focus into the WebView.
func projectAuthorizedSnapshot(workspace, focus string, status *hyagentv1.StatusResponse) (Snapshot, bool) {
    snapshot := projectSnapshot(workspace, status)
    if focus == "" {
        return snapshot, true
    }
    if len(focus) <= 256 {
        for _, allowed := range snapshot.AllowedWork {
            if allowed == focus && (!snapshot.Work.Present || snapshot.Work.ID == focus) {
                return snapshot, true
            }
        }
    }
    snapshot.Work = WorkView{}
    return snapshot, false
}
