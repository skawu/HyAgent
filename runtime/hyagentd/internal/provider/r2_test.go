package provider

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// R2 Owner-review counterexamples: the LOCAL_ONLY egress boundary must be decided by the *actual destination
// address*, never by the shape of a host string. No test in this file performs a real internet request: names
// that would resolve publicly are refused before any dial, and every negative asserts that the forbidden
// destination received nothing at all.

// dialRecorder is a programmable dialer that records whether (and where) a connection was actually attempted.
type dialRecorder struct {
	mu       sync.Mutex
	attempts []string
}

func (d *dialRecorder) dial(ctx context.Context, network, address string) (net.Conn, error) {
	d.mu.Lock()
	d.attempts = append(d.attempts, address)
	d.mu.Unlock()
	return (&net.Dialer{}).DialContext(ctx, network, address)
}

func (d *dialRecorder) count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.attempts)
}

func (d *dialRecorder) seen() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]string{}, d.attempts...)
}

// resolverFor returns a resolver seam that answers one host with a fixed address list.
func resolverFor(addresses ...string) func(context.Context, string) ([]netip.Addr, error) {
	return func(_ context.Context, host string) ([]netip.Addr, error) {
		out := make([]netip.Addr, 0, len(addresses))
		for _, address := range addresses {
			addr, err := netip.ParseAddr(address)
			if err != nil {
				return nil, err
			}
			out = append(out, addr)
		}
		return out, nil
	}
}

// localOnlyCandidate builds a LOCAL_ONLY binding candidate for a given endpoint URL. It is deliberately built
// by hand so a test can present a hostile host without needing a live server there.
func localOnlyCandidate(providerID, endpoint string) ProviderBinding {
	return ProviderBinding{
		ProviderID:      providerID,
		Class:           ClassLocalEndpoint,
		AdapterID:       CompatAdapterID,
		DisplayName:     "local runtime endpoint",
		ServiceIdentity: testModel,
		Endpoint:        endpoint,
		Transport:       TransportOpenAICompatible,
		Egress:          EgressLocalOnly,
		AllowedHosts:    []string{hostOf(endpoint)},
		AllowInsecure:   true,
		Credential:      CredentialRef{Kind: CredentialNone},
		Capabilities: CapabilityProfile{Declared: []Capability{CapabilityTurnToolProposal,
			CapabilityTurnFinalSummary, CapabilityStructuredJSON}, Model: testModel},
		Owners: ownerFacts(PartyUser, PartyUser, PartyUser, PartyUser),
		Provenance: Provenance{SourceDocument: testSourceDocument,
			Authority: "docs/technology/technology-selection-v3.md §10", RecordedBy: "operator:test"},
	}
}

// TestR2P01ZoneClassification proves the address classification itself: only parsed loopback/private literals
// and the exact localhost name are inside the local zone, and a name that merely looks like a private address
// is never read as one.
func TestR2P01ZoneClassification(t *testing.T) {
	inside := map[string]Zone{
		"127.0.0.1":        ZoneLoopbackLiteral,
		"127.0.0.53":       ZoneLoopbackLiteral,
		"[::1]":            ZoneLoopbackLiteral,
		"::1":              ZoneLoopbackLiteral,
		"::ffff:127.0.0.1": ZoneLoopbackLiteral,
		"10.0.0.5":         ZonePrivateLiteral,
		"172.16.3.4":       ZonePrivateLiteral,
		"172.31.255.254":   ZonePrivateLiteral,
		"192.168.1.10":     ZonePrivateLiteral,
		"fd00::1":          ZonePrivateLiteral,
		"fc00::1234":       ZonePrivateLiteral,
		"localhost":        ZoneLocalhostName,
		"LOCALHOST":        ZoneLocalhostName,
		"api.localhost":    ZoneLocalhostName,
	}
	for host, want := range inside {
		if got := DestinationZone(host); got != want {
			t.Fatalf("DestinationZone(%q) = %s, want %s", host, got, want)
		}
		if !LocalZoneAllowed(DestinationZone(host)) {
			t.Fatalf("zone of %q must be usable for LOCAL_ONLY", host)
		}
	}

	outside := []string{
		// names that only resemble a private address (the R2-P0-1 defect)
		"10.evil.example", "127.fake.example", "192.168.evil.example", "172.16.evil.example",
		"10.local.example", "172.16.1.1.example",
		// private-looking names whose locality cannot be established
		"model.local", "runtime.local", "attacker.local", "localhost.evil.example", "local",
		// adjacent-but-public literals (a prefix rule would have accepted these)
		"172.15.0.1", "172.32.0.1", "9.255.255.255", "11.0.0.0", "192.169.0.1", "126.255.255.255",
		"128.0.0.1", "10.0.0.256", "010.0.0.1",
		// malformed, partial, octal and hexadecimal forms
		"127.1", "127", "0177.0.0.1", "0x7f.0.0.1", "127.0.0.1.5", "", "   ",
		// addresses that are not bounded local destinations
		"0.0.0.0", "::", "fe80::1", "fe80::1%eth0", "224.0.0.1", "ff02::1", "169.254.10.10",
		// public literals
		"203.0.113.7", "198.51.100.9", "8.8.8.8", "2001:db8::1", "2606:4700::1111",
		"::ffff:8.8.8.8", "::ffff:203.0.113.7",
	}
	for _, host := range outside {
		if zone := DestinationZone(host); LocalZoneAllowed(zone) {
			t.Fatalf("host %q must not be inside the local zone, got %s", host, zone)
		}
	}
}

// TestR2P01RegistrationRejectsNonLocalLocalOnly proves the boundary is enforced before anything is persisted:
// a LOCAL_ONLY binding whose host only looks local is refused, and its endpoint observes zero requests.
func TestR2P01RegistrationRejectsNonLocalLocalOnly(t *testing.T) {
	hostile := []string{
		"http://10.evil.example/v1",
		"http://127.fake.example/v1",
		"http://192.168.evil.example/v1",
		"http://172.16.evil.example/v1",
		"http://runtime.local/v1",
		"http://public.example/v1",
		"http://203.0.113.7/v1",
		"http://[2001:db8::1]/v1",
		"http://[fe80::1]/v1",
		"http://127.1/v1",
		"http://0177.0.0.1/v1",
		"http://0.0.0.0/v1",
	}
	for _, endpoint := range hostile {
		endpoint := endpoint
		t.Run(endpoint, func(t *testing.T) {
			ed := newEnv(t)
			candidate := localOnlyCandidate("provider.hostile", endpoint)
			stored, err := ed.registry.RegisterBinding(ctx(), candidate)
			if !isError(err, ErrInvalidBinding) {
				t.Fatalf("LOCAL_ONLY may not accept %q, got %v (%+v)", endpoint, err, stored)
			}
			if _, lookupErr := ed.registry.CurrentBinding(ctx(), "provider.hostile"); lookupErr == nil {
				t.Fatal("a refused LOCAL_ONLY binding must not be persisted")
			}
			ids, err := ed.registry.ProviderIDs(ctx())
			if err != nil {
				t.Fatalf("index: %v", err)
			}
			if len(ids) != 0 {
				t.Fatalf("a refused binding must not reach the durable index: %v", ids)
			}
			// nothing was probed or served anywhere: probing requires a registered binding
		})
	}
	// the equivalent allowlist-only trick is refused as well: an allowlisted hostile host is still not local
	ed := newEnv(t)
	sneaky := localOnlyCandidate("provider.sneaky", "http://10.evil.example/v1")
	sneaky.AllowedHosts = []string{"10.evil.example", "127.0.0.1"}
	if _, err := ed.registry.RegisterBinding(ctx(), sneaky); !isError(err, ErrInvalidBinding) {
		t.Fatalf("an allowlisted hostile host must still be refused for LOCAL_ONLY, got %v", err)
	}
}

// TestR2P01HonestLocalLiteralsRegisterAndServe proves the legitimate local deployments still work: literal
// loopback/private/ULA addresses are accepted, and a real loopback endpoint serves a bounded turn.
func TestR2P01HonestLocalLiteralsRegisterAndServe(t *testing.T) {
	accepted := []string{
		"http://127.0.0.1:9/v1", "http://127.0.0.53:9/v1", "http://10.0.0.5:9/v1",
		"http://172.16.3.4:9/v1", "http://172.31.255.254:9/v1", "http://192.168.1.10:9/v1",
		"http://[::1]:9/v1", "http://[fd00::1]:9/v1",
	}
	for _, endpoint := range accepted {
		ed := newEnv(t)
		if _, err := ed.registry.RegisterBinding(ctx(), localOnlyCandidate("provider.honest", endpoint)); err != nil {
			t.Fatalf("a literal private/loopback endpoint must be accepted (%s): %v", endpoint, err)
		}
	}

	// behavioural positive: a real loopback endpoint, a real bounded observation and a real work turn
	endpoint := newFakeEndpoint(t, "")
	ed := newEnv(t)
	registered := ed.register(localBinding("provider.local-ipv4", endpoint))
	if DestinationZone(hostOnly(registered.RequestBaseURL())) != ZoneLoopbackLiteral {
		t.Fatalf("the fixture must be a loopback literal: %s", registered.RequestBaseURL())
	}
	if probe := ed.probe("provider.local-ipv4"); probe.FailureClass != ProbeNone {
		t.Fatalf("the bounded observation must pass against a real loopback endpoint: %+v", probe)
	}
	endpoint.setAnswer(answer(true, "served by a real loopback endpoint"))
	response, decision, err := ed.router.Turn(ctx(), routeRequest("provider.local-ipv4"), turnInput())
	if err != nil {
		t.Fatalf("turn: %v", err)
	}
	if decision.ProviderID != "provider.local-ipv4" || strings.TrimSpace(response.Text) == "" {
		t.Fatalf("the loopback endpoint must serve a bounded turn: %s", describe(decision))
	}
	if endpoint.turnCallCount("/chat/completions") != 1 {
		t.Fatalf("exactly one work turn must have been served: %d", endpoint.turnCallCount("/chat/completions"))
	}
}

// TestR2P01IPv6LoopbackServesTurns proves the IPv6 local zone end to end when the host supports it.
func TestR2P01IPv6LoopbackServesTurns(t *testing.T) {
	listener, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Skipf("IPv6 loopback is unavailable on this host: %v", err)
	}
	handlerEndpoint := &fakeEndpoint{models: []string{testModel}, answer: answer(true, "ipv6 loopback")}
	server := httptest.NewUnstartedServer(http.HandlerFunc(handlerEndpoint.serveHTTP))
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
	handlerEndpoint.server = server

	ed := newEnv(t)
	ed.register(localBinding("provider.local-ipv6", handlerEndpoint))
	if probe := ed.probe("provider.local-ipv6"); probe.FailureClass != ProbeNone {
		t.Fatalf("the bounded observation must pass over IPv6 loopback: %+v", probe)
	}
	handlerEndpoint.setAnswer(answer(true, "served over IPv6 loopback"))
	if _, decision, err := ed.router.Turn(ctx(), routeRequest("provider.local-ipv6"), turnInput()); err != nil {
		t.Fatalf("turn over IPv6 loopback: %v", err)
	} else if decision.ProviderID != "provider.local-ipv6" {
		t.Fatalf("unexpected decision: %s", describe(decision))
	}
	if handlerEndpoint.turnCallCount("/chat/completions") != 1 {
		t.Fatalf("exactly one IPv6 turn must have been served: %d",
			handlerEndpoint.turnCallCount("/chat/completions"))
	}
}

// TestR2P02DialTimeZoneCheckBlocksPublicResolution is the core R2 counterexample: the name is accepted (it is
// the exact localhost name), but the address it resolves to decides the zone — and a public address is refused
// before any connection, so no body and no credential can leave.
func TestR2P02DialTimeZoneCheckBlocksPublicResolution(t *testing.T) {
	endpoint := newFakeEndpoint(t, "")

	t.Run("hostname resolves outside the local zone", func(t *testing.T) {
		ed := newEnvWith(t, envOptions{dialPolicy: DialPolicy{
			ResolveAddr: resolverFor("203.0.113.7"),
			DialContext: (&dialRecorder{}).dial,
		}})
		binding := localBinding("provider.rebind", endpoint)
		binding.Endpoint = replaceHost(binding.Endpoint, "localhost")
		binding.BaseURL = ""
		binding.AllowedHosts = []string{hostOf(binding.Endpoint)}
		registered := ed.register(binding)
		if DestinationZone(hostOnly(registered.RequestBaseURL())) != ZoneLocalhostName {
			t.Fatalf("the fixture must exercise the localhost name path: %s", registered.RequestBaseURL())
		}
		probe, err := ed.router.ProbeProvider(ctx(), "provider.rebind")
		if err != nil {
			t.Fatalf("an observation records the refusal instead of failing the call: %v", err)
		}
		if probe.FailureClass != ProbeEgress {
			t.Fatalf("a public resolution must be recorded as an egress refusal, got %+v", probe)
		}
		if !strings.Contains(probe.Detail, "LOCAL_ONLY") {
			t.Fatalf("the refusal must name the boundary: %s", probe.Detail)
		}
		if ed.dials() != 0 {
			t.Fatalf("no connection may be attempted: %v", ed.dialAddresses())
		}
		if endpoint.callCount("/models") != 0 || endpoint.callCount("/chat/completions") != 0 {
			t.Fatal("the forbidden destination must receive nothing")
		}
	})

	t.Run("rebinding to a public address is refused", func(t *testing.T) {
		recorder := &dialRecorder{}
		ed := newEnvWith(t, envOptions{dialPolicy: DialPolicy{
			ResolveAddr: resolverFor("127.0.0.1", "203.0.113.7"),
			DialContext: recorder.dial,
		}})
		binding := localBinding("provider.rebind", endpoint)
		binding.Endpoint = replaceHost(binding.Endpoint, "localhost")
		binding.BaseURL = ""
		binding.AllowedHosts = []string{hostOf(binding.Endpoint)}
		ed.register(binding)
		probe, err := ed.router.ProbeProvider(ctx(), "provider.rebind")
		if err != nil {
			t.Fatalf("observation: %v", err)
		}
		if probe.FailureClass != ProbeEgress {
			t.Fatalf("a name that resolves to any non-local address must be refused, got %+v", probe)
		}
		if recorder.count() != 0 {
			t.Fatalf("no connection may be attempted: %v", recorder.seen())
		}
		if endpoint.callCount("/models") != 0 || endpoint.callCount("/chat/completions") != 0 {
			t.Fatal("the forbidden destination must receive nothing")
		}
	})

	t.Run("the same seam allows a loopback resolution", func(t *testing.T) {
		recorder := &dialRecorder{}
		ed := newEnvWith(t, envOptions{dialPolicy: DialPolicy{
			ResolveAddr: resolverFor("127.0.0.1"),
			DialContext: recorder.dial,
		}})
		binding := localBinding("provider.rebind", endpoint)
		binding.Endpoint = replaceHost(binding.Endpoint, "localhost")
		binding.BaseURL = ""
		binding.AllowedHosts = []string{hostOf(binding.Endpoint)}
		ed.register(binding)
		probe, err := ed.router.ProbeProvider(ctx(), "provider.rebind")
		if err != nil {
			t.Fatalf("a loopback resolution must be allowed: %v", err)
		}
		if probe.FailureClass != ProbeNone {
			t.Fatalf("the bounded observation must pass: %+v", probe)
		}
		if recorder.count() == 0 {
			t.Fatal("the allowed destination must actually be dialled")
		}
		for _, address := range recorder.seen() {
			if host, _, err := net.SplitHostPort(address); err != nil || host != "127.0.0.1" {
				t.Fatalf("only the validated loopback address may be dialled, got %q", address)
			}
		}
		endpoint.setAnswer(answer(true, "served through the validated loopback address"))
		if _, _, err := ed.router.Turn(ctx(), routeRequest("provider.rebind"), turnInput()); err != nil {
			t.Fatalf("turn: %v", err)
		}
		if endpoint.turnCallCount("/chat/completions") != 1 {
			t.Fatalf("exactly one work turn must be served: %d", endpoint.turnCallCount("/chat/completions"))
		}
	})

	t.Run("a forged request URL is refused before dialling", func(t *testing.T) {
		recorder := &dialRecorder{}
		ed := newEnvWith(t, envOptions{dialPolicy: DialPolicy{ResolveAddr: resolverFor("127.0.0.1"),
			DialContext: recorder.dial}})
		ed.register(localBinding("provider.rebind", endpoint))
		client, err := NewBoundedClientWithTransport(localOnlyCandidate("provider.rebind", endpoint.url()),
			DefaultTurnTimeout, nil, DialPolicy{ResolveAddr: resolverFor("127.0.0.1"), DialContext: recorder.dial})
		if err != nil {
			t.Fatalf("client: %v", err)
		}
		request, err := http.NewRequestWithContext(ctx(), http.MethodGet, "http://203.0.113.7/v1/models", nil)
		if err != nil {
			t.Fatalf("request: %v", err)
		}
		if _, err := client.Do(request); !isError(err, ErrEgressDenied) {
			t.Fatalf("an out-of-boundary request must be refused, got %v", err)
		}
		if recorder.count() != 0 {
			t.Fatalf("no connection may be attempted: %v", recorder.seen())
		}
	})
}

// TestR2P02OpaqueTransportCannotClaimLocalOnly proves an unverifiable transport is refused rather than
// presented as safe.
func TestR2P02OpaqueTransportCannotClaimLocalOnly(t *testing.T) {
	endpoint := newFakeEndpoint(t, "")
	binding := localBinding("provider.opaque", endpoint)
	if _, err := NewBoundedClientWithTransport(binding, DefaultTurnTimeout, &opaqueTransport{},
		DialPolicy{}); !isError(err, ErrEgressDenied) {
		t.Fatalf("an opaque transport cannot establish the local zone and must be refused, got %v", err)
	}
	// a plain *http.Transport is accepted, and the zone rule still applies
	if _, err := NewBoundedClientWithTransport(binding, DefaultTurnTimeout, &http.Transport{},
		DialPolicy{}); err != nil {
		t.Fatalf("an *http.Transport can be guarded and must be accepted: %v", err)
	}
}

// TestR2P02EnterpriseGatewayClassIsNotEgressZone keeps the provider class and the network zone separate.
func TestR2P02EnterpriseGatewayClassIsNotEgressZone(t *testing.T) {
	endpoint := newFakeEndpoint(t, "")
	ed := newEnv(t)

	// a gateway-class binding over a loopback endpoint with an enterprise boundary is legitimate: the class is
	// about the deployment, the egress boundary is about the network zone
	gateway := gatewayBinding("provider.gateway-loopback", endpoint, TransportOpenAICompatible)
	gateway.Endpoint = replaceHost(gateway.Endpoint, "127.0.0.1")
	gateway.BaseURL = ""
	gateway.AllowedHosts = []string{hostOf(gateway.Endpoint)}
	registered := ed.register(gateway)
	if registered.Class != ClassEnterpriseGateway || registered.Egress != EgressEnterpriseNetwork {
		t.Fatalf("class and egress must be preserved independently: %+v", registered)
	}
	if probe := ed.probe("provider.gateway-loopback"); probe.FailureClass != ProbeNone {
		t.Fatalf("the gateway binding must be observable: %+v", probe)
	}
	if _, err := ed.router.Explain(ctx(), routeRequest("provider.gateway-loopback")); err != nil {
		t.Fatalf("the gateway binding must be routeable: %v", err)
	}

	// the same class may not claim LOCAL_ONLY for a public literal
	hostile := gatewayBinding("provider.gateway-hostile", endpoint, TransportOpenAICompatible)
	hostile.Endpoint = "http://203.0.113.7/v1"
	hostile.BaseURL = ""
	hostile.AllowedHosts = []string{"203.0.113.7"}
	hostile.Egress = EgressLocalOnly
	if _, err := ed.registry.RegisterBinding(ctx(), hostile); !isError(err, ErrInvalidBinding) {
		t.Fatalf("a public literal must not be accepted as LOCAL_ONLY, got %v", err)
	}
}

// TestR2P02TransportFactsStayHonest proves the failure taxonomy of an egress denial: it is not retryable, and
// it is decided before any request is transmitted.
func TestR2P02TransportFactsStayHonest(t *testing.T) {
	endpoint := newFakeEndpoint(t, "")
	recorder := &dialRecorder{}
	ed := newEnvWith(t, envOptions{dialPolicy: DialPolicy{ResolveAddr: resolverFor("198.51.100.9"),
		DialContext: recorder.dial}})
	binding := localBinding("provider.taxonomy", endpoint)
	binding.Endpoint = replaceHost(binding.Endpoint, "localhost")
	binding.BaseURL = ""
	binding.AllowedHosts = []string{hostOf(binding.Endpoint)}
	ed.register(binding)

	// the observation records the refusal and never dials
	probe, err := ed.router.ProbeProvider(ctx(), "provider.taxonomy")
	if err != nil {
		t.Fatalf("observation: %v", err)
	}
	if probe.FailureClass != ProbeEgress {
		t.Fatalf("expected an egress refusal observation, got %+v", probe)
	}
	if recorder.count() != 0 {
		t.Fatalf("nothing may be dialled: %v", recorder.seen())
	}

	// the transport-level taxonomy: an egress denial is not retryable and is not a credential problem, and the
	// request is refused before any body leaves
	recorder2 := &dialRecorder{}
	client, err := NewBoundedClientWithTransport(localOnlyCandidate("provider.taxonomy", endpoint.url()),
		DefaultTurnTimeout, nil, DialPolicy{ResolveAddr: resolverFor("198.51.100.9"),
			DialContext: recorder2.dial})
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	request, err := http.NewRequestWithContext(ctx(), http.MethodPost,
		replaceHost(endpoint.url(), "localhost")+"/chat/completions", strings.NewReader(`{"model":"x"}`))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if _, err := client.Do(request); !isError(err, ErrEgressDenied) {
		t.Fatalf("expected an egress denial, got %v", err)
	} else if isError(err, ErrTransportRetryable) || isError(err, ErrCredentialBoundary) {
		t.Fatalf("an egress denial must not be reported as retryable or as a credential problem: %v", err)
	}
	if recorder2.count() != 0 {
		t.Fatalf("nothing may be dialled: %v", recorder2.seen())
	}
	if endpoint.turnCallCount("/chat/completions") != 0 || endpoint.probeCallCount("/chat/completions") != 0 {
		t.Fatal("the forbidden destination must not receive a request body")
	}
}

// opaqueTransport is a RoundTripper that decides its own destination: the local zone cannot be enforced
// through it.
type opaqueTransport struct{ calls int }

func (o *opaqueTransport) RoundTrip(*http.Request) (*http.Response, error) {
	o.calls++
	return nil, ErrEgressDenied
}

// hostOnly returns the hostname part of a URL (brackets of an IPv6 literal removed).
func hostOnly(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return parsed.Hostname()
}

// replaceHost rewrites the host of a URL while preserving its scheme, port and path.
func replaceHost(raw, host string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if port := parsed.Port(); port != "" {
		parsed.Host = net.JoinHostPort(host, port)
	} else {
		parsed.Host = host
	}
	return parsed.String()
}
