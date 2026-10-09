package provider

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// TP-04 Provider Capability Router acceptance matrix. Each case is a real routing question against real
// invoked local HTTP; the provider boundary owns selection, transport and the credential boundary, and nothing
// else.

// TestTP04Case1CloudSelectedByCapabilityEgressAndCredential: the cloud class is selected because it satisfies
// the declared capability, the egress policy and the credential boundary, and a real adapter invocation proves
// the routing.
func TestTP04Case1CloudSelectedByCapabilityEgressAndCredential(t *testing.T) {
	cloud, base := newFakeTLSEndpoint(t, testToken)
	e := newEnvWith(t, envOptions{base: base})
	e.register(cloudBinding("provider.cloud", cloud, TransportOpenAISDK))
	probe := e.probe("provider.cloud")
	if probe.FailureClass != ProbeNone {
		t.Fatalf("the probe must complete against a real endpoint: %+v", probe)
	}
	cloud.setAnswer(answer(true, "the work is already satisfied by the recorded evidence"))
	response, decision, err := e.router.Turn(ctx(), routeRequest(""), turnInput())
	if err != nil {
		t.Fatalf("turn: %v", err)
	}
	if decision.ProviderID != "provider.cloud" || decision.Class != ClassCloudAPI {
		t.Fatalf("the cloud provider must be selected: %s", describe(decision))
	}
	if !strings.Contains(strings.Join(decision.Reasons, " "), "TURN_TOOL_PROPOSAL") {
		t.Fatalf("the decision must explain the capability match: %s", describe(decision))
	}
	if !strings.Contains(strings.Join(decision.Reasons, " "), "PUBLIC_INTERNET") {
		t.Fatalf("the decision must explain the egress decision: %s", describe(decision))
	}
	if !strings.Contains(decision.CredentialSource, "env:"+keyEnvName) {
		t.Fatalf("the decision must name the credential boundary, never the value: %s", describe(decision))
	}
	turn, err := ParseModelTurn(response.Text, nil)
	if err != nil || !turn.Final {
		t.Fatalf("the bounded response must come from the real endpoint: %+v (%v)", turn, err)
	}
	if cloud.turnCallCount("/chat/completions") != 1 {
		t.Fatalf("exactly one real invocation must have happened: %d", cloud.turnCallCount("/chat/completions"))
	}
	// the probe was also a real invocation
	if cloud.callCount("/models") != 1 {
		t.Fatalf("the capability probe must be a real invocation: %d", cloud.callCount("/models"))
	}
}

// TestTP04Case2EnterpriseGatewayRoutesByPolicyWithStableGoalIdentity: the *same* capability routes to the
// gateway under an explicit policy, and the Goal identity is untouched by the switch.
func TestTP04Case2EnterpriseGatewayRoutesByPolicyWithStableGoalIdentity(t *testing.T) {
	cloud, base := newFakeTLSEndpoint(t, testToken)
	gateway := newFakeEndpoint(t, testToken)
	e := newEnvWith(t, envOptions{base: base})
	e.register(cloudBinding("provider.cloud", cloud, TransportOpenAISDK))
	e.register(gatewayBinding("provider.gateway", gateway, TransportOpenAICompatible))
	e.probe("provider.cloud")
	e.probe("provider.gateway")

	policy := e.policy
	policy.ClassPreference = []Class{ClassEnterpriseGateway, ClassCloudAPI}
	router, err := NewRouter(RouterConfig{Registry: e.registry, Adapters: e.adapters,
		Credentials: e.credentials, Policy: policy, BaseTransport: base})
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	gateway.setAnswer(answer(true, "the gateway closed the turn"))
	response, decision, err := router.Turn(ctx(), routeRequest(""), turnInput())
	if err != nil {
		t.Fatalf("turn: %v", err)
	}
	if decision.ProviderID != "provider.gateway" || decision.Class != ClassEnterpriseGateway {
		t.Fatalf("the explicit policy must select the gateway: %s", describe(decision))
	}
	if decision.Egress != EgressEnterpriseNetwork {
		t.Fatalf("the gateway keeps its own egress boundary: %s", describe(decision))
	}
	if decision.GoalID != "goal-provider" || decision.GoalRevision != 3 {
		t.Fatalf("the goal identity must be unchanged by the class switch: %s", describe(decision))
	}
	if gateway.turnCallCount("/chat/completions") != 1 {
		t.Fatalf("the gateway must have been invoked once: %d", gateway.turnCallCount("/chat/completions"))
	}
	if cloud.turnCallCount("/chat/completions") != 0 {
		t.Fatalf("the cloud endpoint must not have been called: %d", cloud.turnCallCount("/chat/completions"))
	}
	if strings.TrimSpace(response.Text) == "" {
		t.Fatal("the gateway turn must return a bounded answer")
	}
}

// TestTP04Case4FailClosedMatrix: every failing configuration is refused *before* any network action.
func TestTP04Case4FailClosedMatrix(t *testing.T) {
	t.Run("wrong capability", func(t *testing.T) {
		local := newFakeEndpoint(t, "")
		e := newEnv(t)
		e.register(localBinding("provider.local", local)) // no probe => nothing verified
		decision, err := e.router.Explain(ctx(), routeRequest(""))
		mustError(t, err, ErrNoEligibleProvider, "capability mismatch")
		exclusion, ok := exclusionFor(decision, "provider.local")
		if !ok || exclusion.Code != ExcludeCapability {
			t.Fatalf("the exclusion must name the capability: %+v", decision.Excluded)
		}
		if local.turnCallCount("/chat/completions") != 0 {
			t.Fatal("no request may be sent when no provider is eligible")
		}
	})

	t.Run("stale binding", func(t *testing.T) {
		local := newFakeEndpoint(t, "")
		e := newEnv(t)
		e.register(localBinding("provider.local", local))
		if _, err := e.registry.SupersedeBinding(ctx(), "provider.local", "replaced by a newer deployment"); err != nil {
			t.Fatalf("supersede: %v", err)
		}
		decision, err := e.router.Explain(ctx(), routeRequest("provider.local"))
		mustError(t, err, ErrNoEligibleProvider, "stale binding")
		if exclusion, ok := exclusionFor(decision, "provider.local"); !ok || exclusion.Code != ExcludeStale {
			t.Fatalf("the exclusion must name staleness: %+v", decision.Excluded)
		}
		if local.turnCallCount("/chat/completions") != 0 {
			t.Fatal("a superseded binding must never be reused")
		}
	})

	t.Run("unknown lifecycle owner for an operation that needs it", func(t *testing.T) {
		local := newFakeEndpoint(t, "")
		e := newEnv(t)
		binding := localBinding("provider.local", local)
		binding.Owners = replaceOwner(binding.Owners, OwnerFact{Dimension: OwnerLifecycle,
			State: OwnerUnknown, Basis: BasisDeclaration,
			Source: "no accepted lifecycle authority for this runtime"})
		e.register(binding)
		e.probe("provider.local")
		request := routeRequest("")
		request.RequireKnownLifecycleOwner = true
		decision, err := e.router.Explain(ctx(), request)
		mustError(t, err, ErrNoEligibleProvider, "unknown lifecycle owner")
		if exclusion, ok := exclusionFor(decision, "provider.local"); !ok ||
			exclusion.Code != ExcludeLifecycleUnknown {
			t.Fatalf("the exclusion must name the unknown lifecycle owner: %+v", decision.Excluded)
		}
		if local.turnCallCount("/chat/completions") != 0 {
			t.Fatal("nothing may be sent when the required accountability is unknown")
		}
		// the same provider is usable when the operation does not need an accountable runtime owner
		if _, err := e.router.Explain(ctx(), routeRequest("provider.local")); err != nil {
			t.Fatalf("UNKNOWN must stay a legal state for other operations: %v", err)
		}
	})

	t.Run("disallowed egress", func(t *testing.T) {
		cloud, base := newFakeTLSEndpoint(t, testToken)
		local := newFakeEndpoint(t, "")
		e := newEnvWith(t, envOptions{base: base})
		e.register(cloudBinding("provider.cloud", cloud, TransportOpenAISDK))
		e.register(localBinding("provider.local", local))
		e.probe("provider.cloud")
		e.probe("provider.local")
		// the local binding declares a stronger boundary; a policy that forbids anything wider must refuse the
		// public-internet binding and still serve the local one
		policy := e.policy
		policy.EgressRequirement = EgressLocalOnly
		policy.ClassPreference = []Class{ClassCloudAPI, ClassLocalEndpoint}
		router, err := NewRouter(RouterConfig{Registry: e.registry, Adapters: e.adapters,
			Credentials: e.credentials, Policy: policy, BaseTransport: base})
		if err != nil {
			t.Fatalf("router: %v", err)
		}
		decision, err := router.Explain(ctx(), routeRequest("provider.cloud"))
		mustError(t, err, ErrNoEligibleProvider, "egress denial")
		if exclusion, ok := exclusionFor(decision, "provider.cloud"); !ok ||
			exclusion.Code != ExcludeEgress {
			t.Fatalf("the exclusion must name the egress boundary: %+v", decision.Excluded)
		}
		if cloud.turnCallCount("/chat/completions") != 0 {
			t.Fatal("a refused egress must not send anything")
		}
	})

	t.Run("absent credential reference", func(t *testing.T) {
		cloud, base := newFakeTLSEndpoint(t, testToken)
		e := newEnvWith(t, envOptions{base: base, withoutKeyring: true})
		e.register(cloudBinding("provider.cloud", cloud, TransportOpenAISDK))
		e.probe("provider.cloud") // the probe records a credential failure observation, sending nothing
		decision, err := e.router.Explain(ctx(), routeRequest(""))
		mustError(t, err, ErrNoEligibleProvider, "missing credential")
		if exclusion, ok := exclusionFor(decision, "provider.cloud"); !ok ||
			exclusion.Code != ExcludeCredential {
			t.Fatalf("the exclusion must name the credential boundary: %+v", decision.Excluded)
		}
		if cloud.turnCallCount("/chat/completions") != 0 {
			t.Fatal("an unresolvable credential must not send a request")
		}
	})

	t.Run("binding rejected at registration", func(t *testing.T) {
		e := newEnv(t)
		cases := map[string]ProviderBinding{}
		missingBoundary := localBinding("provider.no-boundary", newFakeEndpoint(t, ""))
		missingBoundary.Owners = nil
		cases["missing owner boundary"] = missingBoundary
		badEgress := localBinding("provider.bad-egress", newFakeEndpoint(t, ""))
		badEgress.Egress = EgressPublicInternet
		badEgress.AllowInsecure = true
		cases["public http endpoint"] = badEgress
		hostOutside := localBinding("provider.host-outside", newFakeEndpoint(t, ""))
		hostOutside.AllowedHosts = []string{"other.example"}
		cases["endpoint outside the allowlist"] = hostOutside
		noProvenance := localBinding("provider.no-provenance", newFakeEndpoint(t, ""))
		noProvenance.Provenance = Provenance{}
		cases["missing provenance"] = noProvenance
		idAsURL := localBinding("http://127.0.0.1:1234", newFakeEndpoint(t, ""))
		cases["identity is a URL"] = idAsURL
		secretRef := localBinding("provider.secret-ref", newFakeEndpoint(t, ""))
		secretRef.Credential = CredentialRef{Kind: CredentialEnv, Name: testToken}
		cases["credential reference carries a secret"] = secretRef
		for name, binding := range cases {
			if _, err := e.registry.RegisterBinding(ctx(), binding); !isError(err, ErrInvalidBinding) {
				t.Fatalf("%s must be refused at registration, got %v", name, err)
			}
		}
	})

	t.Run("read-only external call still allowed", func(t *testing.T) {
		// a local endpoint with an UNKNOWN lifecycle owner may still serve a read-only probe: UNKNOWN blocks
		// the operation that needs the authority, not every observation
		local := newFakeEndpoint(t, "")
		e := newEnv(t)
		binding := localBinding("provider.local", local)
		binding.Owners = replaceOwner(binding.Owners, OwnerFact{Dimension: OwnerLifecycle,
			State: OwnerUnknown, Basis: BasisDeclaration,
			Source: "no accepted lifecycle authority for this runtime"})
		e.register(binding)
		probe := e.probe("provider.local")
		if probe.Availability != AvailabilityReachable || probe.FailureClass != ProbeNone {
			t.Fatalf("a read-only capability probe must still be able to run: %+v", probe)
		}
	})
}

// TestTP04Case6FailureClassificationIsReproducible: timeout, cancellation, unavailability, throttling and
// authorization failures are distinguishable, and none of them is reported as success.
func TestTP04Case6FailureClassificationIsReproducible(t *testing.T) {
	t.Run("timeout is retryable", func(t *testing.T) {
		local := newFakeEndpoint(t, "")
		e := newEnv(t)
		binding := localBinding("provider.local", local)
		binding.Timeout = 200 * time.Millisecond
		e.register(binding)
		e.probe("provider.local")
		release := local.setHold()
		defer release()
		_, _, err := e.router.Turn(ctx(), routeRequest("provider.local"), turnInput())
		mustError(t, err, ErrTransportRetryable, "timeout")
		if !strings.Contains(err.Error(), "transport") {
			t.Fatalf("the failure must be a transport failure: %v", err)
		}
	})

	t.Run("cancellation stays cancellation", func(t *testing.T) {
		local := newFakeEndpoint(t, "")
		e := newEnv(t)
		e.register(localBinding("provider.local", local))
		e.probe("provider.local")
		release := local.setHold()
		defer release()
		cancelled, cancel := context.WithCancel(ctx())
		go func() {
			time.Sleep(50 * time.Millisecond)
			cancel()
		}()
		_, _, err := e.router.Turn(cancelled, routeRequest("provider.local"), turnInput())
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("a cancelled turn must report cancellation, got %v", err)
		}
		if isError(err, ErrTransportRetryable) {
			t.Fatal("cancellation must never be classified as a retryable provider failure")
		}
	})

	t.Run("unavailable endpoint is retryable", func(t *testing.T) {
		local := newFakeEndpoint(t, "")
		e := newEnv(t)
		e.register(localBinding("provider.local", local))
		e.probe("provider.local")
		// the endpoint goes away after the probe: the binding is unchanged, the transport is not
		local.server.Close()
		_, _, err := e.router.Turn(ctx(), routeRequest("provider.local"), turnInput())
		mustError(t, err, ErrTransportRetryable, "unavailable endpoint")
	})

	t.Run("throttling and server error are retryable, authorization is not", func(t *testing.T) {
		local := newFakeEndpoint(t, "")
		e := newEnv(t)
		e.register(localBinding("provider.local", local))
		e.probe("provider.local")
		for _, status := range []int{429, 500, 503} {
			local.setStatus(status)
			_, _, err := e.router.Turn(ctx(), routeRequest("provider.local"), turnInput())
			mustError(t, err, ErrTransportRetryable, "status")
		}
		local.setStatus(401)
		_, _, err := e.router.Turn(ctx(), routeRequest("provider.local"), turnInput())
		mustError(t, err, ErrCredentialBoundary, "unauthorized")
		if isError(err, ErrTransportRetryable) {
			t.Fatal("an authorization failure must never be retryable")
		}
		local.setStatus(400)
		_, _, err = e.router.Turn(ctx(), routeRequest("provider.local"), turnInput())
		mustError(t, err, ErrProviderContractViolation, "bad request")
		local.setStatus(0)
	})

	t.Run("malformed answer is a contract violation, never a pass", func(t *testing.T) {
		local := newFakeEndpoint(t, "")
		e := newEnv(t)
		e.register(localBinding("provider.local", local))
		e.probe("provider.local")
		for _, text := range []string{
			"",
			"not json at all",
			`{"final":true,"proposals":[{"action_id":"a","tool_id":"repo.edit"}]}`,
			`{"final":false,"summary":"thinking","proposals":[]}`,
			`{"final":true,"summary":"done","proposals":[],"extra":{"unexpected":true}}`,
		} {
			local.setAnswer(text)
			response, _, err := e.router.Turn(ctx(), routeRequest("provider.local"),
				turnInput(ToolContract{ToolID: "repo.edit", Capability: "MUTATION"}))
			if err != nil {
				t.Fatalf("transport must succeed for %q: %v", text, err)
			}
			if _, err := ParseModelTurn(response.Text, []ToolContract{{ToolID: "repo.edit"}}); err == nil {
				t.Fatalf("the malformed answer %q must be refused", text)
			} else if !isError(err, ErrProviderContractViolation) {
				t.Fatalf("the refusal must be a contract violation for %q: %v", text, err)
			}
		}
		// an undeclared tool is refused even in a well-formed answer
		local.setAnswer(answer(false, "try something else",
			proposal("act-x", "undeclared.tool", "", nil)))
		response, _, err := e.router.Turn(ctx(), routeRequest("provider.local"),
			turnInput(ToolContract{ToolID: "repo.edit", Capability: "MUTATION"}))
		if err != nil {
			t.Fatalf("transport: %v", err)
		}
		if _, err := ParseModelTurn(response.Text, []ToolContract{{ToolID: "repo.edit"}}); err == nil {
			t.Fatal("a proposal naming an undeclared tool must be refused")
		}
	})

	t.Run("probe records capability failure without inventing capability", func(t *testing.T) {
		local := newFakeEndpoint(t, "")
		e := newEnv(t)
		e.register(localBinding("provider.local", local))
		local.setModelsStatus(404)
		probe := e.probe("provider.local")
		if probe.FailureClass != ProbeContract || probe.Availability != AvailabilityReachable {
			t.Fatalf("a failed capability negotiation must be recorded as such: %+v", probe)
		}
		profile, err := e.registry.EffectiveCapabilities(ctx(), localBinding("provider.local", local))
		if err != nil {
			t.Fatalf("effective capabilities: %v", err)
		}
		if len(profile.Verified) != 0 {
			t.Fatalf("a failed probe must verify nothing: %+v", profile)
		}
	})
}

// TestTP04Case5TransportFailureDoesNotChangeIdentityAndUsesOnlyDeclaredFallback proves selection vs fallback:
// a retryable transport failure may move to an *explicitly declared* fallback, which keeps the Goal identity
// and is recorded as a fallback, while a non-retryable failure never falls back.
func TestTP04Case5TransportFailureDoesNotChangeIdentityAndUsesOnlyDeclaredFallback(t *testing.T) {
	primary := newFakeEndpoint(t, "")
	secondary := newFakeEndpoint(t, "")
	e := newEnv(t)
	primaryBinding := localBinding("provider.primary", primary)
	primaryBinding.FallbackProviderIDs = []string{"provider.secondary"}
	e.register(primaryBinding)
	e.register(localBinding("provider.secondary", secondary))
	e.probe("provider.primary")
	e.probe("provider.secondary")

	// a retryable transport failure of the primary releases the declared fallback
	primary.setStatus(503)
	secondary.setAnswer(answer(true, "the fallback closed the turn"))
	policy := e.policy
	policy.AllowFallback = true
	router, err := NewRouter(RouterConfig{Registry: e.registry, Adapters: e.adapters,
		Credentials: e.credentials, Policy: policy, BaseTransport: e.base})
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	response, decision, err := router.Turn(ctx(), routeRequest("provider.primary"), turnInput())
	if err != nil {
		t.Fatalf("fallback turn: %v", err)
	}
	if decision.ProviderID != "provider.secondary" || decision.FallbackFrom != "provider.primary" {
		t.Fatalf("the fallback must be recorded explicitly: %s", describe(decision))
	}
	if decision.GoalID != "goal-provider" || decision.GoalRevision != 3 ||
		decision.ExecutionID != "work.pipeline#1" {
		t.Fatalf("the fallback must not move the goal/execution identity: %s", describe(decision))
	}
	if strings.TrimSpace(response.Text) == "" {
		t.Fatal("the fallback must return the provider answer")
	}
	if !strings.Contains(strings.Join(decision.Reasons, " "), "no external action was replayed") {
		t.Fatalf("the fallback reason must state that nothing was replayed: %s", describe(decision))
	}

	// a non-retryable failure is never answered by a fallback
	primary.setStatus(401)
	secondary.setAnswer(answer(true, "must not be used"))
	if _, _, err := router.Turn(ctx(), routeRequest("provider.primary"), turnInput()); !isError(err,
		ErrCredentialBoundary) {
		t.Fatalf("an authorization failure must be reported, got %v", err)
	}

	// and an undeclared fallback is not used at all
	primary.setStatus(503)
	policy.FallbackProviderIDs = nil
	primaryBindingNoFallback := primaryBinding
	primaryBindingNoFallback.FallbackProviderIDs = nil
	if _, err := e.registry.RegisterBinding(ctx(), primaryBindingNoFallback); err != nil {
		t.Fatalf("re-register without fallback: %v", err)
	}
	// the new revision needs its own bounded observation before it may serve a turn (R1-P0-3)
	primary.setStatus(0)
	e.probe("provider.primary")
	primary.setStatus(503)
	routerNoFallback, err := NewRouter(RouterConfig{Registry: e.registry, Adapters: e.adapters,
		Credentials: e.credentials, Policy: Policy{AllowFallback: true}, BaseTransport: e.base})
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	if _, _, err := routerNoFallback.Turn(ctx(), routeRequest("provider.primary"), turnInput()); !isError(err,
		ErrTransportRetryable) {
		t.Fatalf("without a declared fallback the transport failure must be reported, got %v", err)
	}
	if secondary.turnCallCount("/chat/completions") != 1 {
		t.Fatalf("the undeclared provider must not have been called: %d",
			secondary.turnCallCount("/chat/completions"))
	}
}
