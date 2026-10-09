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
type ProbeResult struct {
	ProviderID           string       `json:"provider_id"`
	AdapterID            string       `json:"adapter_id"`
	ObservedAt           time.Time    `json:"observed_at"`
	Availability         Availability `json:"availability"`
	VerifiedCapabilities []Capability `json:"verified_capabilities,omitempty"`
	StatusCode           int          `json:"status_code,omitempty"`
	LatencyMillis        int64        `json:"latency_millis,omitempty"`
	// FailureClass is NONE when the probe completed.
	FailureClass ProbeFailureClass `json:"failure_class"`
	// Detail is a pre-redacted, bounded explanation. A value that looks like a secret is rejected.
	Detail string `json:"detail,omitempty"`
	FactID string `json:"-"`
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
	fault          func(stage string) error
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
func Open(ctx context.Context, workspaceRoot string) (*Registry, error) {
	return OpenWithOptions(ctx, workspaceRoot, Options{})
}

// OpenWithOptions opens the registry with explicit options.
func OpenWithOptions(ctx context.Context, workspaceRoot string, opts Options) (*Registry, error) {
	store, err := factstore.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, err
	}
	scope := strings.TrimSpace(opts.Scope)
	if scope == "" {
		scope = DefaultProviderScope
	}
	return &Registry{store: store, responsibility: opts.Responsibility, scope: scope,
		fault: opts.Fault}, nil
}

// Close releases the factstore handle.
func (r *Registry) Close() error { return r.store.Close() }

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
			"verified":        capabilitiesAsStrings(stored.Capabilities.Verified),
			"owners":          stored.Owners,
			"source_document": stored.Provenance.SourceDocument,
			"authority":       stored.Provenance.Authority,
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

// RecordProbe records the durable outcome of one bounded capability observation.
func (r *Registry) RecordProbe(ctx context.Context, probe ProbeResult) (ProbeResult, error) {
	if _, err := r.CurrentBinding(ctx, probe.ProviderID); err != nil {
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
	for _, capability := range probe.VerifiedCapabilities {
		if !capability.valid() {
			return ProbeResult{}, fmt.Errorf("%w: unknown verified capability %q", ErrInvalidBinding, capability)
		}
	}
	probe.VerifiedCapabilities = normalizeCapabilities(probe.VerifiedCapabilities)
	probe.ObservedAt = time.Now().UTC()
	probe.FactID = uniqueFactID("provider:probe:" + probe.ProviderID)
	prov, err := provenance(KindProviderProbe, map[string]any{"provider_id": probe.ProviderID,
		"availability": string(probe.Availability), "failure_class": string(probe.FailureClass),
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

// EffectiveCapabilities resolves the capability profile a route may rely on: the binding's explicit claims,
// restricted by what a real probe demonstrated. A probe that contradicts a claim wins.
func (r *Registry) EffectiveCapabilities(ctx context.Context, binding ProviderBinding) (CapabilityProfile, error) {
	profile := binding.Capabilities
	probe, err := r.CurrentProbe(ctx, binding.ProviderID)
	if err != nil {
		return CapabilityProfile{}, err
	}
	if probe == nil {
		profile.Verified = append([]Capability{}, binding.Capabilities.Verified...)
		return profile, nil
	}
	if probe.Availability == AvailabilityUnreachable {
		// the endpoint answered nothing: no capability can be relied on
		profile.Verified = nil
		return profile, nil
	}
	// What a real probe demonstrated is the only verification basis. The binding's own claim must additionally
	// declare the capability: a route may never rely on an undeclared capability, and a probe that contradicts
	// a declaration wins.
	demonstrated := map[Capability]bool{}
	for _, capability := range probe.VerifiedCapabilities {
		demonstrated[capability] = true
	}
	profile.Verified = nil
	for _, capability := range binding.Capabilities.Declared {
		if demonstrated[capability] {
			profile.Verified = append(profile.Verified, capability)
		}
	}
	// a capability the binding asserts as verified but the probe did not demonstrate is not verified
	for _, capability := range binding.Capabilities.Verified {
		if demonstrated[capability] && !containsCapability(profile.Verified, capability) {
			profile.Verified = append(profile.Verified, capability)
		}
	}
	profile.Verified = normalizeCapabilities(profile.Verified)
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
// grounded in an accepted #93 resource/contract, not in the binding's own declaration.
func (r *Registry) groundOwnership(ctx context.Context, binding ProviderBinding) error {
	resourceID := strings.TrimSpace(binding.ResponsibilityResourceID)
	contractID := strings.TrimSpace(binding.ManagedResourceContractID)
	if binding.Managed {
		if binding.Class == ClassCloudAPI {
			return fmt.Errorf("%w: a cloud API runtime is never HyAgent-managed", ErrInvalidBinding)
		}
		if r.responsibility == nil {
			if contractID == "" {
				return fmt.Errorf(
					"%w: provider %s claims management without a responsibility registry or contract id to "+
						"ground it", ErrInvalidBinding, binding.ProviderID)
			}
			return nil
		}
		if resourceID == "" {
			return fmt.Errorf(
				"%w: provider %s claims management but names no responsibility resource identity",
				ErrInvalidBinding, binding.ProviderID)
		}
		attribution, err := r.responsibility.WhoIsResponsible(ctx, resourceID,
			responsibility.DimensionLifecycle)
		if err != nil {
			return fmt.Errorf("%w: provider %s names responsibility resource %s that cannot be resolved: %v",
				ErrInvalidBinding, binding.ProviderID, resourceID, err)
		}
		if attribution.State != responsibility.StateKnown || attribution.Party != responsibility.PartyHyAgent {
			return fmt.Errorf(
				"%w: provider %s claims management, but the accepted responsibility registry reports "+
					"%s lifecycle as %s/%s; locality or being called by HyAgent never establishes ownership",
				ErrInvalidBinding, binding.ProviderID, resourceID, attribution.State, attribution.Party)
		}
		return nil
	}
	if r.responsibility == nil || resourceID == "" {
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
	binding.Capabilities.Verified = normalizeCapabilities(binding.Capabilities.Verified)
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
