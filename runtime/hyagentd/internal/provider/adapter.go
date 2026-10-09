package provider

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
)

// ToolContract is what an adapter must know about a tool to ask a model about it. It carries no authority:
// the agent loop admits every proposal (packet §5).
type ToolContract struct {
	ToolID       string `json:"tool_id"`
	Capability   string `json:"capability"`
	MutationKind string `json:"mutation_kind,omitempty"`
	// Governed marks a mutation that the Goal Guard governs rather than a plain workspace action.
	Governed bool `json:"governed,omitempty"`
}

// TurnInput is one provider turn request as an adapter sees it. It carries the refreshed durable context, not
// a conversation transcript: the provider's session is integration state (technology-selection-v3.md §11).
type TurnInput struct {
	SessionID       string
	GoalID          string
	GoalRevision    int64
	WorkID          string
	ExecutionID     string
	TurnNumber      int
	SystemPrompt    string
	UserPrompt      string
	Model           string
	MaxOutputTokens int
	Tools           []ToolContract
}

// AdapterResponse is one model turn as an adapter returns it, plus the transport facts that make it
// auditable.
type AdapterResponse struct {
	// Text is the raw model answer. Parsing into proposals is the turn protocol's job (turn.go).
	Text string
	// SessionID is provider-side integration state, never Goal truth.
	SessionID    string
	Model        string
	FinishReason string
	Facts        TransportFacts
}

// ProbeObservation is one bounded capability observation.
//
// Verified is never a declaration: each entry must also appear in Attestations, which names the bounded
// observation that asserted the behaviour and digests its exchange (R1-P1-5).
type ProbeObservation struct {
	Availability Availability
	Verified     []Capability
	Attestations []CapabilityAttestation
	// ModelMatched reports the model identity a model listing matched. It is availability/identity evidence
	// and attests no capability by itself.
	ModelMatched string
	StatusCode   int
	FailureClass ProbeFailureClass
	Detail       string
	Facts        TransportFacts
}

// ProbeSystemPrompt marks a bounded capability observation so it is distinguishable from a work turn (a probe
// never carries goal/work metadata and never proposes an executed action).
const ProbeSystemPrompt = "HYAGENT-CAPABILITY-PROBE: this is a bounded capability observation of the " +
	"endpoint. Answer with exactly one JSON object in the required schema and nothing else."

// ProbeSyntheticToolID is a tool identity used only inside a capability observation. It is never declared to
// an agent loop and never executed: the observation only checks that the endpoint can emit the proposal shape.
const ProbeSyntheticToolID = "hyagent.capability.probe"

// ProbeMaxOutputTokens bounds the answer of one capability observation.
const ProbeMaxOutputTokens = 96

// Adapter is one bounded provider integration. An adapter never selects providers, never retries, never
// manages credentials and never decides authority: the router selects, the loop retries and classifies, the
// credential boundary resolves.
type Adapter interface {
	// ID is the stable adapter identity recorded in bindings.
	ID() string
	// Transport is the transport kind this adapter implements.
	Transport() TransportKind
	// Classes lists the provider classes this adapter may serve.
	Classes() []Class
	// Turn performs one bounded provider request.
	Turn(ctx context.Context, binding ProviderBinding, credential Secret, input TurnInput,
		client *http.Client) (AdapterResponse, error)
	// Probe performs one bounded capability observation. It never changes capability by assumption: it reports
	// what a real invocation demonstrated.
	Probe(ctx context.Context, binding ProviderBinding, credential Secret,
		client *http.Client) (ProbeObservation, error)
}

// AdapterSet resolves the adapter of a binding.
type AdapterSet struct {
	byID map[string]Adapter
}

// NewAdapterSet builds an adapter set. Two adapters may not share an id.
func NewAdapterSet(adapters ...Adapter) (*AdapterSet, error) {
	set := &AdapterSet{byID: map[string]Adapter{}}
	for _, adapter := range adapters {
		if adapter == nil {
			return nil, fmt.Errorf("%w: nil adapter", ErrInvalidBinding)
		}
		id := strings.TrimSpace(adapter.ID())
		if id == "" {
			return nil, fmt.Errorf("%w: adapter id is required", ErrInvalidBinding)
		}
		if _, exists := set.byID[id]; exists {
			return nil, fmt.Errorf("%w: duplicate adapter id %q", ErrInvalidBinding, id)
		}
		set.byID[id] = adapter
	}
	return set, nil
}

// IDs lists the adapter identities in deterministic order.
func (s *AdapterSet) IDs() []string {
	out := make([]string, 0, len(s.byID))
	for id := range s.byID {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// For resolves the adapter of one binding and verifies that adapter, transport and class agree. A binding may
// never be served by an adapter that does not declare its transport or class.
func (s *AdapterSet) For(binding ProviderBinding) (Adapter, error) {
	adapter, ok := s.byID[binding.AdapterID]
	if !ok {
		return nil, fmt.Errorf("%w: provider %s names unknown adapter %q (known: %v)", ErrInvalidBinding,
			binding.ProviderID, binding.AdapterID, s.IDs())
	}
	if adapter.Transport() != binding.Transport {
		return nil, fmt.Errorf("%w: provider %s declares transport %s but adapter %s implements %s",
			ErrInvalidBinding, binding.ProviderID, binding.Transport, adapter.ID(), adapter.Transport())
	}
	for _, class := range adapter.Classes() {
		if class == binding.Class {
			return adapter, nil
		}
	}
	return nil, fmt.Errorf("%w: adapter %s does not serve provider class %s (provider %s)", ErrInvalidBinding,
		adapter.ID(), binding.Class, binding.ProviderID)
}
