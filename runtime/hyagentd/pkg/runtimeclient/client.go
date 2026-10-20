// Package runtimeclient is the public, versioned client SDK for the hyagentd local IPC projection contract
// (runtime.proto / internal/desktopipc). It exists so desktop and other local consumers can read the
// accepted Goal/Work/Attention/Resource projection and request a graceful stop without reaching into the
// internal packages or the generated gRPC types.
//
// The contract is a projection / control surface only: it exposes NO goal or acceptance writes. Plan
// execution and acceptance remain the responsibility of hyagentctl / the daemon's own loop.
package runtimeclient

import (
	"context"
	"fmt"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc/gen/hyagentv1"
	"google.golang.org/grpc"
)

// Client is a typed, local-only client bound to one hyagentd runtime instance.
type Client struct {
	inner *desktopipc.Client
}

// DialWorkspace finds and authenticates the runtime of one workspace root, performing the same identity and
// protocol checks the daemon enforces. It fails closed when no runtime is running, the workspace identity
// does not match, or the protocol revision is incompatible.
func DialWorkspace(ctx context.Context, workspaceRoot string, options ...grpc.DialOption) (*Client, error) {
	inner, err := desktopipc.DialWorkspace(ctx, workspaceRoot, options...)
	if err != nil {
		return nil, err
	}
	return &Client{inner: inner}, nil
}

// Status reads the accepted projection for the connected workspace (optionally focused on one work).
func (c *Client) Status(ctx context.Context, workID string) (*StatusView, error) {
	resp, err := c.inner.Status(ctx, workID)
	if err != nil {
		return nil, fmt.Errorf("reading status: %w", err)
	}
	return statusView(resp), nil
}

// Resources reads the owned managed-resource snapshot and budget.
func (c *Client) Resources(ctx context.Context) (*ResourcesView, error) {
	resp, err := c.inner.Resources(ctx)
	if err != nil {
		return nil, fmt.Errorf("reading resources: %w", err)
	}
	view := &ResourcesView{}
	for _, r := range resp.GetResources() {
		view.Resources = append(view.Resources, resourceView(r))
	}
	if b := resp.GetBudget(); b != nil {
		view.Budget = &BudgetView{
			GlobalLimit:      b.GetGlobalLimit(),
			GlobalInUse:      b.GetGlobalInUse(),
			GlobalQueued:     b.GetGlobalQueued(),
			PerProjectLimit:  b.GetPerProjectLimit(),
			PerProjectInUse:  b.GetPerProjectInUse(),
			Policy:           b.GetPolicy(),
			ThrottleEvents:   b.GetThrottleEvents(),
			RejectedRequests: b.GetRejectedRequests(),
		}
	}
	return view, nil
}

// GraceStop requests a controlled stop of the runtime; it never force-kills an uncertain mutation.
func (c *Client) GraceStop(ctx context.Context, reason string) (*GraceStopView, error) {
	resp, err := c.inner.GraceStop(ctx, reason)
	if err != nil {
		return nil, fmt.Errorf("requesting graceful stop: %w", err)
	}
	return &GraceStopView{
		Accepted:        resp.GetAccepted(),
		State:           resp.GetState(),
		RuntimeWillExit: resp.GetRuntimeWillExit(),
		ErrorDetail:     resp.GetErrorDetail(),
	}, nil
}

// WorkRequestView is the Goal-Guard-gated request to execute one governed Work, projected for any consumer.
type WorkRequestView struct {
	WorkID           string   `json:"work_id"`
	ActionID         string   `json:"action_id"`
	ActionClass      string   `json:"action_class"`
	ServesOutcome    string   `json:"serves_outcome"`
	AdvancesEvidence []string `json:"advances_evidence,omitempty"`
	MutationClass    string   `json:"mutation_class"`
	RequiresHuman    bool     `json:"requires_human"`
	ReadOnly         bool     `json:"read_only"`
	ExpectedRevision int64    `json:"expected_revision"`
	Reason           string   `json:"reason,omitempty"`
}

// WorkResponseView reports the Goal Guard admission decision and, when admitted, the dispatched execution.
type WorkResponseView struct {
	Admitted       bool     `json:"admitted"`
	Outcome        string   `json:"outcome"`
	DecisionFactID string   `json:"decision_fact_id,omitempty"`
	Reasons        []string `json:"reasons,omitempty"`
	Grant          string   `json:"grant,omitempty"`
	Executed       bool     `json:"executed"`
	ExecutionID    string   `json:"execution_id,omitempty"`
	ErrorDetail    string   `json:"error_detail,omitempty"`
}

// RequestWork asks the runtime to execute one governed Work. The runtime decides admission through the Goal
// Guard; this client never mints authority. A non-admitted request returns Admitted=false with the decision
// and reasons; an admitted request reports the execution id from the runtime's owned executor.
func (c *Client) RequestWork(ctx context.Context, req *WorkRequestView) (*WorkResponseView, error) {
	if req == nil {
		return nil, fmt.Errorf("requesting work execution: nil request")
	}
	resp, err := c.inner.RequestWork(ctx, &hyagentv1.WorkRequest{
		WorkId:           req.WorkID,
		ActionId:         req.ActionID,
		ActionClass:      req.ActionClass,
		ServesOutcome:    req.ServesOutcome,
		AdvancesEvidence: req.AdvancesEvidence,
		MutationClass:    req.MutationClass,
		RequiresHuman:    req.RequiresHuman,
		ReadOnly:         req.ReadOnly,
		ExpectedRevision: req.ExpectedRevision,
		Reason:           req.Reason,
	})
	if err != nil {
		return nil, fmt.Errorf("requesting work execution: %w", err)
	}
	return &WorkResponseView{
		Admitted:       resp.GetAdmitted(),
		Outcome:        resp.GetOutcome().String(),
		DecisionFactID: resp.GetDecisionFactId(),
		Reasons:        resp.GetReasons(),
		Grant:          resp.GetGrant(),
		Executed:       resp.GetExecuted(),
		ExecutionID:    resp.GetExecutionId(),
		ErrorDetail:    resp.GetErrorDetail(),
	}, nil
}

// Close releases the connection.
func (c *Client) Close() error {
	if c == nil || c.inner == nil {
		return nil
	}
	return c.inner.Close()
}

// Watch opens the change stream and returns a StatusStream that yields a StatusView on every accepted-state
// change. The stream is bounded by ctx; cancel ctx to stop.
func (c *Client) Watch(ctx context.Context, workID string, pollMillis uint32) (*StatusStream, error) {
	stream, err := c.inner.Watch(ctx, workID, pollMillis)
	if err != nil {
		return nil, fmt.Errorf("opening watch stream: %w", err)
	}
	return &StatusStream{stream: stream}, nil
}

// StatusStream adapts the gRPC server-streaming response into a view-typed stream.
type StatusStream struct {
	stream grpc.ServerStreamingClient[hyagentv1.StatusResponse]
}

// Recv blocks until the next projection is available or the stream ends.
func (s *StatusStream) Recv() (*StatusView, error) {
	resp, err := s.stream.Recv()
	if err != nil {
		return nil, err
	}
	return statusView(resp), nil
}

// --- projection views (public, JSON-marshaled for any consumer) ---

type StatusView struct {
	WorkspaceID       string         `json:"workspace_id"`
	RuntimeInstanceID string         `json:"runtime_instance_id"`
	Sequence          uint64         `json:"sequence"`
	ObservedUnixMs    int64          `json:"observed_unix_ms"`
	ErrorDetail       string         `json:"error_detail,omitempty"`
	Goal              *GoalView      `json:"goal,omitempty"`
	Work              *WorkView      `json:"work,omitempty"`
	Attention         *AttentionView `json:"attention,omitempty"`
	AllowedWork       []string       `json:"allowed_work,omitempty"`
}

type GoalView struct {
	GoalID           string   `json:"goal_id"`
	Revision         int64    `json:"revision"`
	GuardState       string   `json:"guard_state"`
	Why              string   `json:"why"`
	StateChange      string   `json:"state_change"`
	ExpectedOutcome  string   `json:"expected_outcome"`
	GoalFactID       string   `json:"goal_fact_id"`
	Scope            []string `json:"scope,omitempty"`
	OutOfScope       []string `json:"out_of_scope,omitempty"`
	Invariants       []string `json:"invariants,omitempty"`
	RequiredEvidence []string `json:"required_evidence,omitempty"`
	Acceptance       []string `json:"acceptance,omitempty"`
	StopConditions   []string `json:"stop_conditions,omitempty"`
	HumanDecisions   []string `json:"human_decisions,omitempty"`
}

type WorkView struct {
	Present             bool     `json:"present"`
	WorkID              string   `json:"work_id"`
	Title               string   `json:"title"`
	State               string   `json:"state"`
	WorkClass           string   `json:"work_class"`
	ActionClass         string   `json:"action_class"`
	ServesOutcome       string   `json:"serves_outcome"`
	RequiredEvidence    []string `json:"required_evidence,omitempty"`
	AdvancesEvidence    []string `json:"advances_evidence,omitempty"`
	MutatesWorkspace    bool     `json:"mutates_workspace"`
	RequiresHuman       bool     `json:"requires_human"`
	GoalRevision        int64    `json:"goal_revision_at_registration"`
	ExecutionID         string   `json:"execution_id"`
	ExecutionState      string   `json:"execution_state"`
	StopReason          string   `json:"stop_reason"`
	ResultID            string   `json:"result_id"`
	ResultState         string   `json:"result_state"`
	Attempt             int32    `json:"attempt"`
	ProcessStarted      bool     `json:"process_started"`
	AssertionSatisfied  bool     `json:"assertion_satisfied"`
	SideEffect          string   `json:"side_effect"`
	ProducedEvidenceIDs []string `json:"produced_evidence_ids,omitempty"`
	CompletionBasis     string   `json:"completion_basis"`
}

type AttentionView struct {
	Required       bool     `json:"required"`
	Reasons        []string `json:"reasons,omitempty"`
	RecoveryStatus string   `json:"recovery_status"`
	Blockers       []string `json:"blockers,omitempty"`
	DeferredWork   []string `json:"deferred_work,omitempty"`
}

type ResourcesView struct {
	Resources []ResourceView `json:"resources"`
	Budget    *BudgetView    `json:"budget,omitempty"`
}

type ResourceView struct {
	ResourceID                string   `json:"resource_id"`
	Kind                      string   `json:"kind"`
	Purpose                   string   `json:"purpose"`
	WorkID                    string   `json:"work_id"`
	State                     string   `json:"state"`
	OwnerState                string   `json:"owner_state"`
	OwnerParty                string   `json:"owner_party"`
	OwnerBasis                string   `json:"owner_basis"`
	OwnerSource               string   `json:"owner_source"`
	ManagedResourceContractID string   `json:"managed_resource_contract_id"`
	Principal                 string   `json:"principal"`
	Executable                string   `json:"executable"`
	PID                       int32    `json:"pid"`
	CPUMillis                 int64    `json:"cpu_millis"`
	RSSBytes                  uint64   `json:"rss_bytes"`
	StartedUnixMs             int64    `json:"started_unix_ms"`
	Sampled                   bool     `json:"sampled"`
	Controls                  []string `json:"controls,omitempty"`
}

type BudgetView struct {
	GlobalLimit      uint32 `json:"global_limit"`
	GlobalInUse      uint32 `json:"global_in_use"`
	GlobalQueued     uint32 `json:"global_queued"`
	PerProjectLimit  uint32 `json:"per_project_limit"`
	PerProjectInUse  uint32 `json:"per_project_in_use"`
	Policy           string `json:"policy"`
	ThrottleEvents   uint64 `json:"throttle_events"`
	RejectedRequests uint64 `json:"rejected_requests"`
}

type GraceStopView struct {
	Accepted        bool   `json:"accepted"`
	State           string `json:"state"`
	RuntimeWillExit bool   `json:"runtime_will_exit"`
	ErrorDetail     string `json:"error_detail,omitempty"`
}

func statusView(resp *hyagentv1.StatusResponse) *StatusView {
	if resp == nil {
		return nil
	}
	view := &StatusView{
		WorkspaceID:       resp.GetWorkspaceId(),
		RuntimeInstanceID: resp.GetRuntimeInstanceId(),
		Sequence:          resp.GetSequence(),
		ObservedUnixMs:    resp.GetObservedUnixMs(),
		ErrorDetail:       resp.GetErrorDetail(),
		AllowedWork:       resp.GetAllowedWork(),
	}
	if g := resp.GetGoal(); g != nil {
		view.Goal = &GoalView{
			GoalID:           g.GetGoalId(),
			Revision:         g.GetRevision(),
			GuardState:       g.GetGuardState(),
			Why:              g.GetWhy(),
			StateChange:      g.GetStateChange(),
			ExpectedOutcome:  g.GetExpectedOutcome(),
			GoalFactID:       g.GetGoalFactId(),
			Scope:            g.GetScope(),
			OutOfScope:       g.GetOutOfScope(),
			Invariants:       g.GetInvariants(),
			RequiredEvidence: g.GetRequiredEvidence(),
			Acceptance:       g.GetAcceptance(),
			StopConditions:   g.GetStopConditions(),
			HumanDecisions:   g.GetHumanDecisions(),
		}
	}
	if w := resp.GetWork(); w != nil {
		view.Work = &WorkView{
			Present:             w.GetPresent(),
			WorkID:              w.GetWorkId(),
			Title:               w.GetTitle(),
			State:               w.GetState(),
			WorkClass:           w.GetWorkClass(),
			ActionClass:         w.GetActionClass(),
			ServesOutcome:       w.GetServesOutcome(),
			RequiredEvidence:    w.GetRequiredEvidence(),
			AdvancesEvidence:    w.GetAdvancesEvidence(),
			MutatesWorkspace:    w.GetMutatesWorkspace(),
			RequiresHuman:       w.GetRequiresHuman(),
			GoalRevision:        w.GetGoalRevisionAtRegistration(),
			ExecutionID:         w.GetExecutionId(),
			ExecutionState:      w.GetExecutionState(),
			StopReason:          w.GetStopReason(),
			ResultID:            w.GetResultId(),
			ResultState:         w.GetResultState(),
			Attempt:             w.GetAttempt(),
			ProcessStarted:      w.GetProcessStarted(),
			AssertionSatisfied:  w.GetAssertionSatisfied(),
			SideEffect:          w.GetSideEffect(),
			ProducedEvidenceIDs: w.GetProducedEvidenceIds(),
			CompletionBasis:     w.GetCompletionBasis(),
		}
	}
	if at := resp.GetAttention(); at != nil {
		view.Attention = &AttentionView{
			Required:       at.GetRequired(),
			Reasons:        at.GetReasons(),
			RecoveryStatus: at.GetRecoveryStatus(),
			Blockers:       at.GetBlockers(),
			DeferredWork:   at.GetDeferredWork(),
		}
	}
	return view
}

func resourceView(r *hyagentv1.OwnedResource) ResourceView {
	return ResourceView{
		ResourceID:                r.GetResourceId(),
		Kind:                      r.GetKind(),
		Purpose:                   r.GetPurpose(),
		WorkID:                    r.GetWorkId(),
		State:                     r.GetState(),
		OwnerState:                r.GetOwnerState(),
		OwnerParty:                r.GetOwnerParty(),
		OwnerBasis:                r.GetOwnerBasis(),
		OwnerSource:               r.GetOwnerSource(),
		ManagedResourceContractID: r.GetManagedResourceContractId(),
		Principal:                 r.GetPrincipal(),
		Executable:                r.GetExecutable(),
		PID:                       r.GetPid(),
		CPUMillis:                 r.GetCpuMillis(),
		RSSBytes:                  r.GetRssBytes(),
		StartedUnixMs:             r.GetStartedUnixMs(),
		Sampled:                   r.GetSampled(),
		Controls:                  r.GetControls(),
	}
}
