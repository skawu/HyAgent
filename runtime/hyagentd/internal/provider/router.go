package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// ExclusionCode explains why a candidate was not selected. Every exclusion is a fail-closed reason, never a
// preference about a brand.
type ExclusionCode string

const (
	// ExcludeNotFound: no current binding exists for the id.
	ExcludeNotFound ExclusionCode = "BINDING_NOT_FOUND"
	// ExcludeStale: the binding is superseded and must not be reused silently.
	ExcludeStale ExclusionCode = "BINDING_STALE"
	// ExcludePinned: the request pinned another provider.
	ExcludePinned ExclusionCode = "NOT_PINNED"
	// ExcludeClass: the class is not in the policy preference for this request.
	ExcludeClass ExclusionCode = "CLASS_NOT_ALLOWED"
	// ExcludeCapability: a required capability is not verified.
	ExcludeCapability ExclusionCode = "CAPABILITY_NOT_VERIFIED"
	// ExcludeEgress: the binding's egress boundary is weaker than the request allows.
	ExcludeEgress ExclusionCode = "EGRESS_NOT_ALLOWED"
	// ExcludeCredential: the credential boundary cannot be satisfied.
	ExcludeCredential ExclusionCode = "CREDENTIAL_UNAVAILABLE"
	// ExcludeAvailability: the last observation says the endpoint was unreachable.
	ExcludeAvailability ExclusionCode = "UNREACHABLE"
	// ExcludeAdapter: no adapter matches the binding's transport/class.
	ExcludeAdapter ExclusionCode = "ADAPTER_MISMATCH"
	// ExcludeLifecycleUnknown: the request needs an accountable runtime owner and the binding states UNKNOWN.
	ExcludeLifecycleUnknown ExclusionCode = "LIFECYCLE_OWNER_UNKNOWN"
)

// RouteExclusion is one recorded reason.
type RouteExclusion struct {
	ProviderID string        `json:"provider_id"`
	Code       ExclusionCode `json:"code"`
	Reason     string        `json:"reason"`
}

// RouteRequest is one routing question. It carries the current Goal/Work identity so a decision can be proven
// not to move it.
type RouteRequest struct {
	RequiredCapabilities []Capability
	EgressRequirement    EgressBoundary
	ProviderID           string
	// RequireKnownLifecycleOwner demands that the runtime behind the endpoint has an accountable lifecycle
	// owner. UNKNOWN stays a legal state, but a request that needs that accountability is refused rather than
	// served by a deployment whose boundary is unknown.
	RequireKnownLifecycleOwner bool
	GoalID                     string
	GoalRevision               int64
	WorkID                     string
	ExecutionID                string
	TurnNumber                 int
}

// RouteDecision is the durable, explainable result of one routing question.
type RouteDecision struct {
	ProviderID       string            `json:"provider_id"`
	AdapterID        string            `json:"adapter_id"`
	Class            Class             `json:"class"`
	BindingRevision  int64             `json:"binding_revision"`
	BindingFactID    string            `json:"binding_fact_id"`
	Capabilities     CapabilityProfile `json:"capabilities"`
	Egress           EgressBoundary    `json:"egress"`
	CredentialRef    CredentialRef     `json:"credential_reference"`
	CredentialSource string            `json:"credential_source"`
	Availability     Availability      `json:"availability"`
	ProbeFactID      string            `json:"probe_fact_id,omitempty"`
	// GoalIdentity records the identity the decision was made for: a provider switch can never change it.
	GoalID       string `json:"goal_id"`
	GoalRevision int64  `json:"goal_revision"`
	WorkID       string `json:"work_id"`
	ExecutionID  string `json:"execution_id"`
	TurnNumber   int    `json:"turn_number"`
	// FallbackFrom names the provider whose *transport* failed before this one was used.
	FallbackFrom string           `json:"fallback_from,omitempty"`
	Reasons      []string         `json:"reasons"`
	Excluded     []RouteExclusion `json:"excluded,omitempty"`
	DecidedAt    time.Time        `json:"decided_at"`
}

// Policy is the explicit routing policy. Selection follows this policy and verified capability only: no brand
// preference, no locality preference, no implicit failover.
type Policy struct {
	// PinnedProviderID forces one provider.
	PinnedProviderID string
	// ClassPreference is the operator's explicit class order.
	ClassPreference []Class
	// RequiredCapabilities applies when a request does not name any.
	RequiredCapabilities []Capability
	// EgressRequirement is the maximum egress this workspace allows.
	EgressRequirement EgressBoundary
	// AllowFallback permits using a provider's explicitly declared fallback list after a *retryable transport*
	// failure. It never applies to authorization, contract or capability failures.
	AllowFallback bool
	// FallbackProviderIDs is the policy-level fallback list.
	FallbackProviderIDs []string
	// AllowUnreachable keeps an endpoint whose last probe was unreachable in the candidate set. It is false by
	// default: an unreachable endpoint is not a capability question, but it cannot serve a turn.
	AllowUnreachable bool
}

// Router selects providers and performs bounded turns through adapters.
type Router struct {
	registry      *Registry
	adapters      *AdapterSet
	credentials   CredentialBoundary
	policy        Policy
	baseTransport http.RoundTripper
	clock         func() time.Time
}

// RouterConfig wires a router. BaseTransport is optional and only supplies TLS trust/proxy/dialer
// configuration; it never relaxes the host allowlist or the egress boundary.
type RouterConfig struct {
	Registry      *Registry
	Adapters      *AdapterSet
	Credentials   CredentialBoundary
	Policy        Policy
	BaseTransport http.RoundTripper
}

// NewRouter validates the wiring once, so a misconfigured router fails at construction rather than mid-turn.
func NewRouter(config RouterConfig) (*Router, error) {
	if config.Registry == nil {
		return nil, fmt.Errorf("%w: a binding registry is required", ErrInvalidBinding)
	}
	if config.Adapters == nil {
		return nil, fmt.Errorf("%w: an adapter set is required", ErrInvalidBinding)
	}
	policy := config.Policy
	if policy.EgressRequirement != "" && !policy.EgressRequirement.valid() {
		return nil, fmt.Errorf("%w: unknown egress requirement %q", ErrInvalidBinding, policy.EgressRequirement)
	}
	for _, class := range policy.ClassPreference {
		if !class.valid() {
			return nil, fmt.Errorf("%w: unknown class %q in the policy preference", ErrInvalidBinding, class)
		}
	}
	for _, capability := range policy.RequiredCapabilities {
		if !capability.valid() {
			return nil, fmt.Errorf("%w: unknown required capability %q", ErrInvalidBinding, capability)
		}
	}
	return &Router{registry: config.Registry, adapters: config.Adapters, credentials: config.Credentials,
		policy: policy, baseTransport: config.BaseTransport,
		clock: func() time.Time { return time.Now().UTC() }}, nil
}

// Policy returns the effective policy (diagnostic).
func (r *Router) Policy() Policy { return r.policy }

// Registry exposes the binding registry for callers that persist bindings.
func (r *Router) Registry() *Registry { return r.registry }

// Explain returns the decision for a request *without* invoking anything: it is the auditable answer to "which
// provider would serve this turn, and why not the others".
func (r *Router) Explain(ctx context.Context, request RouteRequest) (RouteDecision, error) {
	required := request.RequiredCapabilities
	if len(required) == 0 {
		required = r.policy.RequiredCapabilities
	}
	if len(required) == 0 {
		return RouteDecision{}, fmt.Errorf("%w: a route needs at least one required capability",
			ErrNoEligibleProvider)
	}
	decision := RouteDecision{GoalID: request.GoalID, GoalRevision: request.GoalRevision,
		WorkID: request.WorkID, ExecutionID: request.ExecutionID, TurnNumber: request.TurnNumber,
		DecidedAt: r.clock()}

	candidates, exclusions, err := r.candidates(ctx, request)
	if err != nil {
		return decision, err
	}
	decision.Excluded = exclusions
	egressRequirement := request.EgressRequirement
	if egressRequirement == "" {
		egressRequirement = r.policy.EgressRequirement
	}
	// The checks run in a fixed, documented order so an exclusion reason stays deterministic: egress boundary,
	// credential boundary, verified capability, adapter, availability, lifecycle accountability. Boundary
	// failures are reported before capability questions: a request that may not leave the process cannot even
	// be asked, and an endpoint that cannot be authenticated cannot verify anything.
	for _, binding := range candidates {
		if egressRequirement != "" && binding.Egress.rank() > egressRequirement.rank() {
			decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
				Code: ExcludeEgress,
				Reason: fmt.Sprintf("binding egress %s is weaker than the required %s", binding.Egress,
					egressRequirement)})
			continue
		}
		if _, err := r.credentials.Resolve(ctx, binding); err != nil {
			decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
				Code: ExcludeCredential, Reason: err.Error()})
			continue
		}
		profile, err := r.registry.EffectiveCapabilities(ctx, binding)
		if err != nil {
			decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
				Code: ExcludeCapability, Reason: err.Error()})
			continue
		}
		if missing := missingCapabilities(required, profile); len(missing) > 0 {
			decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
				Code: ExcludeCapability,
				Reason: fmt.Sprintf("capabilities not verified: %v (declared %v, verified %v)",
					capabilityStrings(missing), capabilityStrings(profile.Declared),
					capabilityStrings(profile.Verified))})
			continue
		}
		adapter, err := r.adapters.For(binding)
		if err != nil {
			decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
				Code: ExcludeAdapter, Reason: err.Error()})
			continue
		}
		probe, err := r.registry.CurrentProbe(ctx, binding.ProviderID)
		if err != nil {
			decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
				Code: ExcludeAvailability, Reason: err.Error()})
			continue
		}
		if probe != nil && probe.Availability == AvailabilityUnreachable && !r.policy.AllowUnreachable {
			decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
				Code:   ExcludeAvailability,
				Reason: "the last capability probe could not reach the endpoint"})
			continue
		}
		if request.RequireKnownLifecycleOwner {
			lifecycle, ok := binding.OwnerFor(OwnerLifecycle)
			if !ok || lifecycle.State != OwnerKnown {
				decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
					Code: ExcludeLifecycleUnknown,
					Reason: "this request needs an accountable runtime lifecycle owner; the binding states " +
						string(lifecycle.State) + " (UNKNOWN is legal, but it cannot carry this operation)"})
				continue
			}
		}
		decision.ProviderID = binding.ProviderID
		decision.AdapterID = adapter.ID()
		decision.Class = binding.Class
		decision.BindingRevision = binding.Revision
		decision.BindingFactID = binding.FactID
		decision.Capabilities = profile
		decision.Egress = binding.Egress
		decision.CredentialRef = binding.Credential
		decision.CredentialSource = DescribeRef(binding.Credential)
		if probe != nil {
			decision.Availability = probe.Availability
			decision.ProbeFactID = probe.FactID
		} else {
			decision.Availability = AvailabilityUnknown
		}
		decision.Reasons = []string{
			fmt.Sprintf("capabilities verified: %v", capabilityStrings(required)),
			fmt.Sprintf("class %s selected by explicit policy order %v", binding.Class,
				classStrings(r.policy.ClassPreference)),
			fmt.Sprintf("egress %s satisfies the requirement %s", binding.Egress,
				fallback(string(egressRequirement), "<none>")),
			DescribeRef(binding.Credential),
			"provider session/state is integration state: Goal identity " +
				bindingIdentity(decision) + " is unchanged by this decision",
		}
		if probe == nil {
			decision.Reasons = append(decision.Reasons,
				"no capability probe has been recorded: only explicitly asserted capabilities are relied on")
		}
		return decision, nil
	}
	return decision, fmt.Errorf("%w: no current binding satisfies %v (see exclusions)",
		ErrNoEligibleProvider, capabilityStrings(required))
}

// candidates orders the candidate bindings deterministically: an explicit pin first, then the policy class
// preference, then provider id. Brand and locality never take part.
func (r *Router) candidates(ctx context.Context, request RouteRequest) ([]ProviderBinding, []RouteExclusion,
	error) {
	var exclusions []RouteExclusion
	pinned := strings.TrimSpace(request.ProviderID)
	if pinned == "" {
		pinned = strings.TrimSpace(r.policy.PinnedProviderID)
	}
	all, err := r.registry.Bindings(ctx)
	if err != nil {
		return nil, exclusions, err
	}
	if pinned != "" {
		binding, err := r.registry.CurrentBinding(ctx, pinned)
		if err != nil {
			exclusions = append(exclusions, RouteExclusion{ProviderID: pinned, Code: ExcludeNotFound,
				Reason: err.Error()})
			return nil, exclusions, nil
		}
		if !binding.Current() {
			exclusions = append(exclusions, RouteExclusion{ProviderID: pinned, Code: ExcludeStale,
				Reason: "the pinned binding is superseded and must not be reused silently"})
			return nil, exclusions, nil
		}
		return []ProviderBinding{binding}, exclusions, nil
	}
	ranked := append([]ProviderBinding{}, all...)
	sort.SliceStable(ranked, func(i, j int) bool {
		left, right := classRank(r.policy.ClassPreference, ranked[i].Class),
			classRank(r.policy.ClassPreference, ranked[j].Class)
		if left != right {
			return left < right
		}
		return ranked[i].ProviderID < ranked[j].ProviderID
	})
	return ranked, exclusions, nil
}

// Prepare resolves everything one turn needs: the decision, the binding, the adapter, the bounded client and
// the credential. Any failure is fail-closed and nothing is sent.
type PreparedTurn struct {
	Decision   RouteDecision
	Binding    ProviderBinding
	Adapter    Adapter
	Client     *http.Client
	Credential Secret
}

// Prepare implements selection plus preparation without invoking the provider.
func (r *Router) Prepare(ctx context.Context, request RouteRequest) (PreparedTurn, error) {
	decision, err := r.Explain(ctx, request)
	if err != nil {
		return PreparedTurn{Decision: decision}, err
	}
	binding, err := r.registry.CurrentBinding(ctx, decision.ProviderID)
	if err != nil {
		return PreparedTurn{Decision: decision}, err
	}
	adapter, err := r.adapters.For(binding)
	if err != nil {
		return PreparedTurn{Decision: decision}, err
	}
	client, err := NewBoundedClientWithTransport(binding, RequestTimeout(binding), r.baseTransport)
	if err != nil {
		return PreparedTurn{Decision: decision}, err
	}
	credential, err := r.credentials.Resolve(ctx, binding)
	if err != nil {
		return PreparedTurn{Decision: decision}, err
	}
	return PreparedTurn{Decision: decision, Binding: binding, Adapter: adapter, Client: client,
		Credential: credential}, nil
}

// Turn selects a provider, performs one bounded turn and, only on a retryable transport failure with an
// explicit fallback list, tries the declared fallback. The returned decision records which provider answered.
func (r *Router) Turn(ctx context.Context, request RouteRequest,
	input TurnInput) (AdapterResponse, RouteDecision, error) {
	prepared, err := r.Prepare(ctx, request)
	if err != nil {
		return AdapterResponse{}, prepared.Decision, err
	}
	response, err := prepared.Adapter.Turn(ctx, prepared.Binding, prepared.Credential, input, prepared.Client)
	if err == nil {
		return response, prepared.Decision, nil
	}
	if !r.policy.AllowFallback || !isError(err, ErrTransportRetryable) || ctx.Err() != nil {
		return AdapterResponse{}, prepared.Decision, err
	}
	fallbacks := append([]string{}, r.policy.FallbackProviderIDs...)
	fallbacks = append(fallbacks, prepared.Binding.FallbackProviderIDs...)
	seen := map[string]bool{prepared.Binding.ProviderID: true}
	var lastErr = err
	for _, candidate := range fallbacks {
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		fallbackRequest := request
		fallbackRequest.ProviderID = candidate
		fallbackPrepared, err := r.Prepare(ctx, fallbackRequest)
		if err != nil {
			lastErr = err
			continue
		}
		fallbackResponse, fallbackErr := fallbackPrepared.Adapter.Turn(ctx, fallbackPrepared.Binding,
			fallbackPrepared.Credential, input, fallbackPrepared.Client)
		if fallbackErr == nil {
			decision := fallbackPrepared.Decision
			decision.FallbackFrom = prepared.Binding.ProviderID
			decision.Reasons = append([]string{
				"fallback used after a retryable transport failure of " + prepared.Binding.ProviderID +
					"; Goal identity is unchanged and no external action was replayed"}, decision.Reasons...)
			return fallbackResponse, decision, nil
		}
		lastErr = fallbackErr
		if ctx.Err() != nil {
			return AdapterResponse{}, prepared.Decision, ctx.Err()
		}
		if !isError(fallbackErr, ErrTransportRetryable) {
			return AdapterResponse{}, prepared.Decision, fallbackErr
		}
	}
	return AdapterResponse{}, prepared.Decision, lastErr
}

// ProbeProvider performs a real bounded capability probe and records it durably. Capability and availability
// are recorded as observations, never as ownership.
func (r *Router) ProbeProvider(ctx context.Context, providerID string) (ProbeResult, error) {
	binding, err := r.registry.CurrentBinding(ctx, providerID)
	if err != nil {
		return ProbeResult{}, err
	}
	if !binding.Current() {
		return ProbeResult{}, fmt.Errorf("%w: %s is %s", ErrBindingStale, providerID, binding.State)
	}
	adapter, err := r.adapters.For(binding)
	if err != nil {
		return ProbeResult{}, err
	}
	client, err := NewBoundedClientWithTransport(binding, RequestTimeout(binding), r.baseTransport)
	if err != nil {
		return ProbeResult{}, err
	}
	credential, err := r.credentials.Resolve(ctx, binding)
	if err != nil {
		// a missing credential is recorded as a credential failure observation: nothing was sent
		probe := ProbeResult{ProviderID: providerID, AdapterID: adapter.ID(),
			Availability: AvailabilityUnknown, FailureClass: ProbeCredential,
			Detail: Redact(err.Error(), credential)}
		return r.registry.RecordProbe(ctx, probe)
	}
	observation, err := adapter.Probe(ctx, binding, credential, client)
	if err != nil {
		observation = ProbeObservation{Availability: AvailabilityUnreachable,
			FailureClass: classifyProbeFailure(err), Detail: Redact(err.Error(), credential),
			Facts: TransportFacts{ProviderID: providerID, AdapterID: adapter.ID(), Egress: binding.Egress}}
	}
	probe := ProbeResult{ProviderID: providerID, AdapterID: adapter.ID(),
		Availability: observation.Availability, VerifiedCapabilities: observation.Verified,
		StatusCode: observation.StatusCode, FailureClass: observation.FailureClass,
		LatencyMillis: observation.Facts.LatencyMillis, Detail: Redact(observation.Detail, credential)}
	return r.registry.RecordProbe(ctx, probe)
}

func missingCapabilities(required []Capability, profile CapabilityProfile) []Capability {
	var missing []Capability
	for _, capability := range required {
		if !profile.Verifies(capability) {
			missing = append(missing, capability)
		}
	}
	return missing
}

func capabilityStrings(in []Capability) []string {
	out := make([]string, 0, len(in))
	for _, capability := range in {
		out = append(out, string(capability))
	}
	return out
}

func classStrings(in []Class) []string {
	out := make([]string, 0, len(in))
	for _, class := range in {
		out = append(out, string(class))
	}
	return out
}

func classRank(preference []Class, class Class) int {
	for index, candidate := range preference {
		if candidate == class {
			return index
		}
	}
	return len(preference)
}

func bindingIdentity(decision RouteDecision) string {
	return fmt.Sprintf("goal=%s revision=%d work=%s execution=%s",
		decision.GoalID, decision.GoalRevision, decision.WorkID, decision.ExecutionID)
}

// asRetryableError is used by callers that need the retryable classification of an error.
func asRetryableError(err error) bool { return errors.Is(err, ErrTransportRetryable) }
