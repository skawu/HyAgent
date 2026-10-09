package provider

import (
	"strings"
	"testing"
)

// TP-25 Provider Runtime Binding: cloud, enterprise gateway and localhost/private endpoints all route through
// one capability router, while the runtime / lifecycle / resource owner of each deployment keeps its own true
// boundary. Endpoint location never changes responsibility.

// TestTP25ThreeClassesRouteAndInvoke proves the minimum vertical slice: three bindings of three classes, each
// selected by capability and policy, each reached by a *real* invoked HTTP turn through its adapter.
func TestTP25ThreeClassesRouteAndInvoke(t *testing.T) {
	cloud, base := newFakeTLSEndpoint(t, testToken)
	gateway := newFakeEndpoint(t, testToken)
	local := newFakeEndpoint(t, "") // a local runtime that needs no credential
	e := newEnvWith(t, envOptions{base: base})

	cloudBindingValue := e.register(cloudBinding("provider.cloud", cloud, TransportOpenAISDK))
	gatewayBindingValue := e.register(gatewayBinding("provider.gateway", gateway,
		TransportOpenAICompatible))
	localBindingValue := e.register(localBinding("provider.local", local))

	// capability negotiation happens through a real bounded call, never by assumption
	for _, providerID := range []string{"provider.cloud", "provider.gateway", "provider.local"} {
		probe := e.probe(providerID)
		if probe.Availability != AvailabilityReachable {
			t.Fatalf("provider %s must be reachable after a real probe: %+v", providerID, probe)
		}
		if probe.FailureClass != ProbeNone {
			t.Fatalf("provider %s probe must complete: %+v", providerID, probe)
		}
		for _, capability := range []Capability{CapabilityTurnToolProposal, CapabilityTurnFinalSummary,
			CapabilityStructuredJSON} {
			if !containsCapability(probe.VerifiedCapabilities, capability) {
				t.Fatalf("provider %s must have verified %s: %+v", providerID, capability, probe)
			}
		}
	}

	tools := []ToolContract{{ToolID: "repo.edit", Capability: "MUTATION", MutationKind: "workspace.edit"}}
	cases := []struct {
		providerID string
		class      Class
		egress     EgressBoundary
		endpoint   *fakeEndpoint
	}{
		{"provider.cloud", ClassCloudAPI, EgressPublicInternet, cloud},
		{"provider.gateway", ClassEnterpriseGateway, EgressEnterpriseNetwork, gateway},
		{"provider.local", ClassLocalEndpoint, EgressLocalOnly, local},
	}
	for _, tc := range cases {
		tc.endpoint.setAnswer(answer(false, "apply the pipeline change",
			proposal("act-edit", "repo.edit", "res.pipeline", map[string]string{"path": "pipeline.yaml"})))

		decision, err := e.router.Explain(ctx(), routeRequest(tc.providerID))
		if err != nil {
			t.Fatalf("%s: explain: %v (%s)", tc.providerID, err, describe(decision))
		}
		if decision.ProviderID != tc.providerID || decision.Class != tc.class {
			t.Fatalf("%s: unexpected decision %s", tc.providerID, describe(decision))
		}
		if decision.GoalID != "goal-provider" || decision.GoalRevision != 3 ||
			decision.WorkID != "work.pipeline" {
			t.Fatalf("%s: the decision must record the goal identity it was made for: %s",
				tc.providerID, describe(decision))
		}
		if decision.Egress != tc.egress {
			t.Fatalf("%s: egress boundary must be the declared one: %s", tc.providerID, describe(decision))
		}

		before := tc.endpoint.turnCallCount("/chat/completions")
		response, served, err := e.router.Turn(ctx(), routeRequest(tc.providerID), turnInput(tools...))
		if err != nil {
			t.Fatalf("%s: turn: %v", tc.providerID, err)
		}
		if served.ProviderID != tc.providerID || served.FallbackFrom != "" {
			t.Fatalf("%s: the turn must be served by the selected provider: %s", tc.providerID,
				describe(served))
		}
		if after := tc.endpoint.turnCallCount("/chat/completions"); after != before+1 {
			t.Fatalf("%s: exactly one real HTTP turn must be invoked, got %d", tc.providerID, after-before)
		}
		turn, err := ParseModelTurn(response.Text, tools)
		if err != nil {
			t.Fatalf("%s: parse: %v", tc.providerID, err)
		}
		if turn.Final || len(turn.Proposals) != 1 || turn.Proposals[0].ToolID != "repo.edit" {
			t.Fatalf("%s: the routed answer must parse into the proposal: %+v", tc.providerID, turn)
		}
		if response.Facts.ProviderID != tc.providerID || response.Facts.Host == "" {
			t.Fatalf("%s: transport facts must name the provider and host: %+v", tc.providerID,
				response.Facts)
		}
	}

	// the credential boundary is exercised for real: the cloud and gateway endpoints required the token, the
	// local endpoint required none
	for _, endpoint := range []*fakeEndpoint{cloud, gateway} {
		requests := endpoint.turnCalls("/chat/completions")
		if len(requests) != 1 {
			t.Fatalf("expected exactly one authenticated turn, got %d", len(requests))
		}
		if requests[0].Authorization != "Bearer "+testToken {
			t.Fatalf("the credential must be presented as a bearer header, got %q", requests[0].Authorization)
		}
	}
	if requests := local.turnCalls("/chat/completions"); len(requests) != 1 ||
		requests[0].Authorization != "" {
		t.Fatalf("a local endpoint that declares no credential must receive no authorization header: %+v",
			requests)
	}

	// and the recorded bindings keep three distinct, explicit responsibility boundaries
	if cloudBindingValue.Managed || gatewayBindingValue.Managed || localBindingValue.Managed {
		t.Fatal("none of the three provider runtimes may be HyAgent-managed by default")
	}
	assertLifecycleParty(t, cloudBindingValue, PartyExternal)
	assertLifecycleParty(t, gatewayBindingValue, PartyEnterprise)
	// a local runtime is operated by whoever started it: the workspace user, not HyAgent
	assertLifecycleParty(t, localBindingValue, PartyUser)
	for _, binding := range []ProviderBinding{cloudBindingValue, gatewayBindingValue, localBindingValue} {
		if _, ok := binding.OwnerFor(OwnerLifecycle); !ok {
			t.Fatalf("provider %s must state the lifecycle owner explicitly", binding.ProviderID)
		}
	}
}

// TestTP25EndpointLocationDoesNotChangeResponsibility proves the central invariant: the same capability routed
// to a cloud endpoint and to a loopback endpoint keeps two different, explicitly recorded ownership stories,
// and the loopback binding is *not* assumed to be HyAgent-managed because HyAgent calls it.
func TestTP25EndpointLocationDoesNotChangeResponsibility(t *testing.T) {
	cloud, base := newFakeTLSEndpoint(t, testToken)
	local := newFakeEndpoint(t, "")
	e := newEnvWith(t, envOptions{base: base})
	cloudValue := e.register(cloudBinding("provider.cloud", cloud, TransportOpenAISDK))
	localValue := e.register(localBinding("provider.local", local))
	e.probe("provider.cloud")
	e.probe("provider.local")

	cloudOwner, _ := cloudValue.OwnerFor(OwnerLifecycle)
	localOwner, _ := localValue.OwnerFor(OwnerLifecycle)
	if cloudOwner.Party == localOwner.Party {
		t.Fatalf("the lifecycle owner must be recorded per deployment, got %s for both", cloudOwner.Party)
	}
	if localOwner.Party == PartyHyAgent || localValue.Managed {
		t.Fatal("a localhost endpoint must never become HyAgent-owned by locality or by being called")
	}
	if localOwner.Basis == BasisEndpointLocation || localOwner.Basis == BasisRelation {
		t.Fatalf("the local lifecycle statement must not rest on locality: %+v", localOwner)
	}

	// both serve the same capability under an explicit class preference, and the decision differs per class
	// while the Goal identity stays identical
	policy := e.policy
	policy.ClassPreference = []Class{ClassLocalEndpoint, ClassCloudAPI}
	router, err := NewRouter(RouterConfig{Registry: e.registry, Adapters: e.adapters,
		Credentials: e.credentials, Policy: policy, BaseTransport: base})
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	request := routeRequest("")
	decision, err := router.Explain(ctx(), request)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if decision.ProviderID != "provider.local" || decision.Class != ClassLocalEndpoint {
		t.Fatalf("the explicit class preference must select the local endpoint: %s", describe(decision))
	}
	if decision.GoalID != request.GoalID || decision.GoalRevision != request.GoalRevision {
		t.Fatalf("capability routing must not move the goal identity: %s", describe(decision))
	}

	policy.ClassPreference = []Class{ClassCloudAPI, ClassLocalEndpoint}
	router, err = NewRouter(RouterConfig{Registry: e.registry, Adapters: e.adapters,
		Credentials: e.credentials, Policy: policy, BaseTransport: base})
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	decision, err = router.Explain(ctx(), request)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if decision.ProviderID != "provider.cloud" || decision.Class != ClassCloudAPI {
		t.Fatalf("the other explicit preference must select the cloud endpoint: %s", describe(decision))
	}
	if decision.GoalID != request.GoalID || decision.GoalRevision != request.GoalRevision {
		t.Fatalf("switching class must not move the goal identity: %s", describe(decision))
	}
}

// TestTP25LocalBindingCannotClaimHyAgentOwnership proves the prohibited-inference encoding: a local endpoint
// binding that declares HyAgent lifecycle ownership without an explicit managed resource contract is rejected,
// and locality/relationship bases are refused outright.
func TestTP25LocalBindingCannotClaimHyAgentOwnership(t *testing.T) {
	local := newFakeEndpoint(t, "")
	e := newEnv(t)

	claiming := localBinding("provider.local-claiming", local)
	claiming.Managed = true
	if _, err := e.registry.RegisterBinding(ctx(), claiming); !isError(err, ErrInvalidBinding) {
		t.Fatalf("managed=true without a contract id or responsibility resource must be refused, got %v", err)
	}

	grounded := localBinding("provider.local-claiming", local)
	grounded.Owners = replaceOwner(grounded.Owners, OwnerFact{Dimension: OwnerLifecycle,
		State: OwnerKnown, Party: PartyHyAgent, Basis: BasisRelation,
		Source: "HyAgent calls this endpoint"})
	if _, err := e.registry.RegisterBinding(ctx(), grounded); !isError(err, ErrInvalidBinding) {
		t.Fatalf("a relationship basis must never ground lifecycle ownership, got %v", err)
	}

	locality := localBinding("provider.local-claiming", local)
	locality.Owners = replaceOwner(locality.Owners, OwnerFact{Dimension: OwnerLifecycle,
		State: OwnerKnown, Party: PartyHyAgent, Basis: BasisEndpointLocation,
		Source: "the endpoint is 127.0.0.1"})
	if _, err := e.registry.RegisterBinding(ctx(), locality); !isError(err, ErrInvalidBinding) {
		t.Fatalf("endpoint locality must never ground lifecycle ownership, got %v", err)
	}

	// a management claim whose owner is really external is refused as well
	external := localBinding("provider.local-claiming", local)
	external.Managed = true
	external.ManagedResourceContractID = "mrc.local-runtime"
	external.Provenance.SourceDocument = testSourceDocument
	if _, err := e.registry.RegisterBinding(ctx(), external); !isError(err, ErrInvalidBinding) {
		t.Fatalf("managed=true needs a grounded lifecycle statement, got %v", err)
	}
}

// TestTP25ManagedLocalRuntimeRequiresResponsibilityEvidence proves the positive direction: a binding may only
// claim HyAgent management when the accepted responsibility registry says so, and the same binding may not
// understate it.
func TestTP25ManagedLocalRuntimeRequiresResponsibilityEvidence(t *testing.T) {
	local := newFakeEndpoint(t, "")
	e := newEnv(t)

	// without any accepted responsibility fact, management cannot be claimed: a self-authored contract id and
	// a self-authored OwnerFact are not a grant (R1-P0-1)
	premature := localBinding("provider.local-managed", local)
	premature.Managed = true
	premature.ResponsibilityResourceID = "res.local-helper"
	premature.ManagedResourceContractID = "mrc.local-helper"
	premature.Owners = replaceOwner(premature.Owners, OwnerFact{Dimension: OwnerLifecycle,
		State: OwnerKnown, Party: PartyHyAgent, Basis: BasisManagedResourceContract,
		Source: "mrc.local-helper", ManagedResourceContractID: "mrc.local-helper"})
	stored, err := e.registry.RegisterBinding(ctx(), premature)
	if !isError(err, ErrManagedGroundingMissing) {
		t.Fatalf("management without an accepted responsibility resource must be refused with a grounding "+
			"failure, got %v (%+v)", err, stored)
	}
	// and nothing durable may exist for the refused claim
	if _, lookupErr := e.registry.CurrentBinding(ctx(), "provider.local-managed"); lookupErr == nil {
		t.Fatal("a refused management claim must not leave a durable binding")
	}
	ids, err := e.registry.ProviderIDs(ctx())
	if err != nil {
		t.Fatalf("index: %v", err)
	}
	for _, id := range ids {
		if id == "provider.local-managed" {
			t.Fatalf("the refused provider must not be in the durable index: %v", ids)
		}
	}

	// now the accepted responsibility path establishes the fact, using real #93 APIs
	registerManagedLocalRuntime(t, e, "res.local-helper", "mrc.local-helper")

	grounded := localBinding("provider.local-managed", local)
	grounded.Managed = true
	grounded.ResponsibilityResourceID = "res.local-helper"
	grounded.ManagedResourceContractID = "mrc.local-helper"
	grounded.Owners = replaceOwner(grounded.Owners, OwnerFact{Dimension: OwnerLifecycle,
		State: OwnerKnown, Party: PartyHyAgent, Basis: BasisManagedResourceContract,
		Source: "mrc.local-helper", ManagedResourceContractID: "mrc.local-helper"})
	groundedStored := e.register(grounded)
	if !groundedStored.Managed {
		t.Fatal("the grounded management claim must be stored")
	}

	// and a binding for the same resource may not deny the accepted fact
	denying := localBinding("provider.local-denying", local)
	denying.ResponsibilityResourceID = "res.local-helper"
	if _, err := e.registry.RegisterBinding(ctx(), denying); !isError(err, ErrInvalidBinding) {
		t.Fatalf("a binding must not contradict the accepted responsibility projection, got %v", err)
	}

	// the recorded boundary stays visible after a restart
	reopened := e.reopen()
	current, err := reopened.registry.CurrentBinding(ctx(), "provider.local-managed")
	if err != nil {
		t.Fatalf("current binding: %v", err)
	}
	if !current.Managed || current.ManagedResourceContractID != "mrc.local-helper" {
		t.Fatalf("the grounded management statement must survive a restart: %+v", current)
	}
	lifecycle, _ := current.OwnerFor(OwnerLifecycle)
	if lifecycle.Party != PartyHyAgent || lifecycle.Basis != BasisManagedResourceContract {
		t.Fatalf("the grounded lifecycle owner must survive a restart: %+v", lifecycle)
	}
}

func assertLifecycleParty(t *testing.T, binding ProviderBinding, want OwnerParty) {
	t.Helper()
	fact, ok := binding.OwnerFor(OwnerLifecycle)
	if !ok {
		t.Fatalf("provider %s must state the lifecycle owner", binding.ProviderID)
	}
	if fact.State != OwnerKnown || fact.Party != want {
		t.Fatalf("provider %s lifecycle owner must be %s/%s, got %+v", binding.ProviderID, OwnerKnown, want,
			fact)
	}
	if strings.TrimSpace(fact.Source) == "" {
		t.Fatalf("provider %s lifecycle statement must cite a source", binding.ProviderID)
	}
}

func replaceOwner(owners []OwnerFact, replacement OwnerFact) []OwnerFact {
	out := make([]OwnerFact, 0, len(owners))
	for _, fact := range owners {
		if fact.Dimension == replacement.Dimension {
			continue
		}
		out = append(out, fact)
	}
	return append(out, replacement)
}
