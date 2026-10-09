package provider

import (
	"reflect"
	"testing"
)

// TP-04 case 8: a restart recreates the configured binding and its observations from durable facts, keeps the
// explicit owner/provenance and currentness, and never silently reuses a superseded binding.

// TestTP04Case8RestartRecreatesBindingsAndProbes proves durability of the binding projection, the observation
// projection and the schema version.
func TestTP04Case8RestartRecreatesBindingsAndProbes(t *testing.T) {
	cloud, base := newFakeTLSEndpoint(t, testToken)
	local := newFakeEndpoint(t, "")
	e := newEnvWith(t, envOptions{base: base})
	e.register(cloudBinding("provider.cloud", cloud, TransportOpenAISDK))
	e.register(localBinding("provider.local", local))
	e.probe("provider.cloud")
	e.probe("provider.local")

	before, err := e.registry.CurrentBinding(ctx(), "provider.local")
	if err != nil {
		t.Fatalf("binding before restart: %v", err)
	}
	beforeProbe, err := e.registry.CurrentProbe(ctx(), "provider.local")
	if err != nil || beforeProbe == nil {
		t.Fatalf("probe before restart: %+v (%v)", beforeProbe, err)
	}
	schemaBefore, err := e.registry.SchemaVersion(ctx())
	if err != nil {
		t.Fatalf("schema: %v", err)
	}

	reopened := e.reopen()
	after, err := reopened.registry.CurrentBinding(ctx(), "provider.local")
	if err != nil {
		t.Fatalf("binding after restart: %v", err)
	}
	if after.ProviderID != before.ProviderID || after.Class != before.Class ||
		after.Egress != before.Egress || after.Revision != before.Revision ||
		after.Managed != before.Managed || !reflect.DeepEqual(after.Owners, before.Owners) {
		t.Fatalf("the binding must be recreated exactly:\nbefore %+v\nafter  %+v", before, after)
	}
	if after.Provenance.Authority != before.Provenance.Authority ||
		after.Provenance.SourceDocument != before.Provenance.SourceDocument {
		t.Fatalf("explicit provenance must survive a restart: %+v", after.Provenance)
	}
	afterProbe, err := reopened.registry.CurrentProbe(ctx(), "provider.local")
	if err != nil || afterProbe == nil {
		t.Fatalf("probe after restart: %+v (%v)", afterProbe, err)
	}
	if afterProbe.FactID != beforeProbe.FactID || afterProbe.Availability != beforeProbe.Availability ||
		len(afterProbe.VerifiedCapabilities) != len(beforeProbe.VerifiedCapabilities) {
		t.Fatalf("the observation must be recreated exactly:\nbefore %+v\nafter  %+v", beforeProbe, afterProbe)
	}
	schemaAfter, err := reopened.registry.SchemaVersion(ctx())
	if err != nil {
		t.Fatalf("schema after restart: %v", err)
	}
	if schemaAfter != schemaBefore || schemaAfter != 11 {
		t.Fatalf("the provider boundary must reuse schema 11 without migration, got %d", schemaAfter)
	}

	// and a rebuilt router still serves a real turn from the recreated facts
	local.setAnswer(answer(true, "served after restart"))
	response, decision, err := reopened.router.Turn(ctx(), routeRequest("provider.local"), turnInput())
	if err != nil {
		t.Fatalf("turn after restart: %v", err)
	}
	if decision.ProviderID != "provider.local" || response.Text == "" {
		t.Fatalf("the recreated binding must still serve: %s", describe(decision))
	}
	if local.turnCallCount("/chat/completions") != 1 {
		t.Fatalf("exactly one invocation after the restart: %d", local.turnCallCount("/chat/completions"))
	}
}

// TestTP04Case8SupersededBindingIsNotSilentlyReused proves currentness survives a restart.
func TestTP04Case8SupersededBindingIsNotSilentlyReused(t *testing.T) {
	local := newFakeEndpoint(t, "")
	e := newEnv(t)
	e.register(localBinding("provider.local", local))
	e.probe("provider.local")
	if _, err := e.registry.SupersedeBinding(ctx(), "provider.local", "the deployment was retired"); err != nil {
		t.Fatalf("supersede: %v", err)
	}

	reopened := e.reopen()
	current, err := reopened.registry.CurrentBinding(ctx(), "provider.local")
	if err != nil {
		t.Fatalf("binding after restart: %v", err)
	}
	if current.Current() || current.State != BindingSuperseded {
		t.Fatalf("a retired binding must stay retired: %+v", current)
	}
	if current.Revision != 2 {
		t.Fatalf("the retirement must be a new auditable revision: %+v", current)
	}
	decision, err := reopened.router.Explain(ctx(), routeRequest("provider.local"))
	mustError(t, err, ErrNoEligibleProvider, "superseded binding after restart")
	if exclusion, ok := exclusionFor(decision, "provider.local"); !ok || exclusion.Code != ExcludeStale {
		t.Fatalf("the exclusion must name staleness: %+v", decision.Excluded)
	}
	if local.turnCallCount("/chat/completions") != 0 {
		t.Fatal("a retired binding must never be reused after a restart")
	}

	// a replacement deployment for the same identity becomes current again, with a new revision — but it is
	// NOT verified by the previous endpoint's observation: the probe is bound to the binding revision
	// (R1-P0-3), so the replacement is not routable until it is probed itself.
	replacement := localBinding("provider.local", local)
	replacement.Provenance.ConfigDigest = "config:local:v2"
	stored := reopened.register(replacement)
	if !stored.Current() || stored.Revision != 3 {
		t.Fatalf("the replacement must become the current revision: %+v", stored)
	}
	staleDecision, err := reopened.router.Explain(ctx(), routeRequest("provider.local"))
	mustError(t, err, ErrNoEligibleProvider, "replacement on the previous revision's probe")
	if exclusion, ok := exclusionFor(staleDecision, "provider.local"); !ok ||
		exclusion.Code != ExcludeProbeStale {
		t.Fatalf("the exclusion must name the stale observation: %+v", staleDecision.Excluded)
	}
	if local.turnCallCount("/chat/completions") != 0 {
		t.Fatal("an unprobed replacement endpoint must serve no turn")
	}
	// a real bounded observation of the replacement makes it routeable
	reopened.probe("provider.local")
	if _, err := reopened.router.Explain(ctx(), routeRequest("provider.local")); err != nil {
		t.Fatalf("the replacement must be routable once observed: %v", err)
	}
}

// TestTP04Case9ObservationDoesNotBecomeOwnershipAcrossRestart proves that a probe (which witnesses exactly
// "an endpoint answered") never creates or changes an ownership statement.
func TestTP04Case9ObservationDoesNotBecomeOwnershipAcrossRestart(t *testing.T) {
	local := newFakeEndpoint(t, "")
	e := newEnv(t)
	registered := e.register(localBinding("provider.local", local))
	e.probe("provider.local")
	e.probe("provider.local")

	reopened := e.reopen()
	after, err := reopened.registry.CurrentBinding(ctx(), "provider.local")
	if err != nil {
		t.Fatalf("binding: %v", err)
	}
	if !reflect.DeepEqual(after.Owners, registered.Owners) {
		t.Fatalf("observations must not change ownership:\nbefore %+v\nafter  %+v", registered.Owners,
			after.Owners)
	}
	if after.Managed {
		t.Fatal("a reachable localhost endpoint must never become HyAgent-managed")
	}
	lifecycle, ok := after.OwnerFor(OwnerLifecycle)
	if !ok || lifecycle.Party == PartyHyAgent {
		t.Fatalf("the lifecycle owner must stay external: %+v", lifecycle)
	}
	if lifecycle.Basis == BasisEndpointLocation || lifecycle.Basis == BasisRelation {
		t.Fatalf("locality must never ground the statement: %+v", lifecycle)
	}
	if after.Revision != registered.Revision {
		t.Fatalf("probing must not create a binding revision: %d -> %d", registered.Revision, after.Revision)
	}
}
