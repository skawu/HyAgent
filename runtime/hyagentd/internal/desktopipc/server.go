package desktopipc

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc/gen/hyagentv1"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/resourcegov"
)

// StopDecision is the runtime's answer to a graceful-stop request.
type StopDecision struct {
	Accepted bool
	State    string
	WillExit bool
	Detail   string
}

// Sources are the accepted runtimes and the local configuration the IPC server projects. Every field is either
// an accepted runtime or local configuration; none of them is Goal truth invented here.
type Sources struct {
	WorkspaceRoot string
	WorkspaceID   string
	InstanceID    string
	SessionToken  string
	AppVersion    string
	Guard         *goalguard.Guard
	Facts         *FactProjection
	Governor      *resourcegov.Registry
	SchemaVersion uint64
	// RequestStop decides whether the runtime may stop now. It answers from accepted durable state.
	RequestStop func(ctx context.Context, reason string) StopDecision
	// ExecuteWork dispatches an admitted Work to the runtime's owned execution path. It is only ever called
	// after the Goal Guard has admitted the request, so the desktop never reaches execution authority. A nil
	// executor means this runtime does not expose managed Work execution (the call is refused closed).
	ExecuteWork func(ctx context.Context, workID, actionID string) (executionID string, err error)
	// PollFloor bounds the watch interval, so a client cannot turn watching into a busy loop.
	PollFloor time.Duration
}

// Server implements the typed local Runtime service.
type Server struct {
	hyagentv1.UnimplementedRuntimeServer
	sources  Sources
	sequence atomic.Uint64
	stopped  atomic.Bool
}

// NewServer validates the wiring and returns the service.
func NewServer(sources Sources) (*Server, error) {
	switch {
	case sources.Guard == nil:
		return nil, fmt.Errorf("desktopipc: an accepted goal guard is required")
	case sources.Facts == nil:
		return nil, fmt.Errorf("desktopipc: an accepted factstore projection is required")
	case sources.Governor == nil:
		return nil, fmt.Errorf("desktopipc: a resource governor is required")
	case strings.TrimSpace(sources.SessionToken) == "":
		return nil, fmt.Errorf("desktopipc: a session identity is required")
	case strings.TrimSpace(sources.WorkspaceID) == "":
		return nil, fmt.Errorf("desktopipc: a workspace identity is required")
	}
	if sources.AppVersion == "" {
		sources.AppVersion = ApplicationVersion
	}
	if sources.PollFloor <= 0 {
		sources.PollFloor = 100 * time.Millisecond
	}
	return &Server{sources: sources}, nil
}

// Register registers the service on a gRPC server.
func (s *Server) Register(registrar grpc.ServiceRegistrar) {
	hyagentv1.RegisterRuntimeServer(registrar, s)
}

// InstanceID exposes the runtime instance identity for reports.
func (s *Server) InstanceID() string { return s.sources.InstanceID }

// Sequence reports how many distinct projections have been produced.
func (s *Server) Sequence() uint64 { return s.sequence.Load() }

// --- transport security ---------------------------------------------------------------------------------

// UnaryInterceptor refuses any caller that does not present the workspace session identity, the matching
// workspace identity and a compatible protocol revision. It runs before the method, so an unauthorized caller
// cannot even reach a projection, let alone mutate a fact.
func (s *Server) UnaryInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler) (any, error) {
	if err := s.authenticate(ctx); err != nil {
		return nil, err
	}
	return handler(ctx, req)
}

// StreamInterceptor applies the same gate to streaming calls.
func (s *Server) StreamInterceptor(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo,
	handler grpc.StreamHandler) error {
	if err := s.authenticate(stream.Context()); err != nil {
		return err
	}
	return handler(srv, stream)
}

func (s *Server) authenticate(ctx context.Context) error {
	incoming, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, fmt.Sprintf("%v: no session metadata was presented",
			ErrUnidentifiedClient))
	}
	token := firstValue(incoming, MetadataSessionKey)
	workspace := firstValue(incoming, MetadataWorkspaceKey)
	if token == "" || workspace == "" {
		return status.Error(codes.Unauthenticated, fmt.Sprintf("%v: the session and workspace identity are "+
			"required", ErrUnidentifiedClient))
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(s.sources.SessionToken)) != 1 {
		return status.Error(codes.Unauthenticated, fmt.Sprintf("%v: the presented session identity is not the "+
			"one this runtime published", ErrUnidentifiedClient))
	}
	if workspace != s.sources.WorkspaceID {
		return status.Error(codes.FailedPrecondition, fmt.Sprintf("%v: this runtime serves %s", ErrWorkspaceMismatch,
			s.sources.WorkspaceID))
	}
	// Every RPC must state the protocol revision. An absent/empty value is NOT negotiation: it is
	// ambiguous and must fail closed, including on streams. Repeated values must ALL match.
	revisions := incoming.Get(MetadataProtocolKey)
	if len(revisions) == 0 {
		return status.Error(codes.FailedPrecondition, fmt.Sprintf("%v: protocol metadata is required",
			ErrProtocolVersion))
	}
	for _, presented := range revisions {
		if presented != fmt.Sprint(ProtocolVersion) {
			return status.Error(codes.FailedPrecondition, fmt.Sprintf("%v: this runtime implements %d, the "+
				"request presented %q", ErrProtocolVersion, ProtocolVersion, presented))
		}
	}
	return nil
}

func firstValue(md metadata.MD, key string) string {
	values := md.Get(key)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

// --- service methods ------------------------------------------------------------------------------------

// Handshake negotiates versions, workspace identity and the caller's admitted control surface.
func (s *Server) Handshake(ctx context.Context, req *hyagentv1.HandshakeRequest) (
	*hyagentv1.HandshakeResponse, error) {
	_ = ctx
	response := &hyagentv1.HandshakeResponse{
		ProtocolVersion:    ProtocolVersion,
		AppVersion:         s.sources.AppVersion,
		WorkspaceId:        s.sources.WorkspaceID,
		RuntimeInstanceId:  s.sources.InstanceID,
		FactsSchemaVersion: s.sources.SchemaVersion,
	}
	// a negotiation mismatch is reported as a typed result rather than as a transport fault: the caller asked a
	// legitimate question and receives the categorical answer that it cannot be served. Authentication failures
	// remain transport faults (see the interceptors), because they are not part of the negotiation.
	if req.GetProtocolVersion() != ProtocolVersion {
		response.ErrorCategory = hyagentv1.ErrorCategory_ERROR_CATEGORY_PROTOCOL_VERSION
		response.ErrorDetail = fmt.Sprintf("%v: caller implements %d, runtime implements %d",
			ErrProtocolVersion, req.GetProtocolVersion(), ProtocolVersion)
		return response, nil
	}
	if req.GetWorkspaceId() != "" && req.GetWorkspaceId() != s.sources.WorkspaceID {
		response.ErrorCategory = hyagentv1.ErrorCategory_ERROR_CATEGORY_WORKSPACE_MISMATCH
		response.ErrorDetail = fmt.Sprintf("%v: caller targets %q, runtime serves %q", ErrWorkspaceMismatch,
			req.GetWorkspaceId(), s.sources.WorkspaceID)
		return response, nil
	}
	// the client identity is diagnostic only: it never grants authority
	response.Compatible = true
	response.AllowedControls = supportedControls()
	return response, nil
}

// GetStatus projects the accepted state.
func (s *Server) GetStatus(ctx context.Context, req *hyagentv1.StatusRequest) (*hyagentv1.StatusResponse, error) {
	return s.projection(ctx, req.GetWorkId())
}

// WatchStatus streams a projection whenever the accepted state changes.
func (s *Server) WatchStatus(req *hyagentv1.WatchStatusRequest, stream grpc.ServerStreamingServer[hyagentv1.StatusResponse]) error {
	interval := time.Duration(req.GetPollMillis()) * time.Millisecond
	if interval < s.sources.PollFloor {
		interval = s.sources.PollFloor
	}
	if interval > 5*time.Second {
		interval = 5 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	last := ""
	for {
		projection, err := s.projection(stream.Context(), req.GetWorkId())
		if err != nil {
			return err
		}
		fingerprint, err := projectionFingerprint(projection)
		if err != nil {
			return status.Errorf(codes.Internal, "desktopipc: fingerprinting the current status failed: %v", err)
		}
		if fingerprint != last {
			last = fingerprint
			if err := stream.Send(projection); err != nil {
				return err
			}
		}
		select {
		case <-stream.Context().Done():
			return nil
		case <-ticker.C:
		}
	}
}

// ListOwnedResources projects the HyAgent-owned managed resource registry.
func (s *Server) ListOwnedResources(ctx context.Context,
	req *hyagentv1.ListOwnedResourcesRequest) (*hyagentv1.ListOwnedResourcesResponse, error) {
	_ = req
	resources := s.sources.Governor.Snapshot(ctx)
	budget := s.sources.Governor.Budget()
	response := &hyagentv1.ListOwnedResourcesResponse{Budget: budgetProjection(budget)}
	for _, resource := range resources {
		response.Resources = append(response.Resources, resourceProjection(resource))
	}
	return response, nil
}

// RequestGraceStop is the only control operation of this contract. It never blind-kills an uncertain mutation:
// the decision is answered from accepted durable state by the runtime, and a retained resource is reported.
func (s *Server) RequestGraceStop(ctx context.Context, req *hyagentv1.GraceStopRequest) (
	*hyagentv1.GraceStopResponse, error) {
	_ = ctx
	if s.sources.RequestStop == nil {
		return &hyagentv1.GraceStopResponse{Accepted: false, State: "UNSUPPORTED",
			ErrorDetail: fmt.Sprintf("%v: this runtime has no stop handler", errUnsupportedOperation)}, nil
	}
	// A stop decision must be recorded even if the caller's RPC is cancelled: the
	// deferred-stop path depends on it. Bound the decision instead of using an
	// unbounded background context, and keep the caller's cancellation out of it.
	decisionCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	decision := s.sources.RequestStop(decisionCtx, req.GetReason())
	if decision.Accepted {
		s.stopped.Store(true)
	}
	return &hyagentv1.GraceStopResponse{Accepted: decision.Accepted, State: decision.State,
		RuntimeWillExit: decision.WillExit, ErrorDetail: decision.Detail}, nil
}

// RequestWork is the single admitted mutation of this contract: a Goal-Guard-gated request to execute a Work.
// The runtime decides admission; the desktop never mints authority. A non-admitted request is refused closed
// with the decision and its reasons, and is never dispatched. An admitted request is handed to the runtime's
// owned executor, which remains the only place that may mutate the workspace.
func (s *Server) RequestWork(ctx context.Context, req *hyagentv1.WorkRequest) (*hyagentv1.WorkResponse, error) {
	_ = ctx
	if s.sources.ExecuteWork == nil {
		return &hyagentv1.WorkResponse{ErrorCategory: hyagentv1.ErrorCategory_ERROR_CATEGORY_UNSUPPORTED_OPERATION,
			ErrorDetail: fmt.Sprintf("%v: this runtime does not expose managed Work execution",
				errUnsupportedOperation)}, nil
	}
	goal, err := s.sources.Guard.CurrentGoal(ctx)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, fmt.Sprintf("desktopipc: the accepted goal cannot be "+
			"read: %v", err))
	}
	// Admission is decided entirely by the Goal Guard. A refused admission is a legitimate decision, not a server
	// fault; only an invalid request is an error. The desktop never reaches execution authority.
	decision, err := s.sources.Guard.Admit(ctx, goalguard.AdmissionRequest{
		ActionID:         req.GetActionId(),
		GoalID:           goal.GoalID,
		ExpectedRevision: req.GetExpectedRevision(),
		ActionClass:      req.GetActionClass(),
		ServesOutcome:    req.GetServesOutcome(),
		AdvancesEvidence: req.GetAdvancesEvidence(),
		MutationClass:    req.GetMutationClass(),
		RequiresHuman:    req.GetRequiresHuman(),
		ReadOnly:         req.GetReadOnly(),
		MutatesWorkspace: !req.GetReadOnly(),
	})
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("desktopipc: the work request is invalid: %v", err))
	}
	response := &hyagentv1.WorkResponse{
		Admitted:       decision.Allowed,
		Outcome:        mapWorkOutcome(decision.Outcome),
		DecisionFactId: decision.FactID,
		Reasons:        decision.Reasons,
	}
	if decision.Grant != nil {
		response.Grant = decision.Grant.Token()
	}
	if decision.Allowed {
		executionID, execErr := s.sources.ExecuteWork(ctx, req.GetWorkId(), req.GetActionId())
		response.Executed = execErr == nil
		response.ExecutionId = executionID
		if execErr != nil {
			response.ErrorDetail = execErr.Error()
		}
	}
	return response, nil
}

// mapWorkOutcome projects the Goal Guard admission outcome onto the contract's stable taxonomy.
func mapWorkOutcome(outcome goalguard.AdmissionOutcome) hyagentv1.WorkOutcome {
	switch outcome {
	case goalguard.Allow:
		return hyagentv1.WorkOutcome_WORK_OUTCOME_ALLOW
	case goalguard.Block:
		return hyagentv1.WorkOutcome_WORK_OUTCOME_BLOCK
	case goalguard.Defer:
		return hyagentv1.WorkOutcome_WORK_OUTCOME_DEFER
	case goalguard.HumanAuthorityRequired:
		return hyagentv1.WorkOutcome_WORK_OUTCOME_HUMAN_AUTHORITY_REQUIRED
	case goalguard.RequireReplan:
		return hyagentv1.WorkOutcome_WORK_OUTCOME_REQUIRE_REPLAN
	case goalguard.RequireFactRefresh:
		return hyagentv1.WorkOutcome_WORK_OUTCOME_REQUIRE_FACT_REFRESH
	default:
		return hyagentv1.WorkOutcome_WORK_OUTCOME_UNSPECIFIED
	}
}

// --- projection -----------------------------------------------------------------------------------------

// projection builds the typed status from the accepted runtimes.
func (s *Server) projection(ctx context.Context, workID string) (*hyagentv1.StatusResponse, error) {
	goal, err := s.sources.Guard.CurrentGoal(ctx)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, fmt.Sprintf("desktopipc: the accepted goal cannot be "+
			"read: %v", err))
	}
	guardState, err := s.sources.Guard.GuardState(ctx)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, fmt.Sprintf("desktopipc: the accepted guard state "+
			"cannot be read: %v", err))
	}
	response := &hyagentv1.StatusResponse{
		Goal: &hyagentv1.GoalProjection{
			GoalId:           goal.GoalID,
			Revision:         goal.Revision,
			GuardState:       string(guardState),
			Why:              trimForTransport(goal.Contract.Why, 2048),
			StateChange:      trimForTransport(goal.Contract.StateChange, 2048),
			ExpectedOutcome:  trimForTransport(goal.Contract.ExpectedOutcome, 2048),
			Scope:            trimList(goal.Contract.Scope, 64),
			OutOfScope:       trimList(goal.Contract.OutOfScope, 64),
			Invariants:       trimList(goal.Contract.Invariants, 64),
			RequiredEvidence: trimList(goal.Contract.RequiredEvidence, 64),
			Acceptance:       trimList(goal.Contract.Acceptance, 64),
			StopConditions:   trimList(goal.Contract.StopConditions, 64),
			BlockingBoundary: trimForTransport(goal.Contract.BlockingBoundary, 2048),
			HumanDecisions:   trimList(goal.Contract.HumanDecisions, 64),
			GoalFactId:       goal.FactID,
		},
		Attention:          &hyagentv1.HumanAttentionProjection{},
		FactsSchemaVersion: s.sources.SchemaVersion,
		WorkspaceId:        s.sources.WorkspaceID,
		RuntimeInstanceId:  s.sources.InstanceID,
		ObservedUnixMs:     nowMillis(),
		Sequence:           s.sequence.Add(1),
	}

	if allowed, err := s.sources.Guard.CurrentAllowedWorkSet(ctx); err == nil && allowed != nil {
		response.AllowedWork = trimList(allowed.AllowedWork, 128)
	}
	if blocker, err := s.sources.Guard.CurrentBlockingBoundary(ctx); err == nil && blocker != nil &&
		!blocker.Cleared {
		response.Attention.Blockers = append(response.Attention.Blockers,
			trimForTransport(fmt.Sprintf("%s (%s)", blocker.BlockerID, blocker.BlockerType), 512))
	}
	if recovery, reasons, err := s.sources.Guard.RecoveryStatus(ctx); err == nil {
		response.Attention.RecoveryStatus = string(recovery)
		response.Attention.Reasons = append(response.Attention.Reasons, trimList(reasons, 32)...)
	}
	if deferred, err := s.sources.Guard.CurrentDeferredWork(ctx); err == nil && deferred != nil {
		response.Attention.DeferredWork = append(response.Attention.DeferredWork,
			trimForTransport(fmt.Sprintf("%s: %s", deferred.ActionID, deferred.Reason), 512))
	}
	response.Attention.Required = len(response.Attention.Blockers) > 0 ||
		len(response.Attention.DeferredWork) > 0 ||
		string(guardState) == "BLOCKED" || string(guardState) == "FROZEN_REPLAN_REQUIRED" ||
		string(guardState) == "HUMAN_AUTHORITY_REQUIRED"

	if workID != "" {
		work, err := s.sources.Facts.Work(ctx, workID)
		if err != nil {
			return nil, status.Error(codes.NotFound, fmt.Sprintf("desktopipc: work %q is not an accepted record: "+
				"%v", workID, err))
		}
		response.Work = s.projectWork(ctx, work)
	}

	for _, resource := range s.sources.Governor.Snapshot(ctx) {
		response.Resources = append(response.Resources, resourceProjection(resource))
	}
	response.Budget = budgetProjection(s.sources.Governor.Budget())
	return response, nil
}

// projectWork projects one accepted Work with its latest execution and result.
func (s *Server) projectWork(ctx context.Context, work agentloop.Work) *hyagentv1.WorkProjection {
	projection := &hyagentv1.WorkProjection{
		Present:                    true,
		WorkId:                     work.WorkID,
		Title:                      trimForTransport(work.Title, 512),
		State:                      string(work.State),
		WorkClass:                  work.WorkClass,
		ActionClass:                work.ActionClass,
		ServesOutcome:              trimForTransport(work.ServesOutcome, 1024),
		RequiredEvidence:           trimList(work.RequiredEvidence, 64),
		AdvancesEvidence:           trimList(work.AdvancesEvidence, 64),
		MutatesWorkspace:           work.MutatesWorkspace,
		RequiresHuman:              work.RequiresHuman,
		GoalRevisionAtRegistration: work.GoalRevisionAtRegistration,
		CompletionBasis:            string(work.CompletionBasis),
	}
	if len(work.ExecutionIDs) == 0 {
		return projection
	}
	executionID := work.ExecutionIDs[len(work.ExecutionIDs)-1]
	execution, err := s.sources.Facts.Execution(ctx, executionID)
	if err != nil {
		return projection
	}
	projection.ExecutionId = execution.ExecutionID
	projection.ExecutionState = string(execution.State)
	projection.StopReason = string(execution.StopReason)
	projection.Attempt = int32(execution.Attempt)
	if len(execution.ResultIDs) == 0 {
		return projection
	}
	result, err := s.sources.Facts.Result(ctx, execution.ResultIDs[len(execution.ResultIDs)-1])
	if err != nil {
		return projection
	}
	projection.ResultId = result.ResultID
	projection.ResultState = string(result.State)
	projection.ProcessStarted = result.ProcessStarted
	projection.AssertionSatisfied = result.AssertionSatisfied
	projection.SideEffect = string(result.SideEffect)
	projection.ProducedEvidenceIds = trimList(result.ProducedEvidenceIDs, 64)
	return projection
}

func resourceProjection(resource resourcegov.Resource) *hyagentv1.OwnedResource {
	controls := resource.Controls()
	if controls == nil {
		controls = []string{}
	}
	return &hyagentv1.OwnedResource{
		ResourceId:                resource.ResourceID,
		Kind:                      string(resource.Kind),
		Purpose:                   trimForTransport(resource.Purpose, 512),
		WorkId:                    resource.WorkID,
		State:                     string(resource.State),
		OwnerState:                string(resource.Ownership.State),
		OwnerParty:                string(resource.Ownership.Party),
		OwnerBasis:                string(resource.Ownership.Basis),
		OwnerSource:               trimForTransport(resource.Ownership.Source, 512),
		ManagedResourceContractId: resource.Ownership.ManagedResourceContractID,
		Pid:                       int32(resource.PID),
		Principal:                 trimForTransport(resource.Principal, 256),
		Executable:                trimForTransport(resource.Executable, 1024),
		CpuMillis:                 resource.CPUMillis,
		RssBytes:                  resource.RSSBytes,
		StartedUnixMs:             resource.StartedAt.UnixMilli(),
		Sampled:                   resource.Sampled,
		Controls:                  controls,
	}
}

func budgetProjection(budget resourcegov.Budget) *hyagentv1.ResourceBudgetProjection {
	return &hyagentv1.ResourceBudgetProjection{
		GlobalLimit:      budget.GlobalLimit,
		GlobalInUse:      budget.GlobalInUse,
		GlobalQueued:     budget.GlobalQueued,
		PerProjectLimit:  budget.PerProjectLimit,
		PerProjectInUse:  budget.PerProjectInUse,
		Policy:           budget.Policy,
		ThrottleEvents:   budget.ThrottleEvents,
		RejectedRequests: budget.RejectedRequests,
	}
}

// projectionFingerprint derives a compact change key, so watching sends only real changes.
// projectionFingerprint covers the full observable status, not just a few
// selected status labels: evidence, blocking reasons, process samples and
// resource budgets can change even when the Goal/Work state remains constant.
// Observation clock and stream sequence are excluded so an unchanged status
// does not generate a pointless notification on every poll.
func projectionFingerprint(response *hyagentv1.StatusResponse) (string, error) {
	if response == nil {
		return "", fmt.Errorf("nil Runtime status")
	}
	canonical := proto.Clone(response).(*hyagentv1.StatusResponse)
	canonical.ObservedUnixMs = 0
	canonical.Sequence = 0
	// Resource snapshots may originate from an unordered registry. Their
	// iteration order is not a semantic change.
	sort.Slice(canonical.Resources, func(i, j int) bool {
		return canonical.Resources[i].GetResourceId() < canonical.Resources[j].GetResourceId()
	})
	bytes, err := (proto.MarshalOptions{Deterministic: true}).Marshal(canonical)
	if err != nil {
		return "", err
	}
	fingerprint := sha256.Sum256(bytes)
	return fmt.Sprintf("%x", fingerprint), nil
}

// ensure the projection error taxonomy stays complete for callers that inspect it.
var _ = errorCategoryOf
var _ = errors.Is
