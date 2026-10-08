package agentloop

import (
	"context"
	"fmt"
	"sync"
)

// The provider boundary (packet §16). This loop owns the turn lifecycle, the request/response boundary,
// cancellation, retry classification and the context-refresh trigger. Provider selection, model routing,
// fallback routing, key management and the model catalog belong to #89 and are deliberately absent.

// ToolProposal is one action a provider model proposes. A proposal carries no authority (TPR-AGENT-005).
type ToolProposal struct {
	ActionID         string            `json:"action_id"`
	ToolID           string            `json:"tool_id"`
	TargetResourceID string            `json:"target_resource_id,omitempty"`
	Args             map[string]string `json:"args,omitempty"`
}

// ProviderRequest is what the provider sees. It carries the refreshed durable context, not a chat string.
type ProviderRequest struct {
	SessionID    string
	ExecutionID  string
	WorkID       string
	GoalID       string
	GoalRevision int64
	TurnNumber   int
	Context      ContextSnapshot
	Tools        []ToolSpec
}

// ProviderResponse is one model turn.
type ProviderResponse struct {
	SessionID string
	Proposals []ToolProposal
	Final     bool
	Summary   string
}

// Provider is the minimal model boundary.
type Provider interface {
	Turn(ctx context.Context, req ProviderRequest) (ProviderResponse, error)
}

// ErrProviderUnavailable is a transient provider/transport failure: retryable (packet §13).
var ErrProviderUnavailable = fmt.Errorf("agentloop: provider turn failed")

// ScriptedProvider is a deterministic fixture provider. It never selects models or routes; it replays a
// scripted plan so the loop's guarantees can be proven mechanically.
type ScriptedProvider struct {
	mu           sync.Mutex
	scripts      map[string][]ProviderResponse
	failures     map[string][]error
	turnFailures map[string]map[int]error
	lost         bool
	turns        int
	// OnTurn is an optional hook (used to observe cancellation behaviour inside a turn). It is invoked
	// without holding the provider lock, so a hook may itself act on the provider or on the loop.
	OnTurn func(ctx context.Context, req ProviderRequest) error
}

func NewScriptedProvider() *ScriptedProvider {
	return &ScriptedProvider{scripts: map[string][]ProviderResponse{}, failures: map[string][]error{},
		turnFailures: map[string]map[int]error{}}
}

// FailTurn registers a failure for one specific turn number of one work identity, so a test can let earlier
// turns succeed and make exactly one later turn fail.
func (p *ScriptedProvider) FailTurn(workID string, turnNumber int, err error) *ScriptedProvider {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.turnFailures[workID] == nil {
		p.turnFailures[workID] = map[int]error{}
	}
	p.turnFailures[workID][turnNumber] = err
	return p
}

// Script registers the responses for one work identity, in turn order.
func (p *ScriptedProvider) Script(workID string, responses ...ProviderResponse) *ScriptedProvider {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.scripts[workID] = responses
	return p
}

// FailNext registers transport failures for one work identity, in turn order.
func (p *ScriptedProvider) FailNext(workID string, errs ...error) *ScriptedProvider {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.failures[workID] = errs
	return p
}

// LoseSession simulates a provider session disappearing (TP-12 proof A).
func (p *ScriptedProvider) LoseSession() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lost = true
}

func (p *ScriptedProvider) Turn(ctx context.Context, req ProviderRequest) (ProviderResponse, error) {
	p.mu.Lock()
	hook := p.OnTurn
	p.mu.Unlock()
	if hook != nil {
		// the hook runs outside the provider lock: a hook that mutates the provider (for example to lose a
		// session) must not deadlock against the turn that is already in progress
		if err := hook(ctx, req); err != nil {
			return ProviderResponse{}, err
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.turns++
	if err := ctx.Err(); err != nil {
		return ProviderResponse{}, err
	}
	if turnErr, ok := p.turnFailures[req.WorkID][req.TurnNumber]; ok {
		if turnErr == nil {
			turnErr = fmt.Errorf("%w: transient failure", ErrProviderUnavailable)
		}
		return ProviderResponse{}, turnErr
	}
	if p.lost {
		p.lost = false
		return ProviderResponse{}, fmt.Errorf("%w: session lost", ErrProviderUnavailable)
	}
	if queue := p.failures[req.WorkID]; len(queue) > 0 {
		err := queue[0]
		p.failures[req.WorkID] = queue[1:]
		if err == nil {
			err = fmt.Errorf("%w: transient failure", ErrProviderUnavailable)
		}
		return ProviderResponse{}, err
	}
	script := p.scripts[req.WorkID]
	if req.TurnNumber < 0 || req.TurnNumber >= len(script) {
		// no more plan: the model reports that it is done
		return ProviderResponse{SessionID: req.SessionID, Final: true,
			Summary: "no further actions planned"}, nil
	}
	response := script[req.TurnNumber]
	if response.SessionID == "" {
		response.SessionID = req.SessionID
	}
	return response, nil
}

// Turns reports how many turns the fixture served (test observability only).
func (p *ScriptedProvider) Turns() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.turns
}
