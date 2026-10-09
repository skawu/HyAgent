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
	// ExcludeProbeStale: an observation exists but does not apply to this exact binding revision/adapter, so
	// no capability can be treated as verified (R1-P0-3).
	ExcludeProbeStale ExclusionCode = "PROBE_STALE"
	// ExcludeManagedGrounding: the management claim is no longer grounded in current accepted responsibility
	// facts (R1-P0-1).
	ExcludeManagedGrounding ExclusionCode = "MANAGED_GROUNDING_INVALID"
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
	dialPolicy    DialPolicy
	readBinding   func(ctx context.Context, providerID string) (ProviderBinding, error)
	beforeConfirm func(ctx context.Context) error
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
	// DialPolicy supplies the resolver/dialer seams for outbound connections. It never relaxes a rule: a
	// LOCAL_ONLY binding is always checked against the actual destination address (R2-P0-1).
	DialPolicy DialPolicy
	// ReadBinding is an optional read seam used by tests to interleave a concurrent binding replacement
	// deterministically between admission and dispatch. Production leaves it nil.
	ReadBinding func(ctx context.Context, providerID string) (ProviderBinding, error)
	// BeforeConfirm is an optional seam invoked after admission and before the dispatch confirmation, so a test
	// can reproduce the R1-P0-4 interleaving deterministically. It cannot relax any gate: whatever it does, the
	// confirmation and the immutable selection still decide.
	BeforeConfirm func(ctx context.Context) error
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
		policy: policy, baseTransport: config.BaseTransport, dialPolicy: config.DialPolicy,
		readBinding: config.ReadBinding, beforeConfirm: config.BeforeConfirm,
		clock: func() time.Time { return time.Now().UTC() }}, nil
}

// Policy returns the effective policy (diagnostic).
func (r *Router) Policy() Policy { return r.policy }

// Registry exposes the binding registry for callers that persist bindings.
func (r *Router) Registry() *Registry { return r.registry }

// selection is the immutable result of admission: the exact binding revision, adapter, capability profile and
// probe that passed every gate. Prepare builds the request from *this* value and never from a re-read, so a
// concurrent rebind cannot make the runtime execute a revision that admission never approved (R1-P0-4).
type selection struct {
	binding     ProviderBinding
	adapter     Adapter
	profile     CapabilityProfile
	probeFactID string
}

// readCurrent reads the current projection through the configured read seam.
func (r *Router) readCurrent(ctx context.Context, providerID string) (ProviderBinding, error) {
	if r.readBinding != nil {
		return r.readBinding(ctx, providerID)
	}
	return r.registry.CurrentBinding(ctx, providerID)
}

// selectBinding runs every admission gate and returns the chosen decision together with the immutable
// selection. It invokes nothing: the returned selection is what Prepare is allowed to dispatch.
func (r *Router) selectBinding(ctx context.Context, request RouteRequest) (RouteDecision, *selection, error) {
	required := request.RequiredCapabilities
	if len(required) == 0 {
		required = r.policy.RequiredCapabilities
	}
	if len(required) == 0 {
		return RouteDecision{}, nil, fmt.Errorf("%w: a route needs at least one required capability",
			ErrNoEligibleProvider)
	}
	decision := RouteDecision{GoalID: request.GoalID, GoalRevision: request.GoalRevision,
		WorkID: request.WorkID, ExecutionID: request.ExecutionID, TurnNumber: request.TurnNumber,
		DecidedAt: r.clock()}

	candidates, exclusions, err := r.candidates(ctx, request)
	if err != nil {
		return decision, nil, err
	}
	decision.Excluded = exclusions
	egressRequirement := request.EgressRequirement
	if egressRequirement == "" {
		egressRequirement = r.policy.EgressRequirement
	}
	// The checks run in a fixed, documented order so an exclusion reason stays deterministic: egress boundary,
	// credential boundary, management grounding, verified capability (with probe freshness), adapter,
	// availability, lifecycle accountability. Boundary failures are reported before capability questions: a
	// request that may not leave the process cannot even be asked, and an endpoint that cannot be authenticated
	// cannot verify anything.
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
		// a management claim is re-checked at consumption time: accepted responsibility facts can be
		// superseded after the binding was registered, and a stale grant must not keep authorising it (R1-P0-1)
		if binding.Managed {
			if err := r.registry.VerifyManagedGrounding(ctx, binding); err != nil {
				decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
					Code: ExcludeManagedGrounding, Reason: err.Error()})
				continue
			}
		}
		status, err := r.registry.CapabilityStatus(ctx, binding)
		if err != nil {
			decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
				Code: ExcludeCapability, Reason: err.Error()})
			continue
		}
		if status.Stale {
			// an observation exists but does not apply to this exact revision/adapter: it must never authorise
			// a route to an endpoint that was never probed (R1-P0-3)
			decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
				Code: ExcludeProbeStale,
				Reason: "the recorded observation does not apply to this binding revision: " +
					status.StaleReason})
			continue
		}
		profile := CapabilityProfile{Declared: status.Declared, Verified: status.Verified,
			Model: binding.Capabilities.Model, MaxContextTokens: binding.Capabilities.MaxContextTokens}
		if missing := missingCapabilities(required, profile); len(missing) > 0 {
			decision.Excluded = append(decision.Excluded, RouteExclusion{ProviderID: binding.ProviderID,
				Code: ExcludeCapability,
				Reason: fmt.Sprintf("capabilities not verified by a bounded observation: %v (declared %v, "+
					"verified %v)", capabilityStrings(missing), capabilityStrings(profile.Declared),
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
				Reason: "the last observation could not reach the endpoint"})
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
			fmt.Sprintf("capabilities verified by bounded observation: %v (attested by %v)",
				capabilityStrings(required), attestationNames(status.Attestations)),
			fmt.Sprintf("class %s selected by explicit policy order %v", binding.Class,
				classStrings(r.policy.ClassPreference)),
			fmt.Sprintf("egress %s satisfies the requirement %s", binding.Egress,
				fallback(string(egressRequirement), "<none>")),
			DescribeRef(binding.Credential),
			fmt.Sprintf("binding %s revision %d is the admitted revision", binding.FactID, binding.Revision),
			"provider session/state is integration state: Goal identity " +
				bindingIdentity(decision) + " is unchanged by this decision",
		}
		if binding.Managed {
			decision.Reasons = append(decision.Reasons,
				"managed=true is grounded in current accepted responsibility facts at admission time")
		}
		return decision, &selection{binding: binding, adapter: adapter, profile: profile,
			probeFactID: decision.ProbeFactID}, nil
	}
	return decision, nil, fmt.Errorf("%w: no current binding satisfies %v (see exclusions)",
		ErrNoEligibleProvider, capabilityStrings(required))
}

// Explain returns the decision for a request *without* invoking anything: it is the auditable answer to "which
// provider would serve this turn, and why not the others".
func (r *Router) Explain(ctx context.Context, request RouteRequest) (RouteDecision, error) {
	decision, _, err := r.selectBinding(ctx, request)
	return decision, err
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
		binding, err := r.readCurrent(ctx, pinned)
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

// Prepare resolves everything one turn needs from the *immutable* selection: the decision, the binding, the
// adapter, the bounded client and the credential. Any failure is fail-closed and nothing is sent.
type PreparedTurn struct {
	Decision   RouteDecision
	Binding    ProviderBinding
	Adapter    Adapter
	Client     *http.Client
	Credential Secret
}

// Prepare implements selection plus preparation without invoking the provider.
//
// The request is built entirely from the binding revision that admission checked (its egress guard, allowlist,
// adapter and credential reference), and the current projection is then re-checked: when the revision changed
// between admission and dispatch, the request is refused with ErrBindingChanged instead of executing a
// revision that no gate approved (R1-P0-4).
func (r *Router) Prepare(ctx context.Context, request RouteRequest) (PreparedTurn, error) {
	decision, selected, err := r.selectBinding(ctx, request)
	if err != nil || selected == nil {
		return PreparedTurn{Decision: decision}, err
	}
	if r.beforeConfirm != nil {
		if err := r.beforeConfirm(ctx); err != nil {
			return PreparedTurn{Decision: decision}, err
		}
	}
	if err := r.confirmUnchanged(ctx, selected); err != nil {
		return PreparedTurn{Decision: decision}, err
	}
	client, err := NewBoundedClientWithTransport(selected.binding, RequestTimeout(selected.binding),
		r.baseTransport, r.dialPolicy)
	if err != nil {
		return PreparedTurn{Decision: decision}, err
	}
	credential, err := r.credentials.Resolve(ctx, selected.binding)
	if err != nil {
		return PreparedTurn{Decision: decision}, err
	}
	return PreparedTurn{Decision: decision, Binding: selected.binding, Adapter: selected.adapter,
		Client: client, Credential: credential}, nil
}

// confirmUnchanged fails closed when the admitted revision is no longer the current one. Every security
// relevant field is compared, so a concurrent replacement cannot be executed silently even if a fact id were
// reused.
func (r *Router) confirmUnchanged(ctx context.Context, selected *selection) error {
	current, err := r.readCurrent(ctx, selected.binding.ProviderID)
	if err != nil {
		return fmt.Errorf("%w: %s: the admitted binding can no longer be read: %v", ErrBindingChanged,
			selected.binding.ProviderID, err)
	}
	admitted := selected.binding
	if current.FactID != admitted.FactID || current.Revision != admitted.Revision {
		return fmt.Errorf("%w: provider %s was admitted at %s revision %d but is now %s revision %d",
			ErrBindingChanged, admitted.ProviderID, admitted.FactID, admitted.Revision, current.FactID,
			current.Revision)
	}
	if current.AdapterID != admitted.AdapterID || current.Transport != admitted.Transport ||
		current.Class != admitted.Class || current.Egress != admitted.Egress ||
		current.RequestBaseURL() != admitted.RequestBaseURL() ||
		current.Credential != admitted.Credential || current.AllowedHosts == nil {
		return fmt.Errorf("%w: provider %s changed adapter/transport/class/egress/endpoint/credential after "+
			"admission", ErrBindingChanged, admitted.ProviderID)
	}
	if current.State != BindingCurrent {
		return fmt.Errorf("%w: provider %s is no longer current (%s)", ErrBindingChanged, admitted.ProviderID,
			current.State)
	}
	return nil
}

func attestationNames(attestations []CapabilityAttestation) []string {
	seen := map[string]bool{}
	var out []string
	for _, attestation := range attestations {
		if seen[attestation.ObservedBy] {
			continue
		}
		seen[attestation.ObservedBy] = true
		out = append(out, attestation.ObservedBy)
	}
	sort.Strings(out)
	return out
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

// ProbeProvider performs a real bounded capability probe and records the result durably.
//
// Availability/identity and capability verification are written through the internal observation path, bound
// to the exact binding fact id, revision, adapter and endpoint host that were probed. Capability verification
// can only come from this path: it is produced by a real invoked observation whose assertions held
// (R1-P0-2, R1-P0-3, R1-P1-5). Capability and availability are recorded as observations, never as ownership.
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
	client, err := NewBoundedClientWithTransport(binding, RequestTimeout(binding), r.baseTransport,
		r.dialPolicy)
	if err != nil {
		return ProbeResult{}, err
	}
	base := ProbeResult{ProviderID: providerID, AdapterID: adapter.ID(),
		BindingFactID: binding.FactID, BindingRevision: binding.Revision,
		EndpointHost:  hostOf(binding.RequestBaseURL()),
		ObservationID: uniqueFactID("provider:observation:" + providerID)}
	credential, err := r.credentials.Resolve(ctx, binding)
	if err != nil {
		// a missing credential is recorded as a credential failure observation: nothing was sent
		base.Availability = AvailabilityUnknown
		base.FailureClass = ProbeCredential
		base.Detail = Redact(err.Error(), credential)
		return r.registry.RecordProbe(ctx, base)
	}
	observation, err := adapter.Probe(ctx, binding, credential, client)
	if err != nil {
		observation = ProbeObservation{Availability: AvailabilityUnreachable,
			FailureClass: classifyProbeFailure(err), Detail: Redact(err.Error(), credential),
			Facts: TransportFacts{ProviderID: providerID, AdapterID: adapter.ID(), Egress: binding.Egress}}
	}
	probe := base
	probe.Availability = observation.Availability
	probe.VerifiedCapabilities = append([]Capability{}, observation.Verified...)
	probe.Attestations = append([]CapabilityAttestation{}, observation.Attestations...)
	probe.StatusCode = observation.StatusCode
	probe.FailureClass = observation.FailureClass
	probe.LatencyMillis = observation.Facts.LatencyMillis
	probe.Detail = Redact(observation.Detail, credential)
	return r.registry.recordObservation(ctx, probe)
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
