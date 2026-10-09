// Package mcpinterop implements P0A-07 MCP interoperability (WBS V2 P0A-07 / TP-06, Issue #90).
//
// It is a *consumer* of the accepted governance runtimes, never a second one:
//
//   - Native Agent Loop (#88 / P0A-06, accepted): an MCP tool is exposed through the accepted
//     agentloop.Tool interface and registered in the accepted agentloop.ToolRegistry, so admission, the
//     UNCERTAIN non-replay fence, the durable Result/Evidence path and Work completion stay owned by the
//     loop. This package never copies Goal Guard, never writes Acceptance and never closes a Work.
//   - Provider Router boundary (#89 / PR #133, accepted): the egress vocabulary (provider.EgressBoundary,
//     provider.Zone, provider.AddressZone, provider.LocalZoneAllowed, provider.ParseAddressLiteral), the
//     credential reference/redaction boundary (provider.CredentialRef / provider.Secret /
//     provider.CredentialResolver) and provider.ReadBounded are reused. The MCP transport enforcement is
//     MCP-specific (see transport.go) and is deliberately at least as strict as the accepted R1/R2/R3
//     provider transport; it is NOT routed through provider.ProviderBinding, because that type describes a
//     *model provider* (TransportOpenAISDK / TransportOpenAICompatible, model capability profile) and an MCP
//     server is not a model provider. Reporting an MCP server through that type would misstate its identity.
//   - Factstore V11 (#87, accepted): schema stays 11, no migration, no new fact kind.
//
// MCP success is never authority:
//
//   - A tool listing, a negotiated protocol version or a successful remote CallTool grants no workspace
//     mutation, no execution permission, no Work completion and no Acceptance.
//   - Only a locally admitted tool, called through the accepted Native Loop path, may reach a mutating MCP
//     tool. An unknown, discovered-only or unadmitted tool produces ZERO remote calls (TP06-04).
//   - MCP `annotations.readOnlyHint` / `destructiveHint` are recorded as a *claim by the remote server* and
//     never become a ToolSpec capability. The local admission record decides read-only vs mutation.
//   - An MCP session/thread identity is never Goal, Work, Execution or Evidence identity (TP06-08).
package mcpinterop

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
)

// TransportKind is how HyAgent reaches one MCP server. It is deliberately distinct from
// provider.TransportKind: an MCP server is not a model provider transport.
type TransportKind string

const (
	// TransportStdio reaches the server through a real child process whose stdin/stdout carry MCP frames.
	TransportStdio TransportKind = "stdio"
	// TransportStreamableHTTP reaches the server through MCP Streamable HTTP.
	TransportStreamableHTTP TransportKind = "streamable_http"
)

func (t TransportKind) valid() bool {
	switch t {
	case TransportStdio, TransportStreamableHTTP:
		return true
	default:
		return false
	}
}

// validEgress and validOwnerDimension repeat the accepted vocabularies locally because the accepted
// provider package keeps its validators unexported. Only explicitly named accepted values pass.
func validEgress(boundary provider.EgressBoundary) bool {
	switch boundary {
	case provider.EgressLocalOnly, provider.EgressEnterpriseNetwork, provider.EgressPublicInternet:
		return true
	default:
		return false
	}
}

func validOwnerDimension(dimension provider.OwnerDimension) bool {
	switch dimension {
	case provider.OwnerService, provider.OwnerRuntime, provider.OwnerLifecycle, provider.OwnerResource,
		provider.OwnerPackaging, provider.OwnerData, provider.OwnerAuthority:
		return true
	default:
		return false
	}
}

// validCredentialKind names the accepted credential kinds explicitly.
func validCredentialKind(kind provider.CredentialKind) bool {
	switch kind {
	case provider.CredentialNone, provider.CredentialEnv, provider.CredentialFile:
		return true
	default:
		return false
	}
}

// ProtocolModel is the negotiation model actually used by a session as reported by the official SDK.
type ProtocolModel string

const (
	// ProtocolStateless is the 2026-07-28 model: no initialize handshake, per-request _meta, and for
	// Streamable HTTP a server that sets StreamableHTTPOptions.Stateless.
	ProtocolStateless ProtocolModel = "STATELESS_2026_07_28"
	// ProtocolLegacy is the initialize/initialized handshake model used for an older-compatible peer.
	ProtocolLegacy ProtocolModel = "LEGACY_STATEFUL"
)

// Provenance records where an MCP binding declaration comes from.
type Provenance struct {
	SourceDocument string `json:"source_document"`
	Authority      string `json:"authority"`
	RecordedAt     time.Time
}

// ServerBinding is the local, explicit declaration of one MCP server. Everything HyAgent claims about the
// server is here; nothing is inferred from the protocol exchange.
type ServerBinding struct {
	// ServerID is the local identity of this binding. It is not the remote server's self-reported name.
	ServerID string
	// Transport selects the transport.
	Transport TransportKind

	// Command is the argv of the stdio server (only for TransportStdio). argv[0] is resolved before start;
	// an unresolvable executable is NOT_FOUND and never becomes a PASS.
	Command []string
	// Endpoint is the Streamable HTTP endpoint (only for TransportStreamableHTTP).
	Endpoint string
	// Egress states where the data may travel. LOCAL_ONLY enforces the accepted zone rules on every dial.
	Egress provider.EgressBoundary
	// AllowedHosts is the host allowlist for HTTP; an empty list allows only the endpoint host itself.
	AllowedHosts []string
	// AllowPlainHTTP permits http:// to a loopback endpoint only, and never for LOCAL_ONLY mutation data.
	AllowPlainHTTP bool
	// Credential is a reference; the value is resolved at call time and never persisted or logged.
	Credential provider.CredentialRef

	// TLSClientConfig carries trust roots/handshake parameters for the MCP endpoint only. A configuration
	// that disables server identity verification is refused (same rule as the accepted provider transport).
	TLSClientConfig *tls.Config

	// MaxEventBytes bounds one transport frame; MaxResponseBytes bounds one decoded tool result.
	MaxEventBytes    int
	MaxResponseBytes int
	// CallTimeout bounds one connect/discovery/call.
	CallTimeout time.Duration

	// DeclaredServerName/Version are what the operator declares; the observed values are reported separately,
	// so a mismatch is visible instead of overwritten.
	DeclaredServerName    string
	DeclaredServerVersion string
	// ExpectProtocol, when set, is the protocol model the operator expects; a mismatch is reported.
	ExpectProtocol ProtocolModel

	// Owners must state every owner dimension explicitly. UNKNOWN is a legal statement, silence is not, and
	// an external MCP server is never attributed to HyAgent without accepted #93 evidence.
	Owners     []provider.OwnerFact
	Provenance Provenance
	Revision   int64
}

// Default bounds. They exist so a remote server cannot exhaust the runtime or the durable evidence store.
const (
	// DefaultMaxEventBytes bounds one MCP transport frame.
	DefaultMaxEventBytes = 1 << 20
	// DefaultMaxResponseBytes bounds one decoded tool result stored as evidence.
	DefaultMaxResponseBytes = 1 << 18
	// DefaultCallTimeout bounds one MCP operation.
	DefaultCallTimeout = 20 * time.Second
	// MaxSchemaBytes bounds a recorded input schema, so a hostile server cannot inflate durable facts.
	MaxSchemaBytes = 1 << 16
)

// Validate fails closed on an ambiguous or unsafe declaration.
func (b ServerBinding) Validate() error {
	if strings.TrimSpace(b.ServerID) == "" {
		return fmt.Errorf("%w: an MCP server binding needs a local server id (an endpoint is not an identity)",
			ErrInvalidBinding)
	}
	if strings.Contains(b.ServerID, "://") || strings.Contains(b.ServerID, "/") {
		return fmt.Errorf("%w: server id %q must not be a URL or a path", ErrInvalidBinding, b.ServerID)
	}
	if !b.Transport.valid() {
		return fmt.Errorf("%w: unknown MCP transport %q", ErrInvalidBinding, b.Transport)
	}
	if !validEgress(b.Egress) {
		return fmt.Errorf("%w: unknown egress boundary %q", ErrInvalidBinding, b.Egress)
	}
	switch b.Transport {
	case TransportStdio:
		if len(b.Command) == 0 || strings.TrimSpace(b.Command[0]) == "" {
			return fmt.Errorf("%w: a stdio MCP binding needs a command", ErrInvalidBinding)
		}
		if b.Endpoint != "" {
			return fmt.Errorf("%w: a stdio MCP binding must not declare an endpoint", ErrInvalidBinding)
		}
		if b.Egress != provider.EgressLocalOnly {
			return fmt.Errorf("%w: a stdio MCP server is a local process; egress must be LOCAL_ONLY",
				ErrInvalidBinding)
		}
	case TransportStreamableHTTP:
		if strings.TrimSpace(b.Endpoint) == "" {
			return fmt.Errorf("%w: a Streamable HTTP MCP binding needs an endpoint", ErrInvalidBinding)
		}
		parsed, err := url.Parse(b.Endpoint)
		if err != nil || parsed.Host == "" {
			return fmt.Errorf("%w: MCP endpoint %q is not a URL", ErrInvalidBinding, b.Endpoint)
		}
		switch parsed.Scheme {
		case "https":
		case "http":
			if !b.AllowPlainHTTP {
				return fmt.Errorf(
					"%w: MCP endpoint %q uses http; plain HTTP must be declared explicitly and is only "+
						"accepted for a loopback endpoint", ErrInvalidBinding, b.Endpoint)
			}
			// PRIVATE != LOOPBACK (R1-P0-3): plain HTTP carries the credential in clear text, so only a
			// genuine loopback endpoint is accepted. An RFC1918/ULA private address is NOT loopback and is
			// refused here, before any transport exists; a `localhost`-style name is accepted at
			// registration and must still resolve exclusively to loopback at every dial.
			if err := requireLoopbackEndpoint(parsed.Hostname()); err != nil {
				return fmt.Errorf("%w (plain HTTP is accepted only for a loopback endpoint; use https for a "+
					"private-network MCP server)", err)
			}
		default:
			return fmt.Errorf("%w: unsupported MCP endpoint scheme %q", ErrInvalidBinding, parsed.Scheme)
		}
		for _, host := range b.AllowedHosts {
			if strings.TrimSpace(host) == "" {
				return fmt.Errorf("%w: an empty MCP allowed host is not a declaration", ErrInvalidBinding)
			}
		}
	}
	if b.TLSClientConfig != nil && b.TLSClientConfig.InsecureSkipVerify {
		return fmt.Errorf(
			"%w: an MCP binding must not disable TLS server identity verification; supply only trust roots or "+
				"handshake parameters", ErrInvalidBinding)
	}
	if b.MaxEventBytes < 0 || b.MaxResponseBytes < 0 {
		return fmt.Errorf("%w: MCP bounds must not be negative", ErrInvalidBinding)
	}
	if !validCredentialKind(b.Credential.Kind) {
		return fmt.Errorf("%w: unknown credential kind %q", ErrInvalidBinding, b.Credential.Kind)
	}
	if b.Credential.Kind == provider.CredentialNone && strings.TrimSpace(b.Credential.Name) != "" {
		return fmt.Errorf("%w: a NONE credential must not name a source", ErrInvalidBinding)
	}
	if b.Credential.Kind != provider.CredentialNone && strings.TrimSpace(b.Credential.Name) == "" {
		return fmt.Errorf("%w: credential kind %s requires a reference name", ErrInvalidBinding,
			b.Credential.Kind)
	}
	if LooksLikeSecret(b.Credential.Name) || LooksLikeSecret(b.Credential.SourceID) {
		return fmt.Errorf("%w: credential reference fields must not contain a secret value", ErrInvalidBinding)
	}
	if strings.TrimSpace(b.Provenance.SourceDocument) == "" || strings.TrimSpace(b.Provenance.Authority) == "" {
		return fmt.Errorf("%w: a binding needs provenance (source document and authority)", ErrInvalidBinding)
	}
	return b.validateOwners()
}

// validateOwners requires an explicit statement for every dimension, and it refuses the one ownership claim
// this module cannot ground. UNKNOWN is legal; silence is not; a self-ascribed HyAgent ownership is refused
// (R1-P0-1): #90 integrates external MCP servers only, and no accepted, independently current #93
// responsibility evidence exists that could ground a HyAgent-owned MCP lifecycle here. Endpoint, cwd, child
// pid or a declaration string are not grounding, so the claim fails closed instead of being recorded.
func (b ServerBinding) validateOwners() error {
	seen := map[provider.OwnerDimension]bool{}
	for _, fact := range b.Owners {
		if !validOwnerDimension(fact.Dimension) {
			return fmt.Errorf("%w: unknown owner dimension %q", ErrInvalidBinding, fact.Dimension)
		}
		if seen[fact.Dimension] {
			return fmt.Errorf("%w: MCP owner dimension %s is declared twice", ErrInvalidBinding, fact.Dimension)
		}
		seen[fact.Dimension] = true
		switch fact.State {
		case provider.OwnerKnown, provider.OwnerUnknown, provider.OwnerConflict:
		default:
			return fmt.Errorf("%w: unknown MCP owner state %q", ErrInvalidBinding, fact.State)
		}
		if fact.State != provider.OwnerKnown {
			continue
		}
		if !validOwnerParty(fact.Party) {
			return fmt.Errorf(
				"%w: MCP server %s declares a KNOWN owner for %s without a valid party; UNKNOWN is a legal "+
					"statement, a party-less KNOWN claim is not", ErrInvalidBinding, b.ServerID, fact.Dimension)
		}
		if fact.Party == provider.PartyHyAgent {
			return fmt.Errorf(
				"%w: MCP server %s claims HyAgent ownership of %s, but no accepted responsibility evidence "+
					"grounds a HyAgent-owned MCP server; #90 integrates external MCP servers, so the claim is "+
					"refused before any transport is created (state UNKNOWN with a recorded source is the honest "+
					"statement)", ErrOwnershipClaim, b.ServerID, fact.Dimension)
		}
	}
	for _, dimension := range []provider.OwnerDimension{provider.OwnerService, provider.OwnerRuntime,
		provider.OwnerLifecycle, provider.OwnerResource} {
		if !seen[dimension] {
			return fmt.Errorf(
				"%w: MCP server %s must state the %s owner explicitly (UNKNOWN is a legal statement, silence is "+
					"not)", ErrInvalidBinding, b.ServerID, dimension)
		}
	}
	return nil
}

func validOwnerParty(party provider.OwnerParty) bool {
	switch party {
	case provider.PartyHyAgent, provider.PartyUser, provider.PartyExternal, provider.PartyEnterprise:
		return true
	default:
		return false
	}
}

// OwnerFor returns the declared ownership statement for one dimension.
func (b ServerBinding) OwnerFor(dimension provider.OwnerDimension) (provider.OwnerFact, bool) {
	for _, fact := range b.Owners {
		if fact.Dimension == dimension {
			return fact, true
		}
	}
	return provider.OwnerFact{}, false
}

// ExternalOwnerStates reports the declared owner states, so a caller cannot quietly present an external
// server as HyAgent-managed.
func (b ServerBinding) ExternalOwnerStates() map[provider.OwnerDimension]provider.OwnerState {
	out := map[provider.OwnerDimension]provider.OwnerState{}
	for _, fact := range b.Owners {
		out[fact.Dimension] = fact.State
	}
	return out
}

// ToolAdmission is the LOCAL admission record of one MCP tool. It is the only source of a tool's capability:
// the remote declaration (name, description, annotations) never is.
type ToolAdmission struct {
	// ToolID is the local callable tool id registered in the agent loop.
	ToolID string
	// MCPToolName is the remote tool name. The mapping is explicit, never derived from ToolID.
	MCPToolName string
	// Admitted is the local decision. An unadmitted tool is discovered but never called.
	Admitted bool
	// Capability is the locally declared capability (READ_ONLY or MUTATION). The loop's registry re-checks it.
	Capability agentloop.Capability
	// MutationKind is required for MUTATION and forbidden for READ_ONLY, exactly as the loop requires.
	MutationKind string
	// Authority references the decision that admitted this tool. It is a reference, not a predicate.
	Authority string
}

// ValidateAdmissions rejects an ambiguous admission set before any session is opened.
func (b ServerBinding) ValidateAdmissions(admissions []ToolAdmission) error {
	seenID := map[string]bool{}
	seenRemote := map[string]bool{}
	for _, admission := range admissions {
		if strings.TrimSpace(admission.ToolID) == "" {
			return fmt.Errorf("%w: an MCP tool admission needs a local tool id", ErrInvalidBinding)
		}
		if strings.TrimSpace(admission.MCPToolName) == "" {
			return fmt.Errorf("%w: tool %s must name the remote MCP tool explicitly", ErrInvalidBinding,
				admission.ToolID)
		}
		if seenID[admission.ToolID] {
			return fmt.Errorf("%w: MCP tool id %s is declared twice", ErrInvalidBinding, admission.ToolID)
		}
		if seenRemote[admission.MCPToolName] {
			return fmt.Errorf("%w: remote MCP tool %s is admitted twice", ErrInvalidBinding,
				admission.MCPToolName)
		}
		seenID[admission.ToolID] = true
		seenRemote[admission.MCPToolName] = true
		switch admission.Capability {
		case agentloop.CapabilityReadOnly:
			if admission.MutationKind != "" {
				return fmt.Errorf("%w: read-only tool %s declares a mutation kind %q", ErrInvalidBinding,
					admission.ToolID, admission.MutationKind)
			}
		case agentloop.CapabilityMutation:
			if strings.TrimSpace(admission.MutationKind) == "" {
				return fmt.Errorf("%w: mutating tool %s must declare its mutation kind", ErrInvalidBinding,
					admission.ToolID)
			}
		default:
			return fmt.Errorf("%w: tool %s must declare READ_ONLY or MUTATION explicitly", ErrInvalidBinding,
				admission.ToolID)
		}
		if admission.Admitted && strings.TrimSpace(admission.Authority) == "" {
			return fmt.Errorf("%w: admitting tool %s requires the authority it was admitted by",
				ErrInvalidBinding, admission.ToolID)
		}
	}
	return nil
}

// ObservedTool is what the remote server declared for one tool. It is recorded as a remote claim.
type ObservedTool struct {
	Name        string
	Title       string
	Description string
	// InputSchema is bounded (MaxSchemaBytes) and stored verbatim; it is a remote claim, not a validated
	// contract, and it never becomes a local permission.
	InputSchema     json.RawMessage
	SchemaTruncated bool
	// ReadOnlyHint/DestructiveHint/IdempotentHint are the MCP annotations *as claimed by the server*.
	ReadOnlyHint    *bool
	DestructiveHint *bool
	IdempotentHint  bool
}

// Discovery is the truthful record of one connection and discovery exchange.
type Discovery struct {
	ServerID          string
	DeclaredName      string
	DeclaredVersion   string
	ObservedName      string
	ObservedVersion   string
	IdentityMismatch  bool
	Transport         TransportKind
	NegotiatedVersion string
	ProtocolModel     ProtocolModel
	ExpectedProtocol  ProtocolModel
	ProtocolMismatch  bool
	// Capabilities are the server capabilities the SDK reported. A capability is not a permission.
	Capabilities []string
	Tools        []ObservedTool
	// SessionID is the remote session identity. It is recorded for diagnostics and is never Goal, Work,
	// Execution or Evidence identity.
	SessionID string
	// ProcessID is the child process id for stdio (0 for HTTP), so "the child really ran" is observable.
	ProcessID   int
	ObservedAt  time.Time
	CallCounts  map[string]int
	Ownership   []provider.OwnerFact
	ResolvedExe string
}

// OwnershipStaysExternal fails closed when a declaration attributes an MCP server to HyAgent without an
// accepted responsibility basis.
func (d Discovery) OwnershipStaysExternal() error {
	for _, fact := range d.Ownership {
		if fact.State == provider.OwnerKnown && fact.Party == provider.PartyHyAgent {
			return fmt.Errorf(
				"%w: MCP server %s declares HyAgent ownership of %s; an MCP server stays EXTERNAL/UNKNOWN until "+
					"accepted #93 responsibility evidence says otherwise", ErrOwnershipClaim, d.ServerID,
				fact.Dimension)
		}
	}
	return nil
}

// RefusalKind states why a dispatch did not happen. It exists so a policy refusal of a successfully resolved
// tool is never misreported as an unresolved identity (R1-P1-4): TOOL_NOT_FOUND means the executable or the
// remote tool identity genuinely could not be resolved, not that a known tool was refused.
type RefusalKind string

const (
	// RefusalNone: no refusal; the call was attempted.
	RefusalNone RefusalKind = ""
	// RefusalPolicy: the tool identity is resolved, and the dispatch was refused by authority, policy, state or
	// the transport boundary (cancelled, closed, unadmitted, egress denied, no verified loop admission).
	RefusalPolicy RefusalKind = "REFUSED_BY_POLICY"
	// RefusalToolIdentity: the local tool identity is unknown to this runtime, or an admitted remote tool is
	// absent from the server's listing: a genuine resolution failure.
	RefusalToolIdentity RefusalKind = "UNRESOLVED_TOOL_IDENTITY"
)

// CallOutcome is the honest classification of one remote CallTool.
type CallOutcome struct {
	// Refusal records why nothing was dispatched, when nothing was dispatched.
	Refusal RefusalKind
	// Sent reports whether the request was actually written to the transport. A refusal decided locally
	// before dispatch is Sent=false, which is what keeps it out of the uncertainty fence.
	Sent bool
	// Started reports whether the remote call was started (the loop's attestation).
	Started bool
	// RemoteError reports a remote tool error (result.IsError).
	RemoteError bool
	// Content is the bounded textual content of the result.
	Content string
	// Truncated reports that the bounded read stopped before the payload ended.
	Truncated bool
	// Ambiguous reports that the request was sent but the response could not be classified: the side effect
	// is UNKNOWN and the accepted non-replay fence must apply.
	Ambiguous bool
	// RemoteToolCalls counts remote tools/call requests observed for this operation (0 or 1).
	RemoteToolCalls int
	// DurationMillis is the observed round trip.
	DurationMillis int64
	// Error is the terminal error, already classified.
	Error error
}

// Errors. Egress and credential errors reuse the accepted provider vocabulary.
var (
	// ErrInvalidBinding: the declaration is ambiguous or unsafe.
	ErrInvalidBinding = fmt.Errorf("mcpinterop: %w", provider.ErrInvalidBinding)
	// ErrEgressDenied: the destination is outside the declared boundary; nothing was sent.
	ErrEgressDenied = fmt.Errorf("mcpinterop: %w", provider.ErrEgressDenied)
	// ErrCredentialBoundary: the credential reference or its value violates the boundary.
	ErrCredentialBoundary = fmt.Errorf("mcpinterop: %w", provider.ErrCredentialBoundary)
	// ErrNotAdmitted: the tool is unknown, discovered-only or unadmitted; no remote call is made.
	ErrNotAdmitted = fmt.Errorf("mcpinterop: MCP tool is not admitted for this runtime")
	// ErrToolNotFound: the admitted tool is not present in the remote listing.
	ErrToolNotFound = fmt.Errorf("mcpinterop: MCP tool was not found on the server")
	// ErrProtocol: the negotiation or the exchange violated the protocol contract.
	ErrProtocol = fmt.Errorf("mcpinterop: MCP protocol contract violation")
	// ErrBounds: a configured bound was exceeded; the result is not a PASS.
	ErrBounds = fmt.Errorf("mcpinterop: MCP bound exceeded")
	// ErrTransport: the transport failed.
	ErrTransport = fmt.Errorf("mcpinterop: MCP transport failure")
	// ErrOwnershipClaim: the discovery claims ownership HyAgent does not have.
	ErrOwnershipClaim = fmt.Errorf("mcpinterop: MCP ownership claim is not grounded")
	// ErrLifecycle: the session is not usable (closed, never connected, or already failed).
	ErrLifecycle = fmt.Errorf("mcpinterop: MCP session lifecycle violation")
)

func (b ServerBinding) maxEventBytes() int {
	if b.MaxEventBytes > 0 {
		return b.MaxEventBytes
	}
	return DefaultMaxEventBytes
}

func (b ServerBinding) maxResponseBytes() int {
	if b.MaxResponseBytes > 0 {
		return b.MaxResponseBytes
	}
	return DefaultMaxResponseBytes
}

func (b ServerBinding) callTimeout() time.Duration {
	if b.CallTimeout > 0 {
		return b.CallTimeout
	}
	return DefaultCallTimeout
}

// allowedHosts returns the effective host allowlist: the declared list, or exactly the endpoint host.
func (b ServerBinding) allowedHosts() ([]string, error) {
	if len(b.AllowedHosts) > 0 {
		out := make([]string, 0, len(b.AllowedHosts))
		for _, host := range b.AllowedHosts {
			out = append(out, strings.ToLower(strings.TrimSpace(host)))
		}
		return out, nil
	}
	parsed, err := url.Parse(b.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("%w: MCP endpoint %q is not a URL", ErrInvalidBinding, b.Endpoint)
	}
	return []string{strings.ToLower(parsed.Hostname())}, nil
}

// loopbackHost reports whether a hostname is a local-zone literal or an exactly delimited localhost name.
// It uses the accepted zone vocabulary, so a name that merely resembles a local address is not accepted.
func loopbackHost(host string) bool {
	if addr, ok := provider.ParseAddressLiteral(host); ok {
		return provider.LocalZoneAllowed(provider.AddressZone(addr))
	}
	return isLocalhostName(host)
}

// isLocalhostName reports whether a name is `localhost` or an exactly delimited `*.localhost` label set.
func isLocalhostName(host string) bool {
	lowered := strings.ToLower(strings.TrimSpace(host))
	return lowered == "localhost" || strings.HasSuffix(lowered, ".localhost")
}

// isLoopbackLiteral reports whether a host is an address literal that is genuinely loopback. It is deliberately
// stricter than the accepted local-zone predicate: a private LAN address is local but NOT loopback, and plain
// HTTP must never be used over it (R1-P0-3).
func isLoopbackLiteral(host string) bool {
	addr, ok := provider.ParseAddressLiteral(host)
	return ok && addr.IsLoopback()
}

// requireLoopbackEndpoint refuses anything that is not a genuine loopback endpoint: a loopback literal passes,
// a localhost-style name passes registration and is re-checked against its resolution at every dial, and a
// private/ULA/public literal or any other name is refused.
func requireLoopbackEndpoint(host string) error {
	if isLoopbackLiteral(host) {
		return nil
	}
	if _, isLiteral := provider.ParseAddressLiteral(host); isLiteral {
		return fmt.Errorf("%w: plain HTTP is refused for the non-loopback address %q", ErrInvalidBinding, host)
	}
	if isLocalhostName(host) {
		return nil
	}
	return fmt.Errorf(
		"%w: plain HTTP is refused for the name %q; only a loopback literal or an exactly delimited localhost "+
			"name is accepted, because a name cannot be proven loopback before it resolves", ErrInvalidBinding, host)
}
