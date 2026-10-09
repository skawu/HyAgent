// Package provider implements the P0A-06 Provider Capability Router and Runtime Binding (Issue #89,
// TP-04 / TP-25).
//
// Selection is by *declared and verified capability plus explicit policy* — never by brand, process location,
// endpoint locality or mere liveness (technology-selection-v3.md §11, §10). A binding records who owns the
// service, runtime, lifecycle and resources behind an endpoint as explicit facts: `localhost`,
// `called_by_HyAgent`, `connects_to` and `integrated_with` are relations, never ownership
// (TPR-MODEL-005, responsible-boundary discipline). UNKNOWN stays UNKNOWN, and a conflicting ownership claim
// is never resolved by guessing locality.
//
// Durable binding facts reuse the accepted Factstore V11 generic-fact / current-projection semantics:
// SchemaVersion stays 11 and no migration is introduced.
package provider

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Errors. Every routing decision that cannot be justified fails closed with one of these.
var (
	// ErrInvalidBinding is a binding that cannot be accepted (invalid identity, missing provenance, an
	// ownership claim grounded in endpoint location, a secret-like value, ...).
	ErrInvalidBinding = errors.New("provider: invalid provider binding")
	// ErrBindingNotFound is a reference to a binding that does not exist in the current projection.
	ErrBindingNotFound = errors.New("provider: provider binding not found")
	// ErrNoEligibleProvider is returned when no current binding satisfies the request. It is not retryable:
	// nothing may be called.
	ErrNoEligibleProvider = errors.New("provider: no eligible provider binding")
	// ErrEgressDenied is a binding/endpoint that violates the declared data-egress boundary.
	ErrEgressDenied = errors.New("provider: data egress denied")
	// ErrCredentialBoundary is a missing, unusable or misdeclared credential reference.
	ErrCredentialBoundary = errors.New("provider: credential boundary violation")
	// ErrCapabilityUnsupported is a capability the binding does not (verifiably) provide.
	ErrCapabilityUnsupported = errors.New("provider: capability not verified for this provider")
	// ErrBindingStale is a superseded or non-current binding that must not be reused silently.
	ErrBindingStale = errors.New("provider: binding is not current")
	// ErrTransportRetryable is a transient provider/transport failure. The agent loop classifies it as
	// retryable; it is never authority to replay an external action (#88 §12/§24).
	ErrTransportRetryable = errors.New("provider: transient transport failure")
	// ErrProviderContractViolation is a provider response that violates the turn contract (unknown tool,
	// malformed payload). It is not retryable: repeating it cannot help.
	ErrProviderContractViolation = errors.New("provider: provider response violated the turn contract")
	// ErrBindingChanged means the current binding is no longer the exact revision that passed admission. The
	// request is refused rather than dispatched against an unchecked revision (R1-P0-4).
	ErrBindingChanged = errors.New("provider: the binding changed between admission and dispatch")
	// ErrObservationNotTrusted means a capability verification was not produced by a real bounded observation
	// for this binding revision (R1-P0-2).
	ErrObservationNotTrusted = errors.New("provider: capability is not backed by a trusted observation")
	// ErrManagedGroundingMissing means a management claim is not grounded in current accepted responsibility
	// facts (R1-P0-1).
	ErrManagedGroundingMissing = errors.New("provider: management claim is not grounded in accepted responsibility")
)

// Class is the provider class dimension of TP-04/TP-25. The class carries no capability or ownership
// meaning by itself: two bindings of different classes can serve the same capability, and the same class can
// have different owners.
type Class string

const (
	// ClassCloudAPI is a vendor-operated public API.
	ClassCloudAPI Class = "CLOUD_API"
	// ClassEnterpriseGateway is an organization-operated gateway (for example an internal LLM proxy).
	ClassEnterpriseGateway Class = "ENTERPRISE_GATEWAY"
	// ClassLocalEndpoint is a loopback or private-network endpoint, typically a locally running runtime.
	ClassLocalEndpoint Class = "LOCAL_PRIVATE_ENDPOINT"
)

// Classes lists the accepted classes (deterministic order).
func Classes() []Class {
	return []Class{ClassCloudAPI, ClassEnterpriseGateway, ClassLocalEndpoint}
}

func (c Class) valid() bool {
	for _, known := range Classes() {
		if c == known {
			return true
		}
	}
	return false
}

// Capability is a capability identity. Capabilities, not brands, are what a route is computed from
// (technology-selection-v3.md §11: "内部 contract 按能力建模，不按厂商品牌硬编码角色").
type Capability string

const (
	// CapabilityTurnToolProposal is the ability to answer a turn with tool proposals.
	CapabilityTurnToolProposal Capability = "TURN_TOOL_PROPOSAL"
	// CapabilityTurnFinalSummary is the ability to answer a turn that closes the work (a final turn).
	CapabilityTurnFinalSummary Capability = "TURN_FINAL_SUMMARY"
	// CapabilityStructuredJSON is the ability to answer with a structured JSON object.
	CapabilityStructuredJSON Capability = "STRUCTURED_JSON_OUTPUT"
	// CapabilityStreaming is the ability to stream partial output. No adapter in this slice requires it; it is
	// modelled so a policy can demand it and fail closed when nothing verifies it.
	CapabilityStreaming Capability = "STREAMING"
	// CapabilityLongContext is the ability to accept a large context window.
	CapabilityLongContext Capability = "LONG_CONTEXT"
)

// Capabilities lists the accepted capability identities (deterministic order).
func Capabilities() []Capability {
	return []Capability{CapabilityTurnToolProposal, CapabilityTurnFinalSummary,
		CapabilityStructuredJSON, CapabilityStreaming, CapabilityLongContext}
}

func (c Capability) valid() bool {
	for _, known := range Capabilities() {
		if c == known {
			return true
		}
	}
	return false
}

// CapabilityProfile separates what an operator *declares* from what was *verified* by a real invocation. A
// route may only rely on verified capabilities: declaration and liveness are not proof
// (technology-validation-plan-v3.md TP-04).
type CapabilityProfile struct {
	Declared []Capability `json:"declared,omitempty"`
	Verified []Capability `json:"verified,omitempty"`
	// Model is the model/service identity the binding serves, when the transport has one. It is descriptive.
	Model string `json:"model,omitempty"`
	// MaxContextTokens is the declared context window; 0 means unstated (never assumed).
	MaxContextTokens int `json:"max_context_tokens,omitempty"`
}

// Has reports whether a capability is in the declared profile.
func (p CapabilityProfile) Has(c Capability) bool { return containsCapability(p.Declared, c) }

// Verifies reports whether a capability was demonstrated by a real probe.
func (p CapabilityProfile) Verifies(c Capability) bool { return containsCapability(p.Verified, c) }

func containsCapability(list []Capability, want Capability) bool {
	for _, c := range list {
		if c == want {
			return true
		}
	}
	return false
}

func normalizeCapabilities(in []Capability) []Capability {
	seen := map[Capability]bool{}
	var out []Capability
	for _, c := range in {
		if seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// OwnerDimension is the responsibility dimension a binding records for the thing behind its endpoint.
// It mirrors the #93 dimensions that matter for a provider boundary.
type OwnerDimension string

const (
	// OwnerService: who is responsible for the service identity the endpoint speaks to.
	OwnerService OwnerDimension = "SERVICE"
	// OwnerRuntime: who is responsible for the running process/service instance.
	OwnerRuntime OwnerDimension = "RUNTIME"
	// OwnerLifecycle: who may start/stop/upgrade it.
	OwnerLifecycle OwnerDimension = "LIFECYCLE"
	// OwnerResource: who is responsible for the CPU/memory/disk/GPU it consumes.
	OwnerResource OwnerDimension = "RESOURCE"
	// OwnerPackaging: who is responsible for installing/bundling/updating it.
	OwnerPackaging OwnerDimension = "PACKAGING"
	// OwnerData: who is responsible for the data it retains.
	OwnerData OwnerDimension = "DATA"
	// OwnerAuthority: who has the authority to mutate/reconfigure it.
	OwnerAuthority OwnerDimension = "AUTHORITY"
)

// OwnerDimensions lists the accepted dimensions (deterministic order). It is deliberately the same
// vocabulary as the accepted #93 responsibility dimensions.
func OwnerDimensions() []OwnerDimension {
	return []OwnerDimension{OwnerService, OwnerRuntime, OwnerLifecycle, OwnerResource,
		OwnerPackaging, OwnerData, OwnerAuthority}
}

func (d OwnerDimension) valid() bool {
	for _, known := range OwnerDimensions() {
		if d == known {
			return true
		}
	}
	return false
}

// OwnerParty is who the responsibility belongs to.
type OwnerParty string

const (
	// PartyHyAgent is the HyAgent product/runtime itself.
	PartyHyAgent OwnerParty = "HYAGENT"
	// PartyUser is the human user of the workspace.
	PartyUser OwnerParty = "USER"
	// PartyExternal is a third party (a vendor, a cloud provider, an external operations team).
	PartyExternal OwnerParty = "EXTERNAL"
	// PartyEnterprise is the organization operating an enterprise gateway.
	PartyEnterprise OwnerParty = "ENTERPRISE"
)

func (p OwnerParty) valid() bool {
	switch p {
	case PartyHyAgent, PartyUser, PartyExternal, PartyEnterprise:
		return true
	}
	return false
}

// OwnerState is the truthfulness state of one dimension. UNKNOWN is a legal, first-class state.
type OwnerState string

const (
	// OwnerKnown is backed by an accepted basis.
	OwnerKnown OwnerState = "KNOWN"
	// OwnerUnknown means there is not enough accepted evidence. It is not an error and not a gap to fill.
	OwnerUnknown OwnerState = "UNKNOWN"
	// OwnerConflict means current claims contradict each other; it is never resolved by preference.
	OwnerConflict OwnerState = "CONFLICT"
)

// OwnerBasis is the authority a responsibility statement rests on. The list is closed on purpose:
// endpoint locality is modelled only as a *prohibited* basis so that using it is a mechanical validation
// failure rather than a policy convention.
type OwnerBasis string

const (
	// BasisProductAuthority: an accepted product/architecture decision (for example technology-selection-v3.md
	// §10 for external model runtimes).
	BasisProductAuthority OwnerBasis = "PRODUCT_AUTHORITY"
	// BasisResponsibilityFact: a current #93 responsibility claim/evidence identity.
	BasisResponsibilityFact OwnerBasis = "RESPONSIBILITY_FACT"
	// BasisManagedResourceContract: an explicit managed-resource contract that names the dimensions it covers.
	BasisManagedResourceContract OwnerBasis = "MANAGED_RESOURCE_CONTRACT"
	// BasisHumanDecision: an accepted human decision.
	BasisHumanDecision OwnerBasis = "HUMAN_DECISION"
	// BasisEndpointLocation is PROHIBITED as an ownership basis. It exists so that declaring it is rejected
	// deterministically instead of being silently accepted.
	BasisEndpointLocation OwnerBasis = "ENDPOINT_LOCATION"
	// BasisRelation is PROHIBITED: calling/connecting to a service never transfers ownership.
	BasisRelation OwnerBasis = "RELATIONSHIP"
	// BasisDeclaration is a declaration with no independent grounding. It may only carry UNKNOWN state.
	BasisDeclaration OwnerBasis = "DECLARATION"
)

func (b OwnerBasis) prohibited() bool {
	return b == BasisEndpointLocation || b == BasisRelation
}

// OwnerFact is one explicit responsibility statement about the thing behind an endpoint.
type OwnerFact struct {
	Dimension OwnerDimension `json:"dimension"`
	State     OwnerState     `json:"state"`
	Party     OwnerParty     `json:"party,omitempty"`
	Basis     OwnerBasis     `json:"basis"`
	// Source is the provenance of the statement: an accepted document section, an #93 claim id, an evidence
	// id or a contract id. It is mandatory: an unsourced ownership statement is invalid.
	Source string `json:"source"`
	// ManagedResourceContractID names the contract that grounds the statement when Basis is
	// MANAGED_RESOURCE_CONTRACT.
	ManagedResourceContractID string `json:"managed_resource_contract_id,omitempty"`
}

// EgressBoundary classifies how far request data may travel.
type EgressBoundary string

const (
	// EgressLocalOnly: data must not leave the machine/private boundary.
	EgressLocalOnly EgressBoundary = "LOCAL_ONLY"
	// EgressEnterpriseNetwork: data may travel inside the operating organization's network.
	EgressEnterpriseNetwork EgressBoundary = "ENTERPRISE_NETWORK"
	// EgressPublicInternet: data may travel to a third party over the public internet.
	EgressPublicInternet EgressBoundary = "PUBLIC_INTERNET"
)

func (e EgressBoundary) valid() bool {
	switch e {
	case EgressLocalOnly, EgressEnterpriseNetwork, EgressPublicInternet:
		return true
	}
	return false
}

// rank orders boundaries from most restrictive to least restrictive.
func (e EgressBoundary) rank() int {
	switch e {
	case EgressLocalOnly:
		return 0
	case EgressEnterpriseNetwork:
		return 1
	case EgressPublicInternet:
		return 2
	}
	return -1
}

// TransportKind is the adapter transport a binding uses. It is a property of the integration, not of the
// owner: the same owner can be reached by different transports.
type TransportKind string

const (
	// TransportOpenAISDK uses the official OpenAI Go SDK (technology-selection-v3.md §11).
	TransportOpenAISDK TransportKind = "HTTP_OPENAI_OFFICIAL_SDK"
	// TransportOpenAICompatible uses the separately owned OpenAI-compatible bounded HTTP adapter with explicit
	// capability negotiation (technology-selection-v3.md §11).
	TransportOpenAICompatible TransportKind = "HTTP_OPENAI_COMPATIBLE"
)

func (t TransportKind) valid() bool {
	return t == TransportOpenAISDK || t == TransportOpenAICompatible
}

// CredentialKind is where a credential reference points. A binding stores a *reference*, never a secret.
type CredentialKind string

const (
	// CredentialNone: the endpoint needs no credential (for example a local runtime).
	CredentialNone CredentialKind = "NONE"
	// CredentialEnv: the credential is read from a process environment variable at call time.
	CredentialEnv CredentialKind = "ENVIRONMENT_VARIABLE"
	// CredentialFile: the credential is read from a file path at call time.
	CredentialFile CredentialKind = "FILE_REFERENCE"
)

func (k CredentialKind) valid() bool {
	switch k {
	case CredentialNone, CredentialEnv, CredentialFile:
		return true
	}
	return false
}

// CredentialRef is the durable credential boundary: kind + name/source id only. No value may ever be stored
// in a binding, a fact, a Result, Evidence, a log or a diagnostic (packet §1, TP-04 case 7).
type CredentialRef struct {
	Kind CredentialKind `json:"kind"`
	// Name is the environment variable name or the file reference path, never the secret value.
	Name string `json:"name,omitempty"`
	// SourceID identifies the approved credential source that owns the value (for example the OS keyring
	// profile name). It is a reference, not a secret.
	SourceID string `json:"source_id,omitempty"`
}

// Provenance records where a binding came from, so a current binding is auditable.
type Provenance struct {
	// SourceDocument is the authority/configuration artifact the binding was derived from.
	SourceDocument string `json:"source_document"`
	// Authority is the accepted artifact the binding's ownership statements rest on.
	Authority string `json:"authority"`
	// RecordedBy records the principal that registered the binding.
	RecordedBy string `json:"recorded_by,omitempty"`
	// RecordedAt is when the binding revision was recorded.
	RecordedAt time.Time `json:"recorded_at"`
	// ConfigDigest is a digest of the non-secret configuration the binding was built from.
	ConfigDigest string `json:"config_digest,omitempty"`
}

// Availability is the last observed reachability. Availability is an operational signal only: it never
// changes capability or ownership.
type Availability string

const (
	// AvailabilityUnknown means nothing has been observed yet (legal, not an error).
	AvailabilityUnknown Availability = "UNKNOWN"
	// AvailabilityReachable means the last bounded probe completed.
	AvailabilityReachable Availability = "REACHABLE"
	// AvailabilityUnreachable means the last bounded probe failed.
	AvailabilityUnreachable Availability = "UNREACHABLE"
)

// ProviderBinding is the durable integration identity of one provider endpoint. ProviderID is the identity;
// the endpoint is only a locator (packet §2 of the #88 contract: URL / host:port is never an identity).
type ProviderBinding struct {
	ProviderID  string `json:"provider_id"`
	Class       Class  `json:"class"`
	AdapterID   string `json:"adapter_id"`
	DisplayName string `json:"display_name,omitempty"`
	// ServiceIdentity names the service/model family the endpoint speaks to (descriptive).
	ServiceIdentity string `json:"service_identity,omitempty"`
	// Endpoint is the locator. It never grants ownership, capabilities or authority.
	Endpoint string `json:"endpoint"`
	// BaseURL is the request base the transport uses (may equal Endpoint). Stored separately so a binding can
	// describe an endpoint and use a normalized request root without weakening allowlisting.
	BaseURL   string        `json:"base_url,omitempty"`
	Transport TransportKind `json:"transport"`
	// Egress declares the data-egress boundary of this binding.
	Egress EgressBoundary `json:"egress"`
	// AllowedHosts is the closed host allowlist of the binding. A request may only go to these hosts
	// (packet §1: no network calls outside the explicitly configured provider boundary).
	AllowedHosts []string `json:"allowed_hosts,omitempty"`
	// AllowInsecure permits plain http. It is only accepted for LOCAL_ONLY / ENTERPRISE_NETWORK boundaries.
	AllowInsecure bool              `json:"allow_insecure,omitempty"`
	Credential    CredentialRef     `json:"credential"`
	Capabilities  CapabilityProfile `json:"capabilities"`
	// Owners records the responsibility statements for the thing behind the endpoint.
	Owners []OwnerFact `json:"owners,omitempty"`
	// Managed states whether HyAgent itself manages this runtime. It may only be true when an explicit managed
	// resource contract or a current HyAgent responsibility fact grounds it; locality never sets it.
	Managed                   bool   `json:"managed"`
	ManagedResourceContractID string `json:"managed_resource_contract_id,omitempty"`
	// ResponsibilityResourceID links the binding to an #93 resource identity when one is registered.
	ResponsibilityResourceID string `json:"responsibility_resource_id,omitempty"`
	// Timeout bounds one turn request for this binding. 0 means the adapter default.
	Timeout time.Duration `json:"timeout,omitempty"`
	// FallbackProviderIDs lists providers that may serve this binding's capability when the transport fails.
	// It is explicit: no auto-discovery, no implicit failover.
	FallbackProviderIDs []string   `json:"fallback_provider_ids,omitempty"`
	Provenance          Provenance `json:"provenance"`
	// Revision increments on each accepted change; SupersededBy/State make the current projection explicit.
	Revision     int64        `json:"revision"`
	State        BindingState `json:"state"`
	SupersededBy string       `json:"superseded_by,omitempty"`
	RecordedAt   time.Time    `json:"recorded_at"`
	FactID       string       `json:"-"`
}

// BindingState is the currentness of a binding revision.
type BindingState string

const (
	// BindingCurrent is the projection a router may use.
	BindingCurrent BindingState = "CURRENT"
	// BindingSuperseded is history: it must never be reused silently.
	BindingSuperseded BindingState = "SUPERSEDED"
)

// Current reports whether the binding may serve traffic.
func (b ProviderBinding) Current() bool { return b.State == BindingCurrent }

// OwnerFor returns the statement for one dimension and whether one is recorded.
func (b ProviderBinding) OwnerFor(d OwnerDimension) (OwnerFact, bool) {
	for _, fact := range b.Owners {
		if fact.Dimension == d {
			return fact, true
		}
	}
	return OwnerFact{}, false
}

// RequestBaseURL is the URL the transport must use.
func (b ProviderBinding) RequestBaseURL() string {
	if strings.TrimSpace(b.BaseURL) != "" {
		return strings.TrimSpace(b.BaseURL)
	}
	return strings.TrimSpace(b.Endpoint)
}

// Validate performs the deterministic, fail-closed validation of one binding. It never invents authority and
// never fills an UNKNOWN with a plausible owner.
func (b ProviderBinding) Validate() error {
	if strings.TrimSpace(b.ProviderID) == "" {
		return fmt.Errorf("%w: provider id is required (endpoint location is not an identity)", ErrInvalidBinding)
	}
	if strings.Contains(b.ProviderID, "://") || strings.Contains(b.ProviderID, "/") {
		return fmt.Errorf("%w: provider id %q must not be a URL or a path", ErrInvalidBinding, b.ProviderID)
	}
	if !b.Class.valid() {
		return fmt.Errorf("%w: unknown provider class %q", ErrInvalidBinding, b.Class)
	}
	if strings.TrimSpace(b.AdapterID) == "" {
		return fmt.Errorf("%w: adapter id is required", ErrInvalidBinding)
	}
	if !b.Transport.valid() {
		return fmt.Errorf("%w: unknown transport %q", ErrInvalidBinding, b.Transport)
	}
	if !b.Egress.valid() {
		return fmt.Errorf("%w: unknown egress boundary %q", ErrInvalidBinding, b.Egress)
	}
	if err := validateEndpoint(b); err != nil {
		return err
	}
	if !b.Credential.Kind.valid() {
		return fmt.Errorf("%w: unknown credential kind %q", ErrInvalidBinding, b.Credential.Kind)
	}
	if b.Credential.Kind == CredentialNone && strings.TrimSpace(b.Credential.Name) != "" {
		return fmt.Errorf("%w: a NONE credential must not name a source", ErrInvalidBinding)
	}
	if b.Credential.Kind != CredentialNone && strings.TrimSpace(b.Credential.Name) == "" {
		return fmt.Errorf("%w: credential kind %s requires a reference name", ErrInvalidBinding, b.Credential.Kind)
	}
	if looksLikeSecret(b.Credential.Name) || looksLikeSecret(b.Credential.SourceID) {
		return fmt.Errorf("%w: credential reference fields must not contain a secret value", ErrInvalidBinding)
	}
	if b.Egress == EgressLocalOnly && b.Class == ClassCloudAPI {
		return fmt.Errorf("%w: a cloud API binding cannot declare LOCAL_ONLY egress", ErrInvalidBinding)
	}
	for _, capability := range append(append([]Capability{}, b.Capabilities.Declared...),
		b.Capabilities.Verified...) {
		if !capability.valid() {
			return fmt.Errorf("%w: unknown capability %q", ErrInvalidBinding, capability)
		}
	}
	for _, verified := range b.Capabilities.Verified {
		if !b.Capabilities.Has(verified) {
			return fmt.Errorf("%w: capability %s is verified but not declared", ErrInvalidBinding, verified)
		}
	}
	if strings.TrimSpace(b.Provenance.SourceDocument) == "" || strings.TrimSpace(b.Provenance.Authority) == "" {
		return fmt.Errorf("%w: a binding needs provenance (source document and authority)", ErrInvalidBinding)
	}
	if err := b.validateOwners(); err != nil {
		return err
	}
	if b.Managed {
		if b.Class == ClassCloudAPI {
			return fmt.Errorf(
				"%w: a cloud API cannot be HyAgent-managed; the vendor runtime stays external",
				ErrInvalidBinding)
		}
		if strings.TrimSpace(b.ManagedResourceContractID) == "" &&
			strings.TrimSpace(b.ResponsibilityResourceID) == "" {
			return fmt.Errorf(
				"%w: managed=true needs an explicit managed resource contract id or a responsibility resource "+
					"identity; locality or being called by HyAgent never establishes management",
				ErrInvalidBinding)
		}
		if !b.declaresManagedLifecycle() {
			return fmt.Errorf(
				"%w: managed=true needs a LIFECYCLE owner statement whose party is HYAGENT with a "+
					"MANAGED_RESOURCE_CONTRACT basis", ErrInvalidBinding)
		}
	}
	if !b.Managed && b.declaresHyAgentLifecycle() {
		return fmt.Errorf(
			"%w: a LIFECYCLE owner of HYAGENT requires managed=true with explicit grounding",
			ErrInvalidBinding)
	}
	return nil
}

// declaresManagedLifecycle reports an explicit, grounded HyAgent lifecycle statement.
func (b ProviderBinding) declaresManagedLifecycle() bool {
	fact, ok := b.OwnerFor(OwnerLifecycle)
	if !ok || fact.State != OwnerKnown || fact.Party != PartyHyAgent {
		return false
	}
	return fact.Basis == BasisManagedResourceContract || fact.Basis == BasisResponsibilityFact
}

// declaresHyAgentLifecycle reports any HyAgent lifecycle ownership statement, grounded or not.
func (b ProviderBinding) declaresHyAgentLifecycle() bool {
	fact, ok := b.OwnerFor(OwnerLifecycle)
	return ok && fact.State == OwnerKnown && fact.Party == PartyHyAgent
}

func (b ProviderBinding) validateOwners() error {
	seen := map[OwnerDimension]bool{}
	for _, fact := range b.Owners {
		if !fact.Dimension.valid() {
			return fmt.Errorf("%w: unknown owner dimension %q", ErrInvalidBinding, fact.Dimension)
		}
		if seen[fact.Dimension] {
			return fmt.Errorf("%w: dimension %s is declared twice; conflicts must be recorded as CONFLICT",
				ErrInvalidBinding, fact.Dimension)
		}
		seen[fact.Dimension] = true
		switch fact.State {
		case OwnerKnown, OwnerUnknown, OwnerConflict:
		default:
			return fmt.Errorf("%w: unknown owner state %q for %s", ErrInvalidBinding, fact.State, fact.Dimension)
		}
		if fact.State == OwnerKnown {
			if !fact.Party.valid() {
				return fmt.Errorf("%w: a KNOWN %s statement needs a valid party", ErrInvalidBinding,
					fact.Dimension)
			}
			if strings.TrimSpace(fact.Source) == "" {
				return fmt.Errorf("%w: a KNOWN %s statement needs a source", ErrInvalidBinding, fact.Dimension)
			}
		}
		if fact.State == OwnerUnknown && fact.Party != "" {
			return fmt.Errorf("%w: an UNKNOWN %s statement must not carry a party (no guessing)",
				ErrInvalidBinding, fact.Dimension)
		}
		if fact.State == OwnerConflict && fact.Party != "" {
			return fmt.Errorf("%w: a CONFLICT %s statement must not pick a party", ErrInvalidBinding,
				fact.Dimension)
		}
		if fact.Basis.prohibited() {
			return fmt.Errorf(
				"%w: %s cannot ground ownership of %s: relations and endpoint locality are not responsibility",
				ErrInvalidBinding, fact.Basis, fact.Dimension)
		}
		if fact.Basis == BasisManagedResourceContract &&
			strings.TrimSpace(fact.ManagedResourceContractID) == "" {
			return fmt.Errorf("%w: %s states a managed resource contract basis without a contract id",
				ErrInvalidBinding, fact.Dimension)
		}
	}
	return nil
}

// validateEndpoint enforces the locator rules: http(s) only, allowlisted host, and boundaries consistent with
// the egress declaration.
func validateEndpoint(b ProviderBinding) error {
	raw := b.RequestBaseURL()
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("%w: endpoint or base url is required", ErrInvalidBinding)
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%w: endpoint %q is not a valid URL", ErrInvalidBinding, raw)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return fmt.Errorf("%w: endpoint scheme %q is not supported", ErrInvalidBinding, parsed.Scheme)
	}
	if parsed.Scheme == "http" && !b.AllowInsecure {
		return fmt.Errorf("%w: plain http requires the explicit allow_insecure declaration", ErrInvalidBinding)
	}
	if parsed.Scheme == "http" && b.Egress == EgressPublicInternet {
		return fmt.Errorf("%w: public-internet egress must use https", ErrInvalidBinding)
	}
	if parsed.User != nil {
		return fmt.Errorf("%w: endpoint must not embed credentials in the URL", ErrInvalidBinding)
	}
	if parsed.Host == "" {
		return fmt.Errorf("%w: endpoint %q has no host", ErrInvalidBinding, raw)
	}
	if len(b.AllowedHosts) == 0 {
		return fmt.Errorf("%w: an explicit host allowlist is required", ErrInvalidBinding)
	}
	if !hostAllowed(b.AllowedHosts, parsed.Host) {
		return fmt.Errorf("%w: endpoint host %q is not in the binding allowlist %v", ErrInvalidBinding,
			parsed.Host, b.AllowedHosts)
	}
	if b.Egress == EgressLocalOnly {
		switch zone := DestinationZone(parsed.Hostname()); zone {
		case ZoneLoopbackLiteral, ZonePrivateLiteral, ZoneLocalhostName:
			// a loopback/private *literal* is decided here; the exact localhost name is additionally verified at
			// dial time, because only the actual destination address proves the network zone (R2-P0-1)
		default:
			return fmt.Errorf(
				"%w: LOCAL_ONLY requires a loopback/private IP literal or the exact localhost name, got %q (%s). "+
					"Private hostnames, .local names and DNS-resolved names are UNSUPPORTED for LOCAL_ONLY until "+
					"an accepted safe zoned transport exists; a name that merely looks like a private address is "+
					"never treated as one", ErrInvalidBinding, parsed.Hostname(), zone)
		}
	}
	return nil
}

func hostAllowed(allowed []string, host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	hostname := host
	if idx := strings.LastIndex(host, ":"); idx > 0 && !strings.Contains(host, "]") {
		if _, err := url.Parse("http://" + host); err == nil {
			if h, _, splitErr := strings.Cut(host, ":"); splitErr {
				hostname = h
			}
		}
	}
	for _, candidate := range allowed {
		candidate = strings.ToLower(strings.TrimSpace(candidate))
		if candidate == host || candidate == hostname {
			return true
		}
	}
	return false
}

// Zone identifies how (and whether) one destination host can be established as being inside the local
// network zone. It is the single shared vocabulary of LOCAL_ONLY validation and of the transport's dial-time
// check, so a declaration and an actual connection can never disagree (R2-P0-1).
type Zone string

const (
	// ZoneLoopbackLiteral is a parsed loopback address literal (127.0.0.0/8, ::1).
	ZoneLoopbackLiteral Zone = "LOOPBACK_LITERAL"
	// ZonePrivateLiteral is a parsed private address literal (RFC1918, IPv6 ULA). A 4-in-6 form is unmapped
	// before classification, so ::ffff:127.0.0.1 is loopback and ::ffff:8.8.8.8 is public.
	ZonePrivateLiteral Zone = "PRIVATE_LITERAL"
	// ZoneLocalhostName is the exact localhost name (or *.localhost). It is not proof by itself: only the
	// resolved destination address decides the zone, so it is verified at dial time.
	ZoneLocalhostName Zone = "LOCALHOST_NAME_REQUIRES_DIAL_VERIFICATION"
	// ZonePublicLiteral is a parsed address literal that is neither loopback nor private.
	ZonePublicLiteral Zone = "PUBLIC_LITERAL"
	// ZoneUnsupported is a name or an address form whose locality cannot be established (any other hostname,
	// .local names, unspecified, link-local, multicast, malformed or partial literals).
	ZoneUnsupported Zone = "UNSUPPORTED"
)

// ParseAddressLiteral parses a *complete* IPv4/IPv6 address literal. It never accepts a prefix, a partial
// address, an octal or a hexadecimal form: netip is strict, so "10.evil.example", "127.1", "127" and
// "0177.0.0.1" are all rejected instead of being read as prefixes (R2-P0-1).
func ParseAddressLiteral(host string) (netip.Addr, bool) {
	candidate := strings.TrimSpace(host)
	if candidate == "" {
		return netip.Addr{}, false
	}
	// a bracketed IPv6 literal may carry a zone suffix; the zone is not part of the address class
	if strings.HasPrefix(candidate, "[") {
		if end := strings.Index(candidate, "]"); end > 0 {
			candidate = candidate[1:end]
		}
	}
	if idx := strings.LastIndex(candidate, "%"); idx > 0 {
		candidate = candidate[:idx]
	}
	addr, err := netip.ParseAddr(candidate)
	if err != nil {
		return netip.Addr{}, false
	}
	// 4-in-6 literals are classified by their IPv4 meaning
	return addr.Unmap(), true
}

// AddressZone classifies one parsed address. Only loopback and private addresses are inside the local zone;
// unspecified, link-local and multicast addresses are not treated as local because they cannot establish a
// bounded local destination.
func AddressZone(addr netip.Addr) Zone {
	addr = addr.Unmap()
	switch {
	case !addr.IsValid():
		return ZoneUnsupported
	case addr.IsUnspecified(), addr.IsMulticast(), addr.IsLinkLocalUnicast():
		return ZoneUnsupported
	case addr.IsLoopback():
		return ZoneLoopbackLiteral
	case addr.IsPrivate():
		return ZonePrivateLiteral
	default:
		return ZonePublicLiteral
	}
}

// DestinationZone classifies a host string for LOCAL_ONLY purposes. A literal is parsed, never pattern
// matched; the exact localhost name is accepted only because the dial-time check verifies the address it
// resolves to. Everything else (including .local and any name that merely resembles a private address) is
// UNSUPPORTED, which fails closed.
func DestinationZone(host string) Zone {
	candidate := strings.ToLower(strings.TrimSpace(host))
	if candidate == "" {
		return ZoneUnsupported
	}
	if addr, ok := ParseAddressLiteral(candidate); ok {
		return AddressZone(addr)
	}
	name := strings.TrimSuffix(candidate, ".")
	if name == "localhost" || strings.HasSuffix(name, ".localhost") {
		return ZoneLocalhostName
	}
	return ZoneUnsupported
}

// LocalZoneAllowed reports whether a zone may be used for LOCAL_ONLY egress.
func LocalZoneAllowed(zone Zone) bool {
	switch zone {
	case ZoneLoopbackLiteral, ZonePrivateLiteral, ZoneLocalhostName:
		return true
	default:
		return false
	}
}

// secretShapePrefixes are the well-known credential shapes the guard rejects.
var secretShapePrefixes = []string{"sk-", "sk_", "api_key=", "apikey=", "authorization:", "bearer",
	"x-api-key:", "password=", "secret=", "token=", "-----begin"}

// looksLikeSecret is a deterministic guard against storing a secret where a reference belongs. It is
// intentionally conservative: it rejects well-known secret shapes wherever they appear in a value, so a probe
// detail, a log line or a proposed argument cannot smuggle a credential into a durable payload.
func looksLikeSecret(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if matchesSecretShape(strings.ToLower(value)) {
		return true
	}
	tokens := strings.FieldsFunc(value, func(r rune) bool {
		switch r {
		case ' ', '\t', '\n', '\r', '"', '\'', ',', ';', '(', ')', '[', ']', '{', '}':
			return true
		}
		return false
	})
	for _, token := range tokens {
		if matchesSecretShape(strings.ToLower(token)) {
			return true
		}
	}
	return false
}

func matchesSecretShape(candidate string) bool {
	for _, prefix := range secretShapePrefixes {
		if strings.HasPrefix(candidate, prefix) {
			return true
		}
	}
	// a long opaque token with no separators is credential-shaped
	if len(candidate) >= 40 && !strings.ContainsAny(candidate, " .:/\\") {
		return true
	}
	return false
}

// Redact replaces every occurrence of a known secret with a fixed marker. It is used for logs, diagnostics
// and any payload that may be persisted.
func Redact(text string, secrets ...Secret) string {
	out := text
	for _, secret := range secrets {
		value := secret.value
		if strings.TrimSpace(value) == "" {
			continue
		}
		out = strings.ReplaceAll(out, value, secretMarker)
	}
	return out
}

// Adapters receive the resolved credential explicitly (see CredentialResolver). A credential is never read
// from an ambient context, so no transport can obtain one by accident.
