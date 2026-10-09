package provider

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
)

// TurnOutcome classifies one served turn for diagnostics.
type TurnOutcome string

const (
	// TurnOK: the selected provider answered.
	TurnOK TurnOutcome = "OK"
	// TurnFallback: a declared fallback answered after a retryable transport failure of the primary.
	TurnFallback TurnOutcome = "FALLBACK"
	// TurnFailed: nothing answered.
	TurnFailed TurnOutcome = "FAILED"
)

// TurnObservation is the bounded, redacted diagnostic record of one served turn. It exists so a caller can
// explain "which provider served this turn" without persisting provider chatter as Goal truth.
type TurnObservation struct {
	GoalID        string           `json:"goal_id"`
	GoalRevision  int64            `json:"goal_revision"`
	WorkID        string           `json:"work_id"`
	ExecutionID   string           `json:"execution_id"`
	TurnNumber    int              `json:"turn_number"`
	ProviderID    string           `json:"provider_id"`
	AdapterID     string           `json:"adapter_id"`
	Class         Class            `json:"class"`
	Model         string           `json:"model,omitempty"`
	SessionID     string           `json:"session_id,omitempty"`
	Outcome       TurnOutcome      `json:"outcome"`
	ErrorClass    string           `json:"error_class,omitempty"`
	LatencyMillis int64            `json:"latency_millis,omitempty"`
	FallbackFrom  string           `json:"fallback_from,omitempty"`
	Reasons       []string         `json:"reasons,omitempty"`
	ObservedAt    time.Time        `json:"observed_at"`
	Excluded      []RouteExclusion `json:"excluded,omitempty"`
}

// DefaultObservationLimit bounds the in-memory diagnostic ring.
const DefaultObservationLimit = 64

// RouterProvider adapts the capability router to the accepted Native Agent Loop provider boundary. The loop's
// interface is consumed unchanged: this type owns provider selection and transport, and owns no Goal, Work,
// Execution, Result, Evidence or Acceptance truth.
type RouterProvider struct {
	router       *Router
	policy       Policy
	limit        int
	clock        func() time.Time
	mu           sync.Mutex
	observations []TurnObservation
}

// NewRouterProvider wires a router into the loop's provider boundary.
func NewRouterProvider(router *Router, limit int) (*RouterProvider, error) {
	if router == nil {
		return nil, fmt.Errorf("%w: a router is required", ErrInvalidBinding)
	}
	if limit <= 0 {
		limit = DefaultObservationLimit
	}
	return &RouterProvider{router: router, policy: router.Policy(), limit: limit,
		clock: func() time.Time { return time.Now().UTC() }}, nil
}

// Router exposes the router (diagnostic and probe ownership).
func (p *RouterProvider) Router() *Router { return p.router }

// Observations returns the recorded turns, oldest first.
func (p *RouterProvider) Observations() []TurnObservation {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]TurnObservation{}, p.observations...)
}

// LastObservation returns the most recent turn, if any.
func (p *RouterProvider) LastObservation() (TurnObservation, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.observations) == 0 {
		return TurnObservation{}, false
	}
	return p.observations[len(p.observations)-1], true
}

func (p *RouterProvider) observe(observation TurnObservation) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.observations = append(p.observations, observation)
	if len(p.observations) > p.limit {
		p.observations = p.observations[len(p.observations)-p.limit:]
	}
}

// Turn implements agentloop.Provider. It selects a provider by verified capability and explicit policy,
// performs one bounded turn, and parses the answer into proposals. It never executes anything: admission and
// execution stay with the loop.
func (p *RouterProvider) Turn(ctx context.Context, request agentloop.ProviderRequest) (agentloop.ProviderResponse, error) {
	contracts := ToolContracts(request.Tools)
	required := p.requiredCapabilities(contracts)
	input := TurnInput{
		// the provider session is integration state: it is passed as a hint and never as authority
		SessionID:       request.SessionID,
		GoalID:          request.GoalID,
		GoalRevision:    request.GoalRevision,
		WorkID:          request.WorkID,
		ExecutionID:     request.ExecutionID,
		TurnNumber:      request.TurnNumber,
		SystemPrompt:    SystemPrompt,
		UserPrompt:      BuildUserPrompt(turnContextFrom(request.Context, contracts)),
		MaxOutputTokens: 1024,
		Tools:           contracts,
	}
	routeRequest := RouteRequest{
		RequiredCapabilities: required,
		EgressRequirement:    p.policy.EgressRequirement,
		GoalID:               request.GoalID,
		GoalRevision:         request.GoalRevision,
		WorkID:               request.WorkID,
		ExecutionID:          request.ExecutionID,
		TurnNumber:           request.TurnNumber,
	}
	response, decision, err := p.router.Turn(ctx, routeRequest, input)
	observation := TurnObservation{GoalID: request.GoalID, GoalRevision: request.GoalRevision,
		WorkID: request.WorkID, ExecutionID: request.ExecutionID, TurnNumber: request.TurnNumber,
		ProviderID: decision.ProviderID, AdapterID: decision.AdapterID, Class: decision.Class,
		Reasons: decision.Reasons, Excluded: decision.Excluded, ObservedAt: p.clock()}
	if err != nil {
		observation.Outcome = TurnFailed
		observation.ErrorClass = errorClass(err)
		p.observe(observation)
		return agentloop.ProviderResponse{}, bridgeError(ctx, err)
	}
	turn, err := ParseModelTurn(response.Text, contracts)
	if err != nil {
		observation.Outcome = TurnFailed
		observation.ErrorClass = errorClass(err)
		p.observe(observation)
		return agentloop.ProviderResponse{}, err
	}
	observation.Model = response.Model
	observation.SessionID = response.SessionID
	observation.LatencyMillis = response.Facts.LatencyMillis
	observation.FallbackFrom = decision.FallbackFrom
	if decision.FallbackFrom != "" {
		observation.Outcome = TurnFallback
	} else {
		observation.Outcome = TurnOK
	}
	p.observe(observation)
	proposals := make([]agentloop.ToolProposal, 0, len(turn.Proposals))
	for _, proposal := range turn.Proposals {
		proposals = append(proposals, agentloop.ToolProposal{ActionID: proposal.ActionID,
			ToolID: proposal.ToolID, TargetResourceID: proposal.TargetResourceID, Args: proposal.Args})
	}
	return agentloop.ProviderResponse{SessionID: response.SessionID, Proposals: proposals,
		Final: turn.Final, Summary: turn.Summary}, nil
}

// requiredCapabilities derives the capability set a turn needs from what the work declared.
func (p *RouterProvider) requiredCapabilities(contracts []ToolContract) []Capability {
	required := []Capability{CapabilityStructuredJSON}
	if len(contracts) > 0 {
		required = append(required, CapabilityTurnToolProposal)
	}
	required = append(required, CapabilityTurnFinalSummary)
	return required
}

// ToolContracts converts the loop's tool declarations into the adapter-visible contract.
func ToolContracts(specs []agentloop.ToolSpec) []ToolContract {
	out := make([]ToolContract, 0, len(specs))
	for _, spec := range specs {
		out = append(out, ToolContract{ToolID: spec.ToolID, Capability: string(spec.Capability),
			MutationKind: spec.MutationKind, Governed: spec.GovernedMutationClass != ""})
	}
	return out
}

// turnContextFrom maps the loop's refreshed durable context onto the provider-visible context. Every field is
// copied from a current fact; nothing is inferred and nothing is invented.
func turnContextFrom(snapshot agentloop.ContextSnapshot, contracts []ToolContract) TurnContext {
	return TurnContext{
		GoalID:           snapshot.GoalID,
		GoalRevision:     snapshot.GoalRevision,
		GuardState:       string(snapshot.GuardState),
		WorkID:           snapshot.WorkID,
		WorkState:        string(snapshot.WorkState),
		WorkClass:        snapshot.WorkClass,
		AllowedWork:      snapshot.AllowedWork,
		ForbiddenWork:    snapshot.ForbiddenWork,
		BlockedWork:      snapshot.BlockedWork,
		BlockerID:        snapshot.BlockerID,
		BlockerReason:    snapshot.BlockerReason,
		RequiredEvidence: snapshot.RequiredEvidence,
		StopConditions:   snapshot.StopConditions,
		RecentEvidence:   snapshot.ProducedEvidence,
		Tools:            contracts,
	}
}

// bridgeError converts the provider failure taxonomy into the loop's boundary: a retryable transport failure
// becomes the loop's retryable sentinel so the accepted retry classification applies unchanged. Authorization,
// contract and cancellation outcomes are never presented as retryable.
func bridgeError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if isError(err, ErrTransportRetryable) {
		return fmt.Errorf("%w: %v", agentloop.ErrProviderUnavailable, err)
	}
	return err
}

// errorClass names the failure class of one turn for diagnostics.
func errorClass(err error) string {
	switch {
	case err == nil:
		return ""
	case isError(err, ErrTransportRetryable):
		return "TRANSPORT_RETRYABLE"
	case isError(err, ErrCredentialBoundary):
		return "CREDENTIAL"
	case isError(err, ErrEgressDenied):
		return "EGRESS"
	case isError(err, ErrCapabilityUnsupported), isError(err, ErrNoEligibleProvider):
		return "CAPABILITY"
	case isError(err, ErrBindingStale):
		return "BINDING_STALE"
	case isError(err, ErrProviderContractViolation):
		return "CONTRACT"
	case isError(err, context.Canceled), isError(err, context.DeadlineExceeded):
		return "CANCELLED"
	default:
		return "OTHER"
	}
}
