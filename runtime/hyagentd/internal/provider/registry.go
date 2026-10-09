package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// Durable fact kinds. The provider boundary reuses the accepted Factstore V11 generic-fact and
// current-projection semantics: no new table, no schema change, no migration.
const (
	// DefaultProviderScope isolates this runtime's provider facts.
	DefaultProviderScope = "provider-v1"
	// KindProviderBinding is the current binding projection, subject key = provider id.
	KindProviderBinding = "provider.binding"
	// KindProviderProbe is the current capability/availability observation, subject key = provider id.
	KindProviderProbe = "provider.probe"
	// KindProviderIndex is the current manifest of registered provider ids. Factstore exposes no scan API,
	// so enumeration is an explicit, durably maintained index rather than a hidden query.
	KindProviderIndex = "provider.index"
	// indexSubjectKey is the subject key of the manifest fact.
	indexSubjectKey = "provider.binding.index"
	// ProvenanceContractID is the versioned implementation projection this package is derived from.
	ProvenanceContractID = "p0a-provider-router-runtime-binding-contract-v1"
)

// ProbeResult is the durable outcome of one bounded capability/availability observation. Availability is an
// operational signal: it never changes capability or ownership facts.
//
// The observation is bound to the *exact* binding revision, adapter and endpoint host that were actually
// probed, so replacing an endpoint behind the same provider id cannot inherit the previous verification
// (R1-P0-3). Verification fields are runtime-owned: see RecordProbe.
type ProbeResult struct {
	ProviderID string `json:"provider_id"`
	AdapterID  string `json:"adapter_id"`
	// BindingFactID / BindingRevision / EndpointHost identify the binding revision the observation was made
	// against. A verification from any other revision, adapter or host is not usable.
	BindingFactID   string       `json:"binding_fact_id,omitempty"`
	BindingRevision int64        `json:"binding_revision,omitempty"`
	EndpointHost    string       `json:"endpoint_host,omitempty"`
	ObservedAt      time.Time    `json:"observed_at"`
	Availability    Availability `json:"availability"`
	StatusCode      int          `json:"status_code,omitempty"`
	LatencyMillis   int64        `json:"latency_millis,omitempty"`
	// FailureClass is NONE when the probe completed.
	FailureClass ProbeFailureClass `json:"failure_class"`
	// Detail is a pre-redacted, bounded explanation. A value that looks like a secret is rejected.
	Detail string `json:"detail,omitempty"`
	// VerifiedCapabilities / Attestations / ObservationID are written only by the internal observation path
	// after a real bounded probe asserted the behaviour. A public RecordProbe call cannot set them: the values
	// are cleared on the public path, so verification can never be minted by a caller (R1-P0-2).
	VerifiedCapabilities []Capability            `json:"verified_capabilities,omitempty"`
	Attestations         []CapabilityAttestation `json:"attestations,omitempty"`
	ObservationID        string                  `json:"observation_id,omitempty"`
	FactID               string                  `json:"-"`
}

// CapabilityAttestation records which bounded observation established one capability, so a durable
// verification always carries the evidence that produced it.
type CapabilityAttestation struct {
	Capability Capability `json:"capability"`
	// ObservedBy names the bounded observation that asserted the behaviour (never a declaration).
	ObservedBy string `json:"observed_by"`
	// ExchangeDigest digests the request/response exchange of that observation.
	ExchangeDigest string    `json:"exchange_digest"`
	ObservedAt     time.Time `json:"observed_at"`
}

// Trusted reports whether a probe record came from the internal observation path rather than from a public
// caller (R1-P0-2).
func (p ProbeResult) Trusted() bool { return strings.TrimSpace(p.ObservationID) != "" }

// CapabilityStatus is the auditable capability answer for one provider: what is declared, what a real
// observation verified, by what evidence, and whether the observation still applies to the current revision.
type CapabilityStatus struct {
	ProviderID      string                  `json:"provider_id"`
	BindingFactID   string                  `json:"binding_fact_id"`
	BindingRevision int64                   `json:"binding_revision"`
	AdapterID       string                  `json:"adapter_id"`
	Declared        []Capability            `json:"declared,omitempty"`
	Verified        []Capability            `json:"verified,omitempty"`
	Attestations    []CapabilityAttestation `json:"attestations,omitempty"`
	ProbeFactID     string                  `json:"probe_fact_id,omitempty"`
	// Stale is true when an observation exists but does not apply to the current binding revision.
	Stale       bool   `json:"stale"`
	StaleReason string `json:"stale_reason,omitempty"`
}

// ProbeFailureClass categorizes a probe failure without inventing authority from it.
type ProbeFailureClass string

const (
	// ProbeNone: the probe completed.
	ProbeNone ProbeFailureClass = "NONE"
	// ProbeTransport: the endpoint could not be reached (transient).
	ProbeTransport ProbeFailureClass = "TRANSPORT"
	// ProbeCredential: the endpoint rejected the credential boundary.
	ProbeCredential ProbeFailureClass = "CREDENTIAL"
	// ProbeContract: the endpoint answered, but not with the declared capability.
	ProbeContract ProbeFailureClass = "CAPABILITY"
	// ProbeEgress: the request was refused by the egress policy: nothing was sent.
	ProbeEgress ProbeFailureClass = "EGRESS"
)

// Registry owns the durable provider binding facts. It consumes the accepted responsibility registry when one
// is supplied; it never duplicates responsibility semantics and never writes responsibility facts of its own.
type Registry struct {
	store          *factstore.Store
	responsibility *responsibility.Registry
	scope          string
	// ownedResponsibility records that this registry opened the responsibility handle and must close it.
	ownedResponsibility bool
	fault               func(stage string) error
}

// Options configures a Registry.
type Options struct {
	// Scope isolates this registry's facts; defaults to DefaultProviderScope.
	Scope string
	// Responsibility is the accepted #93 registry used to ground (never to guess) ownership statements.
	Responsibility *responsibility.Registry
	// Fault injects a failure at a named stage for deterministic failure tests.
	Fault func(stage string) error
}

// Open opens the registry on one workspace, sharing the accepted factstore.
//
// The accepted #93 responsibility registry is opened on the same workspace as well: HyAgent management of a
// runtime can only be grounded in accepted responsibility facts, so even the default exported path must be
// able to check them instead of trusting a caller-declared contract id (R1-P0-1).
func Open(ctx context.Context, workspaceRoot string) (*Registry, error) {
	return OpenWithOptions(ctx, workspaceRoot, Options{})
}

// OpenWithOptions opens the registry with explicit options. When no responsibility registry is supplied, one
// is opened on the same workspace rather than leaving the grounding check unavailable.
func OpenWithOptions(ctx context.Context, workspaceRoot string, opts Options) (*Registry, error) {
	store, err := factstore.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, err
	}
	responsibilityRegistry := opts.Responsibility
	ownedResponsibility := false
	if responsibilityRegistry == nil {
		opened, err := responsibility.Open(ctx, workspaceRoot)
		if err != nil {
			_ = store.Close()
			return nil, fmt.Errorf("provider: cannot open the accepted responsibility registry: %w", err)
		}
		responsibilityRegistry = opened
		ownedResponsibility = true
	}
	scope := strings.TrimSpace(opts.Scope)
	if scope == "" {
		scope = DefaultProviderScope
	}
	return &Registry{store: store, responsibility: responsibilityRegistry, scope: scope,
		ownedResponsibility: ownedResponsibility, fault: opts.Fault}, nil
}

// Close releases the factstore handle, and the responsibility handle when this registry opened it.
func (r *Registry) Close() error {
	err := r.store.Close()
	if r.ownedResponsibility && r.responsibility != nil {
		if closeErr := r.responsibility.Close(); err == nil {
			err = closeErr
		}
	}
	return err
}

// DBPath reports the shared factstore database (diagnostic).
func (r *Registry) DBPath() string { return r.store.DBPath() }

// Scope reports the fact scope.
func (r *Registry) Scope() string { return r.scope }

// SchemaVersion reports the reused schema version (must stay 11).
func (r *Registry) SchemaVersion(ctx context.Context) (int, error) { return r.store.SchemaVersion(ctx) }

// ExportSnapshot writes a read-only snapshot of every durable fact this runtime holds. It exists so a caller
// can audit the whole store (for example to prove that no credential reached it) without a scan API.
func (r *Registry) ExportSnapshot(ctx context.Context, w io.Writer) error {
	return r.store.ExportSnapshot(ctx, w)
}

func (r *Registry) failAt(stage string) error {
	if r.fault == nil {
		return nil
	}
	return r.fault(stage)
}

// RegisterBinding validates and durably records one binding revision. Everything happens in one factstore
// transaction: the binding projection, its supersession edge and the manifest.
func (r *Registry) RegisterBinding(ctx context.Context, binding ProviderBinding) (ProviderBinding, error) {
	// the caller's capability claim is audit material only: it is never stored as verification (R1-P0-2)
	claimedVerified := normalizeCapabilities(binding.Capabilities.Verified)
	normalized, err := normalizeBinding(binding)
	if err != nil {
		return ProviderBinding{}, err
	}
	if err := r.groundOwnership(ctx, normalized); err != nil {
		return ProviderBinding{}, err
	}
	var stored ProviderBinding
	err = r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		previous, err := currentBindingTx(ctx, tx, r.scope, normalized.ProviderID)
		if err != nil {
			return err
		}
		revision := int64(1)
		var relations []factstore.FactRelation
		if previous != nil {
			if previous.Managed != normalized.Managed {
				// a management change is a responsibility change, not a routing preference: it needs a new
				// grounded binding rather than a silent flip
				if normalized.Managed {
					return fmt.Errorf(
						"%w: provider %s would become managed without a new grounding revision",
						ErrInvalidBinding, normalized.ProviderID)
				}
			}
			revision = previous.Revision + 1
			prov, err := provenance(KindProviderBinding, map[string]any{
				"provider_id": normalized.ProviderID, "revision": revision,
				"supersedes": previous.FactID})
			if err != nil {
				return err
			}
			relations = append(relations, factstore.FactRelation{
				ID:         uniqueFactID("provider:rel:supersedes:" + normalized.ProviderID),
				FromFactID: bindingFactID(normalized.ProviderID, revision),
				Type:       "supersedes",
				ToFactID:   previous.FactID,
				Provenance: prov,
				RecordedAt: time.Now().UTC(),
			})
		}
		stored = normalized
		stored.Revision = revision
		stored.State = BindingCurrent
		stored.SupersededBy = ""
		stored.RecordedAt = time.Now().UTC()
		stored.FactID = bindingFactID(normalized.ProviderID, revision)
		if err := r.failAt("binding.write"); err != nil {
			return err
		}
		prov, err := provenance(KindProviderBinding, map[string]any{
			"provider_id": stored.ProviderID, "class": string(stored.Class),
			"adapter_id": stored.AdapterID, "revision": revision,
			"managed": stored.Managed, "egress": string(stored.Egress),
			"credential_kind": string(stored.Credential.Kind),
			"capabilities":    capabilitiesAsStrings(stored.Capabilities.Declared),
			// the caller's Verified claim is recorded as provenance only: it is not stored on the binding and
			// can never be read back as verification (R1-P0-2)
			"claimed_verified": capabilitiesAsStrings(claimedVerified),
			"owners":           stored.Owners,
			"source_document":  stored.Provenance.SourceDocument,
			"authority":        stored.Provenance.Authority,
		})
		if err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindProviderBinding, stored.ProviderID, r.scope, factstore.Fact{
			ID: stored.FactID, Type: KindProviderBinding, Subject: stored.ProviderID, Scope: r.scope,
			Provenance: prov, Payload: mustJSON(stored), RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		return r.updateIndex(ctx, tx, stored.ProviderID, true)
	})
	if err != nil {
		return ProviderBinding{}, err
	}
	return stored, nil
}

// CurrentBinding returns the current projection of one provider binding.
func (r *Registry) CurrentBinding(ctx context.Context, providerID string) (ProviderBinding, error) {
	fact, err := r.store.CurrentFact(ctx, KindProviderBinding, providerID, r.scope)
	if err != nil {
		return ProviderBinding{}, fmt.Errorf("%w: %s (%v)", ErrBindingNotFound, providerID, err)
	}
	return decodeBinding(fact)
}

// CurrentBindingOrStale returns the current projection and whether it may still serve traffic. A superseded
// binding is returned so a caller can explain why it was refused, but it is never silently usable.
func (r *Registry) CurrentBindingOrStale(ctx context.Context, providerID string) (ProviderBinding, bool, error) {
	binding, err := r.CurrentBinding(ctx, providerID)
	if err != nil {
		return ProviderBinding{}, false, err
	}
	return binding, binding.Current(), nil
}

// Bindings lists every current binding in deterministic order (provider id).
func (r *Registry) Bindings(ctx context.Context) ([]ProviderBinding, error) {
	ids, err := r.index(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ProviderBinding, 0, len(ids))
	for _, id := range ids {
		binding, err := r.CurrentBinding(ctx, id)
		if err != nil {
			continue
		}
		out = append(out, binding)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ProviderID < out[j].ProviderID })
	return out, nil
}

// SupersedeBinding retires a binding. The retired revision stays auditable and can never serve traffic again.
func (r *Registry) SupersedeBinding(ctx context.Context, providerID, reason string) (ProviderBinding, error) {
	if strings.TrimSpace(reason) == "" {
		return ProviderBinding{}, fmt.Errorf("%w: supersession needs a reason", ErrInvalidBinding)
	}
	var stored ProviderBinding
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := currentBindingTx(ctx, tx, r.scope, providerID)
		if err != nil {
			return err
		}
		if current == nil {
			return fmt.Errorf("%w: %s", ErrBindingNotFound, providerID)
		}
		if !current.Current() {
			return fmt.Errorf("%w: %s is already %s", ErrBindingStale, providerID, current.State)
		}
		stored = *current
		stored.Revision = current.Revision + 1
		stored.State = BindingSuperseded
		stored.RecordedAt = time.Now().UTC()
		stored.FactID = bindingFactID(providerID, stored.Revision)
		prov, err := provenance(KindProviderBinding, map[string]any{"provider_id": providerID,
			"revision": stored.Revision, "state": string(BindingSuperseded), "reason": reason,
			"supersedes": current.FactID})
		if err != nil {
			return err
		}
		if err := r.failAt("binding.supersede.write"); err != nil {
			return err
		}
		if err := tx.ResolveCurrentFact(ctx, KindProviderBinding, providerID, r.scope, factstore.Fact{
			ID: stored.FactID, Type: KindProviderBinding, Subject: providerID, Scope: r.scope,
			Provenance: prov, Payload: mustJSON(stored), RecordedAt: time.Now().UTC()},
			[]factstore.FactRelation{{
				ID:         uniqueFactID("provider:rel:supersede-edge:" + providerID),
				FromFactID: stored.FactID, Type: "supersedes", ToFactID: current.FactID, Provenance: prov,
				RecordedAt: time.Now().UTC()}}); err != nil {
			return err
		}
		return r.updateIndex(ctx, tx, providerID, false)
	})
	if err != nil {
		return ProviderBinding{}, err
	}
	return stored, nil
}

// RecordProbe records the durable outcome of one *public* probe call: availability and identity observations
// only.
//
// A caller cannot mint a verified capability here. Any caller-supplied VerifiedCapabilities, Attestations or
// ObservationID are cleared, so an arbitrary API call records "the endpoint answered (or did not)" and never
// "this capability is verified" (R1-P0-2). Capability verification is written only by the internal observation
// path (recordObservation) after a real bounded probe asserted the behaviour.
func (r *Registry) RecordProbe(ctx context.Context, probe ProbeResult) (ProbeResult, error) {
	current, err := r.CurrentBinding(ctx, probe.ProviderID)
	if err != nil {
		return ProbeResult{}, err
	}
	if probe.FailureClass == "" {
		probe.FailureClass = ProbeNone
	}
	if probe.Availability == "" {
		probe.Availability = AvailabilityUnknown
	}
	if looksLikeSecret(probe.Detail) {
		return ProbeResult{}, fmt.Errorf("%w: a probe detail must be redacted before it is recorded",
			ErrCredentialBoundary)
	}
	// a public record is an availability observation: claim-shaped verification input is discarded, and the
	// record is bound to the revision that was current when it was written
	probe.VerifiedCapabilities = nil
	probe.Attestations = nil
	probe.ObservationID = ""
	probe.AdapterID = current.AdapterID
	probe.BindingFactID = current.FactID
	probe.BindingRevision = current.Revision
	probe.EndpointHost = hostOf(current.RequestBaseURL())
	return r.writeProbe(ctx, probe)
}

// recordObservation is the internal path that may record a *verified* capability, and only from a bounded
// observation performed by this runtime against an exact binding revision.
func (r *Registry) recordObservation(ctx context.Context, probe ProbeResult) (ProbeResult, error) {
	current, err := r.CurrentBinding(ctx, probe.ProviderID)
	if err != nil {
		return ProbeResult{}, err
	}
	if !probe.Trusted() {
		return ProbeResult{}, fmt.Errorf("%w: an observation needs a runtime observation identity",
			ErrObservationNotTrusted)
	}
	if probe.BindingFactID != current.FactID || probe.BindingRevision != current.Revision ||
		probe.AdapterID != current.AdapterID {
		return ProbeResult{}, fmt.Errorf(
			"%w: the observation was made against %s revision %d adapter %q, but the current binding is %s "+
				"revision %d adapter %q", ErrBindingChanged, probe.BindingFactID, probe.BindingRevision,
			probe.AdapterID, current.FactID, current.Revision, current.AdapterID)
	}
	for _, capability := range probe.VerifiedCapabilities {
		if !capability.valid() {
			return ProbeResult{}, fmt.Errorf("%w: unknown verified capability %q", ErrInvalidBinding, capability)
		}
	}
	attested := map[Capability]bool{}
	for _, attestation := range probe.Attestations {
		if !attestation.Capability.valid() {
			return ProbeResult{}, fmt.Errorf("%w: unknown attested capability %q", ErrInvalidBinding,
				attestation.Capability)
		}
		if strings.TrimSpace(attestation.ObservedBy) == "" ||
			strings.TrimSpace(attestation.ExchangeDigest) == "" {
			return ProbeResult{}, fmt.Errorf(
				"%w: attestation of %s must name the bounded observation and its exchange digest",
				ErrObservationNotTrusted, attestation.Capability)
		}
		attested[attestation.Capability] = true
	}
	for _, capability := range probe.VerifiedCapabilities {
		if !attested[capability] {
			return ProbeResult{}, fmt.Errorf(
				"%w: capability %s is marked verified without an attestation naming the observation that "+
					"asserted it", ErrObservationNotTrusted, capability)
		}
	}
	probe.VerifiedCapabilities = normalizeCapabilities(probe.VerifiedCapabilities)
	return r.writeProbe(ctx, probe)
}

func (r *Registry) writeProbe(ctx context.Context, probe ProbeResult) (ProbeResult, error) {
	if probe.FailureClass == "" {
		probe.FailureClass = ProbeNone
	}
	if probe.Availability == "" {
		probe.Availability = AvailabilityUnknown
	}
	if looksLikeSecret(probe.Detail) {
		return ProbeResult{}, fmt.Errorf("%w: a probe detail must be redacted before it is recorded",
			ErrCredentialBoundary)
	}
	probe.ObservedAt = time.Now().UTC()
	probe.FactID = uniqueFactID("provider:probe:" + probe.ProviderID)
	prov, err := provenance(KindProviderProbe, map[string]any{"provider_id": probe.ProviderID,
		"availability": string(probe.Availability), "failure_class": string(probe.FailureClass),
		"binding_fact_id": probe.BindingFactID, "binding_revision": probe.BindingRevision,
		"adapter_id": probe.AdapterID, "observation_id": probe.ObservationID,
		"verified": capabilitiesAsStrings(probe.VerifiedCapabilities)})
	if err != nil {
		return ProbeResult{}, err
	}
	if err := r.failAt("probe.write"); err != nil {
		return ProbeResult{}, err
	}
	if err := r.store.ResolveCurrentFact(ctx, KindProviderProbe, probe.ProviderID, r.scope, factstore.Fact{
		ID: probe.FactID, Type: KindProviderProbe, Subject: probe.ProviderID, Scope: r.scope,
		Provenance: prov, Payload: mustJSON(probe), RecordedAt: time.Now().UTC()}, nil); err != nil {
		return ProbeResult{}, err
	}
	return probe, nil
}

// ProviderIDs lists the identities in the durable provider index (diagnostic).
func (r *Registry) ProviderIDs(ctx context.Context) ([]string, error) { return r.index(ctx) }

// CurrentProbe returns the last recorded observation, or nil when none was made. No probe is a legal state:
// it means "not verified", never "verified by assumption".
func (r *Registry) CurrentProbe(ctx context.Context, providerID string) (*ProbeResult, error) {
	fact, err := r.store.CurrentFact(ctx, KindProviderProbe, providerID, r.scope)
	if err != nil {
		return nil, nil
	}
	var probe ProbeResult
	if err := json.Unmarshal(fact.Payload, &probe); err != nil {
		return nil, fmt.Errorf("%w: corrupt probe fact for %s", ErrInvalidBinding, providerID)
	}
	probe.FactID = fact.ID
	return &probe, nil
}

// CapabilityStatus resolves the auditable capability answer for one provider: what the current binding
// declares, what a *trusted* observation of the *exact current revision* verified (with its attestations), and
// whether an older observation exists but no longer applies.
//
// Verification rules (R1-P0-2, R1-P0-3, R1-P1-5):
//   - the binding's own Verified field is a caller claim and is never a verification basis;
//   - only an observation written through the internal path counts (Trusted());
//   - it must have been made against the current binding fact id, revision and adapter;
//   - and the capability must additionally be declared by the binding: a route never relies on an undeclared
//     capability.
func (r *Registry) CapabilityStatus(ctx context.Context, binding ProviderBinding) (CapabilityStatus, error) {
	current, err := r.CurrentBinding(ctx, binding.ProviderID)
	if err != nil {
		return CapabilityStatus{}, err
	}
	status := CapabilityStatus{ProviderID: current.ProviderID, BindingFactID: current.FactID,
		BindingRevision: current.Revision, AdapterID: current.AdapterID,
		Declared: append([]Capability{}, current.Capabilities.Declared...)}
	probe, err := r.CurrentProbe(ctx, current.ProviderID)
	if err != nil {
		return CapabilityStatus{}, err
	}
	if probe == nil {
		return status, nil
	}
	status.ProbeFactID = probe.FactID
	switch {
	case !probe.Trusted():
		status.Stale = true
		status.StaleReason = "the recorded probe is an availability observation, not a trusted capability " +
			"observation"
		return status, nil
	case probe.BindingFactID != current.FactID || probe.BindingRevision != current.Revision ||
		probe.AdapterID != current.AdapterID:
		status.Stale = true
		status.StaleReason = fmt.Sprintf(
			"the observation belongs to binding %s revision %d adapter %q, but the current binding is %s "+
				"revision %d adapter %q", probe.BindingFactID, probe.BindingRevision, probe.AdapterID,
			current.FactID, current.Revision, current.AdapterID)
		return status, nil
	case probe.Availability == AvailabilityUnreachable:
		status.Stale = true
		status.StaleReason = "the last observation could not reach the endpoint"
		return status, nil
	}
	attested := map[Capability]bool{}
	for _, attestation := range probe.Attestations {
		attested[attestation.Capability] = true
	}
	for _, capability := range probe.VerifiedCapabilities {
		// a verification only counts for a capability this binding declares, and only when an attestation
		// names the bounded observation that asserted it
		if !attested[capability] {
			continue
		}
		if !current.Capabilities.Has(capability) {
			continue
		}
		status.Verified = append(status.Verified, capability)
	}
	status.Verified = normalizeCapabilities(status.Verified)
	status.Attestations = append([]CapabilityAttestation{}, probe.Attestations...)
	return status, nil
}

// EffectiveCapabilities resolves the capability profile a route may rely on: the current binding's declared
// capabilities, restricted to what a trusted observation of this exact revision verified.
func (r *Registry) EffectiveCapabilities(ctx context.Context, binding ProviderBinding) (CapabilityProfile, error) {
	status, err := r.CapabilityStatus(ctx, binding)
	if err != nil {
		return CapabilityProfile{}, err
	}
	profile := CapabilityProfile{Declared: status.Declared, Verified: status.Verified}
	current, err := r.CurrentBinding(ctx, binding.ProviderID)
	if err != nil {
		return CapabilityProfile{}, err
	}
	profile.Model = current.Capabilities.Model
	profile.MaxContextTokens = current.Capabilities.MaxContextTokens
	return profile, nil
}

func (r *Registry) updateIndex(ctx context.Context, tx *factstore.Tx, providerID string, add bool) error {
	ids, err := indexTx(ctx, tx, r.scope)
	if err != nil {
		return err
	}
	set := map[string]bool{}
	for _, id := range ids {
		set[id] = true
	}
	if add {
		set[providerID] = true
	} else {
		delete(set, providerID)
	}
	next := make([]string, 0, len(set))
	for id := range set {
		next = append(next, id)
	}
	sort.Strings(next)
	payload := mustJSON(map[string]any{"provider_ids": next})
	prov, err := provenance(KindProviderIndex, map[string]any{"count": len(next)})
	if err != nil {
		return err
	}
	return tx.ResolveCurrentFact(ctx, KindProviderIndex, indexSubjectKey, r.scope, factstore.Fact{
		ID: uniqueFactID("provider:index"), Type: KindProviderIndex, Subject: indexSubjectKey, Scope: r.scope,
		Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC()}, nil)
}

func (r *Registry) index(ctx context.Context) ([]string, error) {
	fact, err := r.store.CurrentFact(ctx, KindProviderIndex, indexSubjectKey, r.scope)
	if err != nil {
		return nil, nil
	}
	var payload struct {
		ProviderIDs []string `json:"provider_ids"`
	}
	if err := json.Unmarshal(fact.Payload, &payload); err != nil {
		return nil, fmt.Errorf("%w: corrupt provider index", ErrInvalidBinding)
	}
	return payload.ProviderIDs, nil
}

func indexTx(ctx context.Context, tx *factstore.Tx, scope string) ([]string, error) {
	fact, err := tx.CurrentFact(ctx, KindProviderIndex, indexSubjectKey, scope)
	if err != nil {
		return nil, nil
	}
	var payload struct {
		ProviderIDs []string `json:"provider_ids"`
	}
	if err := json.Unmarshal(fact.Payload, &payload); err != nil {
		return nil, fmt.Errorf("%w: corrupt provider index", ErrInvalidBinding)
	}
	return payload.ProviderIDs, nil
}

func currentBindingTx(ctx context.Context, tx *factstore.Tx, scope, providerID string) (*ProviderBinding, error) {
	fact, err := tx.CurrentFact(ctx, KindProviderBinding, providerID, scope)
	if err != nil {
		return nil, nil
	}
	binding, err := decodeBinding(fact)
	if err != nil {
		return nil, err
	}
	return &binding, nil
}

// groundOwnership is the cross-artifact check: an ownership statement that claims HyAgent management must be
// grounded in accepted and *current* #93 responsibility facts, not in the binding's own declaration. It runs
// at registration and again at consumption time (see VerifyManagedGrounding).
func (r *Registry) groundOwnership(ctx context.Context, binding ProviderBinding) error {
	if binding.Managed {
		if binding.Class == ClassCloudAPI {
			return fmt.Errorf("%w: a cloud API runtime is never HyAgent-managed", ErrInvalidBinding)
		}
		if err := r.VerifyManagedGrounding(ctx, binding); err != nil {
			return err
		}
		return nil
	}
	resourceID := strings.TrimSpace(binding.ResponsibilityResourceID)
	if resourceID == "" {
		return nil
	}
	// a binding that says "not managed" while the accepted registry says HyAgent owns the lifecycle of the
	// resource it speaks to is a contradiction, not a preference
	attribution, err := r.responsibility.WhoIsResponsible(ctx, resourceID, responsibility.DimensionLifecycle)
	if err != nil {
		return nil
	}
	if attribution.State == responsibility.StateKnown && attribution.Party == responsibility.PartyHyAgent {
		return fmt.Errorf(
			"%w: provider %s declares managed=false, but the accepted responsibility registry reports %s "+
				"lifecycle as KNOWN/HYAGENT", ErrInvalidBinding, binding.ProviderID, resourceID)
	}
	return nil
}

// VerifyManagedGrounding checks that a management claim is backed by *current accepted* #93 facts:
//
//   - the binding must name a responsibility resource identity and the exact managed-resource-contract
//     evidence it relies on;
//   - the accepted registry must currently report LIFECYCLE as KNOWN/HYAGENT for that resource (a different
//     party, UNKNOWN or CONFLICT is refused, never interpreted);
//   - the granting claim's evidence must still be a current, non-superseded responsibility evidence whose
//     covered dimensions include LIFECYCLE and whose managed resource is the named one (or a product/human
//     authority evidence);
//   - a contract id or an OwnerFact basis/source written by the caller is never a grant by itself.
//
// It is exported so a router can re-check at consumption time: responsibility facts can be superseded after a
// binding was registered, and a stale grant must not keep authorising runtime management.
func (r *Registry) VerifyManagedGrounding(ctx context.Context, binding ProviderBinding) error {
	if !binding.Managed {
		return nil
	}
	if r.responsibility == nil {
		return fmt.Errorf("%w: provider %s claims management but no accepted responsibility registry is "+
			"available to ground it", ErrManagedGroundingMissing, binding.ProviderID)
	}
	resourceID := strings.TrimSpace(binding.ResponsibilityResourceID)
	contractID := strings.TrimSpace(binding.ManagedResourceContractID)
	if resourceID == "" {
		return fmt.Errorf("%w: provider %s claims management but names no responsibility resource identity",
			ErrManagedGroundingMissing, binding.ProviderID)
	}
	if contractID == "" {
		return fmt.Errorf("%w: provider %s claims management but names no managed resource contract evidence",
			ErrManagedGroundingMissing, binding.ProviderID)
	}
	// the named contract must be current accepted evidence that covers lifecycle for this exact resource
	evidence, err := r.responsibility.CurrentResponsibilityEvidence(ctx, contractID)
	if err != nil {
		return fmt.Errorf("%w: provider %s names contract evidence %q that is not current accepted evidence: %v",
			ErrManagedGroundingMissing, binding.ProviderID, contractID, err)
	}
	if evidence.Superseded {
		return fmt.Errorf("%w: provider %s names contract evidence %q which has been superseded",
			ErrManagedGroundingMissing, binding.ProviderID, contractID)
	}
	if evidence.Kind != responsibility.EvidenceManagedResourceContract &&
		evidence.Kind != responsibility.EvidenceProductAuthority &&
		evidence.Kind != responsibility.EvidenceHumanDecision {
		return fmt.Errorf("%w: provider %s names evidence %q of kind %s, which cannot establish management",
			ErrManagedGroundingMissing, binding.ProviderID, contractID, evidence.Kind)
	}
	if evidence.Kind == responsibility.EvidenceManagedResourceContract {
		if evidence.ManagedResourceID != resourceID {
			return fmt.Errorf("%w: provider %s names contract %q for resource %q, but it covers %q",
				ErrManagedGroundingMissing, binding.ProviderID, contractID, resourceID,
				evidence.ManagedResourceID)
		}
		if !coversDimension(evidence.CoveredDimensions, responsibility.DimensionLifecycle) {
			return fmt.Errorf("%w: provider %s names contract %q which does not cover the lifecycle dimension",
				ErrManagedGroundingMissing, binding.ProviderID, contractID)
		}
	}
	attribution, err := r.responsibility.WhoIsResponsible(ctx, resourceID, responsibility.DimensionLifecycle)
	if err != nil {
		return fmt.Errorf("%w: provider %s names responsibility resource %q that cannot be resolved: %v",
			ErrManagedGroundingMissing, binding.ProviderID, resourceID, err)
	}
	if attribution.State != responsibility.StateKnown || attribution.Party != responsibility.PartyHyAgent {
		return fmt.Errorf(
			"%w: provider %s claims management, but the accepted responsibility registry reports %s "+
				"lifecycle as %s/%s; locality, a contract id or being called by HyAgent never establishes "+
				"ownership", ErrManagedGroundingMissing, binding.ProviderID, resourceID, attribution.State,
			attribution.Party)
	}
	// the granting claim's own evidence must still be current: a superseded evidence must not keep a
	// management claim alive
	if attribution.EvidenceID != "" {
		granting, err := r.responsibility.CurrentResponsibilityEvidence(ctx, attribution.EvidenceID)
		if err != nil {
			return fmt.Errorf("%w: provider %s: the granting evidence %q is no longer current accepted "+
				"evidence: %v", ErrManagedGroundingMissing, binding.ProviderID, attribution.EvidenceID, err)
		}
		if granting.Superseded {
			return fmt.Errorf("%w: provider %s: the granting evidence %q has been superseded",
				ErrManagedGroundingMissing, binding.ProviderID, attribution.EvidenceID)
		}
	}
	return nil
}

func coversDimension(dimensions []responsibility.Dimension, want responsibility.Dimension) bool {
	for _, dimension := range dimensions {
		if dimension == want {
			return true
		}
	}
	return false
}

// normalizeBinding trims, defaults and orders a binding before validation, so equal declarations produce
// equal facts.
func normalizeBinding(binding ProviderBinding) (ProviderBinding, error) {
	binding.ProviderID = strings.TrimSpace(binding.ProviderID)
	binding.AdapterID = strings.TrimSpace(binding.AdapterID)
	binding.DisplayName = strings.TrimSpace(binding.DisplayName)
	binding.ServiceIdentity = strings.TrimSpace(binding.ServiceIdentity)
	binding.Endpoint = strings.TrimSpace(binding.Endpoint)
	binding.BaseURL = strings.TrimSpace(binding.BaseURL)
	binding.ManagedResourceContractID = strings.TrimSpace(binding.ManagedResourceContractID)
	binding.ResponsibilityResourceID = strings.TrimSpace(binding.ResponsibilityResourceID)
	binding.Credential.Name = strings.TrimSpace(binding.Credential.Name)
	binding.Credential.SourceID = strings.TrimSpace(binding.Credential.SourceID)
	binding.Capabilities.Declared = normalizeCapabilities(binding.Capabilities.Declared)
	// A caller-supplied Verified list is a claim, not a verification: it is dropped from the durable binding so
	// it can never be read back as evidence (R1-P0-2). The claim is kept in the fact provenance for audit.
	binding.Capabilities.Verified = nil
	binding.Capabilities.Model = strings.TrimSpace(binding.Capabilities.Model)
	hosts := make([]string, 0, len(binding.AllowedHosts))
	for _, host := range binding.AllowedHosts {
		if trimmed := strings.ToLower(strings.TrimSpace(host)); trimmed != "" {
			hosts = append(hosts, trimmed)
		}
	}
	sort.Strings(hosts)
	binding.AllowedHosts = hosts
	binding.FallbackProviderIDs = append([]string{}, binding.FallbackProviderIDs...)
	sort.Strings(binding.FallbackProviderIDs)
	binding.Owners = append([]OwnerFact{}, binding.Owners...)
	sort.Slice(binding.Owners, func(i, j int) bool { return binding.Owners[i].Dimension < binding.Owners[j].Dimension })
	for i := range binding.Owners {
		binding.Owners[i].Source = strings.TrimSpace(binding.Owners[i].Source)
		binding.Owners[i].ManagedResourceContractID = strings.TrimSpace(binding.Owners[i].ManagedResourceContractID)
	}
	binding.Provenance.SourceDocument = strings.TrimSpace(binding.Provenance.SourceDocument)
	binding.Provenance.Authority = strings.TrimSpace(binding.Provenance.Authority)
	if binding.Provenance.RecordedAt.IsZero() {
		binding.Provenance.RecordedAt = time.Now().UTC()
	}
	if err := binding.Validate(); err != nil {
		return ProviderBinding{}, err
	}
	if err := requireExplicitOwnerBoundary(binding); err != nil {
		return ProviderBinding{}, err
	}
	return binding, nil
}

// requireExplicitOwnerBoundary demands that a binding states the boundary of the thing behind the endpoint
// instead of leaving it implicit. UNKNOWN is an acceptable statement; silence is not.
func requireExplicitOwnerBoundary(binding ProviderBinding) error {
	for _, dimension := range []OwnerDimension{OwnerService, OwnerRuntime, OwnerLifecycle, OwnerResource} {
		if _, ok := binding.OwnerFor(dimension); !ok {
			return fmt.Errorf(
				"%w: provider %s must state the %s owner explicitly (UNKNOWN is a legal statement, silence is not)",
				ErrInvalidBinding, binding.ProviderID, dimension)
		}
	}
	return nil
}

func decodeBinding(fact factstore.Fact) (ProviderBinding, error) {
	var binding ProviderBinding
	if err := json.Unmarshal(fact.Payload, &binding); err != nil {
		return ProviderBinding{}, fmt.Errorf("%w: corrupt binding fact %s", ErrInvalidBinding, fact.ID)
	}
	binding.FactID = fact.ID
	return binding, nil
}

func bindingFactID(providerID string, revision int64) string {
	return fmt.Sprintf("provider:binding:%s:%d", providerID, revision)
}

func capabilitiesAsStrings(in []Capability) []string {
	out := make([]string, 0, len(in))
	for _, capability := range in {
		out = append(out, string(capability))
	}
	return out
}

func mustJSON(value any) json.RawMessage {
	data, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("provider: cannot marshal %T: %v", value, err))
	}
	return data
}

func provenance(kind string, extra map[string]any) (json.RawMessage, error) {
	payload := map[string]any{
		"contract":    ProvenanceContractID,
		"kind":        kind,
		"source":      "provider-capability-router-v1",
		"authority":   "docs/implementation/" + ProvenanceContractID + ".md",
		"recorded_at": time.Now().UTC().Format(time.RFC3339Nano),
	}
	for key, value := range extra {
		payload[key] = value
	}
	return json.Marshal(payload)
}

var factIDCounter atomic.Uint64

func uniqueFactID(prefix string) string {
	return fmt.Sprintf("%s:%d:%d", prefix, time.Now().UTC().UnixNano(), factIDCounter.Add(1))
}
