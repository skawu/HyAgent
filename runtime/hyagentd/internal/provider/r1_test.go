package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// Owner R1 review counterexamples. Each test reproduces the exact defect the review named and proves the
// corrected behaviour, with zero forbidden network calls: a bounded capability observation is allowed, serving
// a work turn is not.

// TestR1P01ManagedClaimCannotBeSelfAuthorized is the R1-P0-1 counterexample: the *default* exported
// constructor must refuse a management claim that only rests on caller-authored strings.
func TestR1P01ManagedClaimCannotBeSelfAuthorized(t *testing.T) {
	local := newFakeEndpoint(t, "")
	root := t.TempDir()
	// the default path: no options, no caller-supplied responsibility registry
	registry, err := Open(ctx(), root)
	if err != nil {
		t.Fatalf("open default registry: %v", err)
	}
	t.Cleanup(func() { _ = registry.Close() })

	claim := localBinding("provider.fake-managed", local)
	claim.Managed = true
	claim.ResponsibilityResourceID = "res.fake"
	claim.ManagedResourceContractID = "mrc.fake"
	claim.Owners = replaceOwner(claim.Owners, OwnerFact{Dimension: OwnerLifecycle,
		State: OwnerKnown, Party: PartyHyAgent, Basis: BasisManagedResourceContract,
		Source: "mrc.fake", ManagedResourceContractID: "mrc.fake"})
	claim.Provenance.Authority = "self-authored: I declare this helper managed"

	stored, err := registry.RegisterBinding(ctx(), claim)
	if !isError(err, ErrManagedGroundingMissing) {
		t.Fatalf("a self-authored management claim must be refused with a grounding failure, got %v (%+v)",
			err, stored)
	}
	if _, lookupErr := registry.CurrentBinding(ctx(), "provider.fake-managed"); lookupErr == nil {
		t.Fatal("no managed binding may be persisted for a self-authored claim")
	}
	ids, err := registry.ProviderIDs(ctx())
	if err != nil {
		t.Fatalf("index: %v", err)
	}
	if len(ids) != 0 {
		t.Fatalf("the refused provider must not reach the durable index: %v", ids)
	}
	// even a *real* resource without accepted evidence or a current claim cannot ground management
	if _, err := registry.Responsibilities(); err != nil {
		t.Fatalf("responsibility handle: %v", err)
	}

	// and the same claim is refused through the explicit-options constructor as well
	explicitRoot := t.TempDir()
	explicit, err := OpenWithOptions(ctx(), explicitRoot, Options{})
	if err != nil {
		t.Fatalf("open explicit registry: %v", err)
	}
	t.Cleanup(func() { _ = explicit.Close() })
	if _, err := explicit.RegisterBinding(ctx(), claim); !isError(err, ErrManagedGroundingMissing) {
		t.Fatalf("the explicit-options default must refuse the same claim, got %v", err)
	}
}

// TestR1P01StaleResponsibilityGrantCannotAuthorizeManagement is the consumption-time half of R1-P0-1: a
// legitimately grounded claim must stop authorising runtime management once the accepted evidence behind it is
// superseded.
func TestR1P01StaleResponsibilityGrantCannotAuthorizeManagement(t *testing.T) {
	local := newFakeEndpoint(t, "")
	e := newEnv(t)
	registerManagedLocalRuntime(t, e, "res.local-helper", "mrc.local-helper")

	binding := localBinding("provider.local-managed", local)
	binding.Managed = true
	binding.ResponsibilityResourceID = "res.local-helper"
	binding.ManagedResourceContractID = "mrc.local-helper"
	binding.Owners = replaceOwner(binding.Owners, OwnerFact{Dimension: OwnerLifecycle,
		State: OwnerKnown, Party: PartyHyAgent, Basis: BasisManagedResourceContract,
		Source: "mrc.local-helper", ManagedResourceContractID: "mrc.local-helper"})
	e.register(binding)
	e.probe("provider.local-managed")
	if _, err := e.router.Explain(ctx(), routeRequest("provider.local-managed")); err != nil {
		t.Fatalf("a grounded managed binding must be routeable: %v", err)
	}

	// the accepted managed-resource contract is revoked: the management claim must stop authorising
	if _, err := e.responsibility.SupersedeResponsibilityEvidence(ctx(), "mrc.local-helper",
		"the launch contract was withdrawn"); err != nil {
		t.Fatalf("supersede contract evidence: %v", err)
	}
	decision, err := e.router.Explain(ctx(), routeRequest("provider.local-managed"))
	mustError(t, err, ErrNoEligibleProvider, "stale management grounding")
	exclusion, ok := exclusionFor(decision, "provider.local-managed")
	if !ok || exclusion.Code != ExcludeManagedGrounding {
		t.Fatalf("the exclusion must name invalid management grounding: %+v", decision.Excluded)
	}
	if !strings.Contains(exclusion.Reason, "superseded") {
		t.Fatalf("the reason must name the revocation: %s", exclusion.Reason)
	}
	// and nothing may be dispatched
	if _, _, err := e.router.Turn(ctx(), routeRequest("provider.local-managed"), turnInput()); err == nil {
		t.Fatal("a revoked management grounding must not serve a turn")
	}
	if local.turnCallCount("/chat/completions") != 0 {
		t.Fatal("no turn may be served after the responsibility grant was revoked")
	}
	// re-probing capability does not repair the responsibility question
	e.probe("provider.local-managed")
	if _, err := e.router.Explain(ctx(), routeRequest("provider.local-managed")); !isError(err,
		ErrNoEligibleProvider) {
		t.Fatalf("capability re-observation must not repair a revoked management grant, got %v", err)
	}
}

// TestR1P02CallerVerifiedCapabilityCannotMintVerification is the R1-P0-2 counterexample: neither a
// caller-populated Verified list nor a caller-written probe record may create a routeable "verified"
// capability.
func TestR1P02CallerVerifiedCapabilityCannotMintVerification(t *testing.T) {
	local := newFakeEndpoint(t, "")
	root := t.TempDir()
	registry, err := Open(ctx(), root)
	if err != nil {
		t.Fatalf("open registry: %v", err)
	}
	t.Cleanup(func() { _ = registry.Close() })
	adapters, err := NewAdapterSet(OpenAISDKAdapter{}, CompatAdapter{})
	if err != nil {
		t.Fatalf("adapter set: %v", err)
	}
	router, err := NewRouter(RouterConfig{Registry: registry, Adapters: adapters,
		Credentials: CredentialBoundary{Resolver: EnvResolver{Lookup: func(string) (string, bool) {
			return "unused", true
		}}}})
	if err != nil {
		t.Fatalf("router: %v", err)
	}

	// the caller declares the capabilities as verified without any observation
	declared := localBinding("provider.declared-verified", local)
	declared.Capabilities.Verified = []Capability{CapabilityTurnToolProposal, CapabilityTurnFinalSummary,
		CapabilityStructuredJSON}
	stored, err := registry.RegisterBinding(ctx(), declared)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if len(stored.Capabilities.Verified) != 0 {
		t.Fatalf("a caller claim must not be persisted as verification: %+v", stored.Capabilities)
	}

	decision, err := router.Explain(ctx(), routeRequest("provider.declared-verified"))
	mustError(t, err, ErrNoEligibleProvider, "declared verified without observation")
	exclusion, ok := exclusionFor(decision, "provider.declared-verified")
	if !ok || exclusion.Code != ExcludeCapability {
		t.Fatalf("the exclusion must be a capability failure: %+v", decision.Excluded)
	}

	// a forged public probe record with a fresh timestamp must not change that
	forged, err := registry.RecordProbe(ctx(), ProbeResult{ProviderID: "provider.declared-verified",
		Availability: AvailabilityReachable, VerifiedCapabilities: []Capability{CapabilityTurnToolProposal,
			CapabilityTurnFinalSummary, CapabilityStructuredJSON}})
	if err != nil {
		t.Fatalf("record probe: %v", err)
	}
	if len(forged.VerifiedCapabilities) != 0 || forged.Trusted() {
		t.Fatalf("a public probe record must not carry verification: %+v", forged)
	}
	current, err := registry.CurrentProbe(ctx(), "provider.declared-verified")
	if err != nil || current == nil {
		t.Fatalf("current probe: %+v (%v)", current, err)
	}
	if len(current.VerifiedCapabilities) != 0 || current.Trusted() {
		t.Fatalf("a forged verification must not be durable: %+v", current)
	}
	if _, err := router.Explain(ctx(), routeRequest("provider.declared-verified")); !isError(err,
		ErrNoEligibleProvider) {
		t.Fatalf("a forged probe must not make the provider routeable, got %v", err)
	}
	// zero forbidden network calls: nothing was served, and no observation was even attempted
	if local.callCount("/models") != 0 || local.callCount("/chat/completions") != 0 {
		t.Fatalf("no request may have been sent (models=%d chats=%d)", local.callCount("/models"),
			local.callCount("/chat/completions"))
	}

	// a real bounded observation does verify, and only then is the provider routeable
	probe, err := router.ProbeProvider(ctx(), "provider.declared-verified")
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if probe.FailureClass != ProbeNone || len(probe.VerifiedCapabilities) == 0 {
		t.Fatalf("the real observation must attest capabilities: %+v", probe)
	}
	if !probe.Trusted() || probe.BindingFactID != stored.FactID {
		t.Fatalf("a real observation must be runtime-owned and revision-bound: %+v", probe)
	}
	if _, err := router.Explain(ctx(), routeRequest("provider.declared-verified")); err != nil {
		t.Fatalf("the observed provider must be routeable: %v", err)
	}
	if local.probeCallCount("/models") != 1 || local.probeCallCount("/chat/completions") != 2 {
		t.Fatalf("the observation must be bounded (models=%d probe turns=%d)",
			local.probeCallCount("/models"), local.probeCallCount("/chat/completions"))
	}
	if local.turnCallCount("/chat/completions") != 0 {
		t.Fatal("the observation must not serve a work turn")
	}
}

// TestR1P03ProbeIsBoundToTheExactBindingRevision is the R1-P0-3 counterexample: an endpoint replacement behind
// the same provider id must not inherit the previous endpoint's verification, before or after a restart.
func TestR1P03ProbeIsBoundToTheExactBindingRevision(t *testing.T) {
	endpointA := newFakeEndpoint(t, "")
	endpointB := newFakeEndpoint(t, "")
	e := newEnv(t)
	first := e.register(localBinding("provider.rebound", endpointA))
	e.probe("provider.rebound")

	decision, err := e.router.Explain(ctx(), routeRequest("provider.rebound"))
	if err != nil {
		t.Fatalf("the observed endpoint must be routeable: %v", err)
	}
	if decision.BindingRevision != first.Revision {
		t.Fatalf("the decision must name the admitted revision: %+v", decision)
	}
	response, served, err := e.router.Turn(ctx(), routeRequest("provider.rebound"), turnInput())
	if err != nil || strings.TrimSpace(response.Text) == "" {
		t.Fatalf("turn: %v", err)
	}
	if served.ProviderID != "provider.rebound" || endpointA.turnCallCount("/chat/completions") != 1 {
		t.Fatalf("the observed endpoint must serve the turn: %s", describe(served))
	}

	// replace the deployment behind the same provider identity: a different endpoint, same claim
	replacement := localBinding("provider.rebound", endpointB)
	replacement.Provenance.ConfigDigest = "config:local:replacement"
	second := e.register(replacement)
	if second.Revision != first.Revision+1 {
		t.Fatalf("the replacement must be a new revision: %+v", second)
	}

	// the previous observation must not authorise the new endpoint
	decision, err = e.router.Explain(ctx(), routeRequest("provider.rebound"))
	mustError(t, err, ErrNoEligibleProvider, "replacement inheriting the old observation")
	exclusion, ok := exclusionFor(decision, "provider.rebound")
	if !ok || exclusion.Code != ExcludeProbeStale {
		t.Fatalf("the exclusion must name the stale observation: %+v", decision.Excluded)
	}
	if endpointB.turnCallCount("/chat/completions") != 0 {
		t.Fatal("the unobserved replacement must serve no turn")
	}
	if _, _, err := e.router.Turn(ctx(), routeRequest("provider.rebound"), turnInput()); err == nil {
		t.Fatal("a turn must not be dispatched to an unobserved endpoint")
	}
	if endpointB.turnCallCount("/chat/completions") != 0 {
		t.Fatal("the refused turn must not reach the replacement endpoint")
	}

	// the same holds after a restart
	reopened := e.reopen()
	reopenDecision, err := reopened.router.Explain(ctx(), routeRequest("provider.rebound"))
	mustError(t, err, ErrNoEligibleProvider, "replacement after restart")
	if exclusion, ok := exclusionFor(reopenDecision, "provider.rebound"); !ok ||
		exclusion.Code != ExcludeProbeStale {
		t.Fatalf("the exclusion must survive a restart: %+v", reopenDecision.Excluded)
	}
	if endpointB.turnCallCount("/chat/completions") != 0 {
		t.Fatal("the unobserved replacement must serve no turn after a restart")
	}

	// a real bounded observation of the replacement makes it routeable
	probe := reopened.probe("provider.rebound")
	if probe.BindingRevision != second.Revision || probe.BindingFactID != second.FactID {
		t.Fatalf("the observation must be bound to the new revision: %+v", probe)
	}
	if probe.EndpointHost != endpointB.host() {
		t.Fatalf("the observation must record the endpoint host it observed: %+v", probe)
	}
	reopenedDecision, err := reopened.router.Explain(ctx(), routeRequest("provider.rebound"))
	if err != nil {
		t.Fatalf("the observed replacement must be routeable: %v", err)
	}
	if reopenedDecision.BindingRevision != second.Revision {
		t.Fatalf("the decision must name the new revision: %+v", reopenedDecision)
	}
	if _, _, err := reopened.router.Turn(ctx(), routeRequest("provider.rebound"), turnInput()); err != nil {
		t.Fatalf("turn after the fresh observation: %v", err)
	}
	if endpointB.turnCallCount("/chat/completions") != 1 || endpointA.turnCallCount("/chat/completions") != 1 {
		t.Fatalf("each endpoint must have served exactly its own turn (A=%d B=%d)",
			endpointA.turnCallCount("/chat/completions"), endpointB.turnCallCount("/chat/completions"))
	}
}

// TestR1P04BindingChangeBetweenAdmissionAndDispatch is the R1-P0-4 counterexample: a replacement registered
// between the admission read and the dispatch read must never be executed, and the narrower policy egress that
// admission approved must not be escaped.
func TestR1P04BindingChangeBetweenAdmissionAndDispatch(t *testing.T) {
	endpointA := newFakeEndpoint(t, "")
	endpointB := newFakeEndpoint(t, "")

	// the race seam runs at the read boundary the review named: after admission accepted revision A, and before
	// dispatch confirms it. Whatever the concurrent writer does there, dispatch must not execute it.
	newRaceRouter := func(t *testing.T, e *env, replacement ProviderBinding) *Router {
		t.Helper()
		router, err := NewRouter(RouterConfig{Registry: e.registry, Adapters: e.adapters,
			Credentials: e.credentials,
			BeforeConfirm: func(ctx context.Context) error {
				_, err := e.registry.RegisterBinding(ctx, replacement)
				return err
			},
			Policy: Policy{PinnedProviderID: "provider.race", EgressRequirement: EgressLocalOnly}})
		if err != nil {
			t.Fatalf("router: %v", err)
		}
		return router
	}

	base := func(t *testing.T) *env {
		e := newEnv(t)
		admitted := localBinding("provider.race", endpointA)
		admitted.Provenance.ConfigDigest = "config:race:v1"
		e.register(admitted)
		e.probe("provider.race")
		return e
	}

	t.Run("widened egress and replaced endpoint", func(t *testing.T) {
		e := base(t)
		replacement := localBinding("provider.race", endpointB)
		replacement.Egress = EgressEnterpriseNetwork // wider than the admitted LOCAL_ONLY requirement
		replacement.Provenance.ConfigDigest = "config:race:v2"
		router := newRaceRouter(t, e, replacement)

		// admission itself sees the admitted revision
		decision, err := router.Explain(ctx(), routeRequest("provider.race"))
		if err != nil {
			t.Fatalf("admission must succeed on the admitted revision: %v", err)
		}
		if decision.Egress != EgressLocalOnly {
			t.Fatalf("admission must have approved the narrow egress: %+v", decision)
		}

		// dispatch must refuse instead of executing the unchecked revision
		if _, _, err := router.Turn(ctx(), routeRequest("provider.race"), turnInput()); !isError(err,
			ErrBindingChanged) {
			t.Fatalf("a binding change between admission and dispatch must be refused, got %v", err)
		}
		if endpointB.turnCallCount("/chat/completions") != 0 {
			t.Fatal("the replacement endpoint must receive no request")
		}
		if endpointA.turnCallCount("/chat/completions") != 0 {
			t.Fatal("nothing may be dispatched once the admitted revision is gone")
		}
	})

	t.Run("changed credential reference", func(t *testing.T) {
		e := base(t)
		replacement := localBinding("provider.race", endpointB)
		replacement.Credential = CredentialRef{Kind: CredentialNone, SourceID: "swapped"}
		replacement.Provenance.ConfigDigest = "config:race:v2"
		router := newRaceRouter(t, e, replacement)
		if _, _, err := router.Turn(ctx(), routeRequest("provider.race"), turnInput()); !isError(err,
			ErrBindingChanged) {
			t.Fatalf("a credential change after admission must be refused, got %v", err)
		}
		if endpointB.turnCallCount("/chat/completions") != 0 || endpointA.turnCallCount("/chat/completions") != 0 {
			t.Fatal("no endpoint may be called after a credential change")
		}
	})

	t.Run("changed adapter and class", func(t *testing.T) {
		e := base(t)
		replacement := localBinding("provider.race", endpointB)
		replacement.Class = ClassEnterpriseGateway
		replacement.AdapterID = OpenAISDKAdapterID
		replacement.Transport = TransportOpenAISDK
		replacement.Provenance.ConfigDigest = "config:race:v2"
		router := newRaceRouter(t, e, replacement)
		if _, _, err := router.Turn(ctx(), routeRequest("provider.race"), turnInput()); !isError(err,
			ErrBindingChanged) {
			t.Fatalf("an adapter/class change after admission must be refused, got %v", err)
		}
		if endpointB.turnCallCount("/chat/completions") != 0 || endpointA.turnCallCount("/chat/completions") != 0 {
			t.Fatal("no endpoint may be called after an adapter change")
		}
	})

	t.Run("unchanged binding still dispatches", func(t *testing.T) {
		e := newEnv(t)
		e.register(localBinding("provider.race", endpointA))
		e.probe("provider.race")
		endpointA.setAnswer(answer(true, "the admitted revision served the turn"))
		// the ordinary path: the read seam is not installed at all
		router, err := NewRouter(RouterConfig{Registry: e.registry, Adapters: e.adapters,
			Credentials: e.credentials, Policy: Policy{PinnedProviderID: "provider.race"}})
		if err != nil {
			t.Fatalf("router: %v", err)
		}
		response, decision, err := router.Turn(ctx(), routeRequest("provider.race"), turnInput())
		if err != nil {
			t.Fatalf("an unchanged binding must dispatch: %v", err)
		}
		if decision.ProviderID != "provider.race" || strings.TrimSpace(response.Text) == "" {
			t.Fatalf("the admitted revision must serve: %s", describe(decision))
		}
		if endpointA.turnCallCount("/chat/completions") != 1 {
			t.Fatalf("exactly one turn must have been served: %d", endpointA.turnCallCount("/chat/completions"))
		}
	})
}

// TestR1P05ModelListingIsNotCapability is the R1-P1-5 counterexample: a 200 /models answer with the declared
// model proves availability, never tool/JSON capability.
func TestR1P05ModelListingIsNotCapability(t *testing.T) {
	t.Run("models are listed but the behaviour is not supported", func(t *testing.T) {
		local := newFakeEndpoint(t, "")
		local.setCapable(false)
		e := newEnv(t)
		e.register(localBinding("provider.listing-only", local))

		probe := e.probe("provider.listing-only")
		if probe.FailureClass != ProbeContract {
			t.Fatalf("the observation must report that the required assertions did not hold: %+v", probe)
		}
		if len(probe.VerifiedCapabilities) != 0 || len(probe.Attestations) != 0 {
			t.Fatalf("a model listing must attest no capability: %+v", probe)
		}
		if probe.StatusCode != 200 {
			t.Fatalf("the model listing itself succeeded, so its status must be recorded: %+v", probe)
		}

		decision, err := e.router.Explain(ctx(), routeRequest("provider.listing-only"))
		mustError(t, err, ErrNoEligibleProvider, "model listing without behaviour")
		exclusion, ok := exclusionFor(decision, "provider.listing-only")
		if !ok || exclusion.Code != ExcludeCapability {
			t.Fatalf("the exclusion must be a capability failure: %+v", decision.Excluded)
		}
		if local.turnCallCount("/chat/completions") != 0 {
			t.Fatal("no work turn may be served by an unverified provider")
		}
		// the observation attempts stayed bounded and non-executing
		if local.probeCallCount("/models") != 1 || local.probeCallCount("/chat/completions") != 2 {
			t.Fatalf("the observation must be bounded (models=%d probe turns=%d)",
				local.probeCallCount("/models"), local.probeCallCount("/chat/completions"))
		}
	})

	t.Run("real behaviour is verified by assertion and then routeable", func(t *testing.T) {
		endpoint := newFakeEndpoint(t, "")
		h := newHarness(t, envOptions{}, func(policy *Policy) { policy.PinnedProviderID = "provider.capable" })
		h.env.register(localBinding("provider.capable", endpoint))
		probe := h.env.probe("provider.capable")
		if probe.FailureClass != ProbeNone {
			t.Fatalf("the bounded observation must pass every assertion: %+v", probe)
		}
		attested := map[Capability]string{}
		for _, attestation := range probe.Attestations {
			if strings.TrimSpace(attestation.ObservedBy) == "" ||
				strings.TrimSpace(attestation.ExchangeDigest) == "" {
				t.Fatalf("each attestation must name the observation and its exchange: %+v", attestation)
			}
			attested[attestation.Capability] = attestation.ObservedBy
		}
		for _, capability := range []Capability{CapabilityTurnToolProposal, CapabilityTurnFinalSummary,
			CapabilityStructuredJSON} {
			if _, ok := attested[capability]; !ok {
				t.Fatalf("capability %s must be attested by a bounded observation: %+v", capability,
					probe.Attestations)
			}
		}
		// the observation proposed an action with a synthetic tool, and nothing was executed: the synthetic
		// identity is never declared to a loop and the runtime has no execution path in a probe
		if h.tool.Calls() != 0 {
			t.Fatal("a capability observation must never execute a proposed action")
		}
		history, err := h.loop.ExecutionHistory(ctx(), e2eWorkID)
		if err == nil && len(history) != 0 {
			t.Fatalf("a capability observation must not create an execution: %+v", history)
		}
		// the observed provider is routeable and serves real work turns
		endpoint.setAnswers(
			answer(false, "apply the pipeline change",
				proposal("act-cap", "repo.edit", "res.pipeline", map[string]string{"path": "pipeline.yaml"})),
			answer(true, "the observed provider closed the turn"))
		work := h.registerWork(agentloop.Work{WorkID: "work.pipeline.capable"})
		if _, err := h.loop.RunWork(ctx(), work.WorkID, agentloop.Budget{}); err != nil {
			t.Fatalf("run work: %v", err)
		}
		if h.tool.Calls() != 1 {
			t.Fatalf("the admitted action must execute once: %d", h.tool.Calls())
		}
	})
}

// Responsibilities exposes the accepted responsibility handle this registry checks against (diagnostic).
func (r *Registry) Responsibilities() (*responsibility.Registry, error) {
	if r.responsibility == nil {
		return nil, ErrManagedGroundingMissing
	}
	return r.responsibility, nil
}
