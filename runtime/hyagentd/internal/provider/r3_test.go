package provider

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

// R3 Owner-review counterexample: an HTTPS LOCAL_ONLY request must pass the zoned dial, and an injected
// *http.Transport must not be able to dispatch around it through DialTLSContext, the deprecated DialTLS, a
// custom TLSNextProto handler or a proxy. No test here performs a real internet request: an unsafe
// configuration is refused before dispatch, and every negative asserts that the TLS endpoint received nothing.

// httpsLocalOnlyCandidate builds a LOCAL_ONLY binding for an https endpoint. TLS uses the default scheme rule,
// so AllowInsecure stays false: a local HTTPS boundary must keep plain-http off as well.
func httpsLocalOnlyCandidate(providerID, endpoint string) ProviderBinding {
	candidate := localOnlyCandidate(providerID, endpoint)
	candidate.AllowInsecure = false
	return candidate
}

// tlsRootPool returns a pool trusting exactly one test server certificate, so a positive case proves TLS still
// works without disabling verification.
func tlsRootPool(server *httptest.Server) *x509.CertPool {
	pool := x509.NewCertPool()
	pool.AddCert(server.Certificate())
	return pool
}

// TestR3P01UnsafeHTTPSHooksAreRefused proves that a LOCAL_ONLY transport which could dispatch outside the
// zoned dial is refused rather than silently accepted, and that the hook never runs.
func TestR3P01UnsafeHTTPSHooksAreRefused(t *testing.T) {
	endpoint, _ := newFakeTLSEndpoint(t, "")
	httpsEndpoint := endpoint.url()

	var dialTLSCalls, dialTLContextCalls int32
	cases := []struct {
		name string
		base *http.Transport
		call func() int32
	}{
		{
			name: "DialTLSContext",
			base: &http.Transport{DialTLSContext: func(_ context.Context, _, _ string) (net.Conn, error) {
				atomic.AddInt32(&dialTLContextCalls, 1)
				return nil, ErrEgressDenied
			}},
			call: func() int32 { return atomic.LoadInt32(&dialTLContextCalls) },
		},
		{
			name: "DialTLS (deprecated)",
			base: &http.Transport{DialTLS: func(_, _ string) (net.Conn, error) {
				atomic.AddInt32(&dialTLSCalls, 1)
				return nil, ErrEgressDenied
			}},
			call: func() int32 { return atomic.LoadInt32(&dialTLSCalls) },
		},
		{
			name: "TLSNextProto handler",
			base: &http.Transport{TLSNextProto: map[string]func(string, *tls.Conn) http.RoundTripper{
				"h3-probe": func(string, *tls.Conn) http.RoundTripper { return nil },
			}},
			call: func() int32 { return 0 },
		},
		{
			name: "proxy configured",
			base: &http.Transport{Proxy: http.ProxyURL(&url.URL{Scheme: "http", Host: "proxy.example:3128"})},
			call: func() int32 { return 0 },
		},
		{
			name: "TLS verification disabled",
			base: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
			call: func() int32 { return 0 },
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			recorder := &dialRecorder{}
			binding := httpsLocalOnlyCandidate("provider.https-hook", httpsEndpoint)
			if _, err := NewBoundedClientWithTransport(binding, DefaultTurnTimeout, tc.base,
				DialPolicy{DialContext: recorder.dial}); !isError(err, ErrEgressDenied) {
				t.Fatalf("an unsafe LOCAL_ONLY transport must be refused, got %v", err)
			}
			if calls := tc.call(); calls != 0 {
				t.Fatalf("the inherited hook must never run, got %d call(s)", calls)
			}
			if recorder.count() != 0 {
				t.Fatalf("nothing may be dialled: %v", recorder.seen())
			}
			if endpoint.callCount("/models") != 0 || endpoint.callCount("/chat/completions") != 0 {
				t.Fatal("the endpoint must receive nothing")
			}

			// the same refusal must hold on the routing path, where the transport is supplied by configuration
			env := newEnvWith(t, envOptions{base: tc.base, dialRecorder: recorder,
				dialPolicy: DialPolicy{DialContext: recorder.dial}})
			env.register(binding)
			probe, err := env.router.ProbeProvider(ctx(), "provider.https-hook")
			if !isError(err, ErrEgressDenied) {
				t.Fatalf("the route path must refuse the unsafe transport, got %v (%+v)", err, probe)
			}
			if calls := tc.call(); calls != 0 {
				t.Fatalf("the inherited hook must not run on the route path either, got %d call(s)", calls)
			}
			if recorder.count() != 0 {
				t.Fatalf("no connection may be attempted through the route path: %v", recorder.seen())
			}
			if endpoint.callCount("/models") != 0 || endpoint.callCount("/chat/completions") != 0 {
				t.Fatal("no observation, credential or body may reach the endpoint")
			}
			// and no work turn may be dispatched either
			if _, _, err := env.router.Turn(ctx(), routeRequest("provider.https-hook"), turnInput()); err == nil {
				t.Fatal("a work turn must not be dispatched through an unsafe transport")
			}
			if endpoint.turnCallCount("/chat/completions") != 0 {
				t.Fatal("the endpoint must serve no work turn")
			}
		})
	}
}

// TestR3P01HTTPSZoneCheckBlocksPublicResolution proves the HTTPS path uses the same zoned dial as HTTP: a
// public or mixed resolution is refused before any connection, so no body and no credential can leave.
func TestR3P01HTTPSZoneCheckBlocksPublicResolution(t *testing.T) {
	endpoint, _ := newFakeTLSEndpoint(t, testToken)

	t.Run("public resolution over HTTPS", func(t *testing.T) {
		recorder := &dialRecorder{}
		binding := httpsLocalOnlyCandidate("provider.https-rebind",
			replaceScheme(endpoint.url(), "https", "localhost"))
		client, err := NewBoundedClientWithTransport(binding, DefaultTurnTimeout, nil,
			DialPolicy{ResolveAddr: resolverFor("203.0.113.7"), DialContext: recorder.dial})
		if err != nil {
			t.Fatalf("client: %v", err)
		}
		request, err := http.NewRequestWithContext(ctx(), http.MethodPost,
			replaceScheme(endpoint.url(), "https", "localhost")+"/chat/completions",
			strings.NewReader(`{"model":"x","messages":[]}`))
		if err != nil {
			t.Fatalf("request: %v", err)
		}
		// a credential and a body are attached: neither may leave the zone
		request.Header.Set("Authorization", "Bearer "+testToken)
		request.Header.Set("Content-Type", "application/json")
		if _, err := client.Do(request); !isError(err, ErrEgressDenied) {
			t.Fatalf("a public resolution must be refused over HTTPS, got %v", err)
		}
		if recorder.count() != 0 {
			t.Fatalf("no connection may be attempted: %v", recorder.seen())
		}
		if endpoint.callCount("/models") != 0 || endpoint.callCount("/chat/completions") != 0 {
			t.Fatal("the forbidden destination must receive nothing")
		}
	})

	t.Run("mixed rebinding over HTTPS", func(t *testing.T) {
		recorder := &dialRecorder{}
		binding := httpsLocalOnlyCandidate("provider.https-rebind",
			replaceScheme(endpoint.url(), "https", "localhost"))
		client, err := NewBoundedClientWithTransport(binding, DefaultTurnTimeout, nil,
			DialPolicy{ResolveAddr: resolverFor("127.0.0.1", "203.0.113.7"), DialContext: recorder.dial})
		if err != nil {
			t.Fatalf("client: %v", err)
		}
		request, err := http.NewRequestWithContext(ctx(), http.MethodGet,
			replaceScheme(endpoint.url(), "https", "localhost")+"/models", nil)
		if err != nil {
			t.Fatalf("request: %v", err)
		}
		if _, err := client.Do(request); !isError(err, ErrEgressDenied) {
			t.Fatalf("a mixed resolution must be refused over HTTPS, got %v", err)
		}
		if recorder.count() != 0 {
			t.Fatalf("no connection may be attempted: %v", recorder.seen())
		}
		if endpoint.callCount("/models") != 0 || endpoint.callCount("/chat/completions") != 0 {
			t.Fatal("the forbidden destination must receive nothing")
		}
	})

	t.Run("observation records the HTTPS refusal", func(t *testing.T) {
		recorder := &dialRecorder{}
		env := newEnvWith(t, envOptions{
			dialRecorder: recorder,
			dialPolicy:   DialPolicy{ResolveAddr: resolverFor("198.51.100.9"), DialContext: recorder.dial},
		})
		binding := httpsLocalOnlyCandidate("provider.https-rebind",
			replaceScheme(endpoint.url(), "https", "localhost"))
		env.register(binding)
		probe, err := env.router.ProbeProvider(ctx(), "provider.https-rebind")
		if err != nil {
			t.Fatalf("observation: %v", err)
		}
		if probe.FailureClass != ProbeEgress {
			t.Fatalf("the HTTPS refusal must be recorded as an egress refusal: %+v", probe)
		}
		if recorder.count() != 0 {
			t.Fatalf("no connection may be attempted: %v", recorder.seen())
		}
		if endpoint.callCount("/models") != 0 || endpoint.callCount("/chat/completions") != 0 {
			t.Fatal("the forbidden destination must receive nothing")
		}
	})
}

// TestR3P01RealLocalHTTPSWorksThroughTheZonedDial is the positive half: a real local HTTPS endpoint with an
// explicit trusted root still verifies through the guarded dial, and the observation plus one work turn
// function over TLS.
func TestR3P01RealLocalHTTPSWorksThroughTheZonedDial(t *testing.T) {
	endpoint, _ := newFakeTLSEndpoint(t, testToken)
	recorder := &dialRecorder{}
	base := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: tlsRootPool(endpoint.server)}}

	env := newEnvWith(t, envOptions{base: base, dialRecorder: recorder,
		dialPolicy: DialPolicy{DialContext: recorder.dial}})
	binding := httpsLocalOnlyCandidate("provider.local-https", endpoint.url())
	// a real credential reference, so the positive case proves the credential travels over the guarded TLS path
	binding.Credential = CredentialRef{Kind: CredentialEnv, Name: keyEnvName, SourceID: "workspace:test"}
	registered := env.register(binding)
	if registered.Egress != EgressLocalOnly || registered.AllowInsecure {
		t.Fatalf("the fixture must exercise a strict LOCAL_ONLY HTTPS binding: %+v", registered)
	}

	probe := env.probe("provider.local-https")
	if probe.FailureClass != ProbeNone {
		t.Fatalf("the bounded observation must pass over local HTTPS: %+v", probe)
	}
	if len(probe.VerifiedCapabilities) == 0 || len(probe.Attestations) == 0 {
		t.Fatalf("the observation must attest capabilities over HTTPS: %+v", probe)
	}
	if endpoint.probeCallCount("/models") != 1 || endpoint.probeCallCount("/chat/completions") != 2 {
		t.Fatalf("the observation must be bounded over HTTPS (models=%d probe turns=%d)",
			endpoint.probeCallCount("/models"), endpoint.probeCallCount("/chat/completions"))
	}

	// the guarded dial is the only path: every connection used the validated loopback literal
	if recorder.count() == 0 {
		t.Fatal("the guarded dial must actually be used for local HTTPS")
	}
	for _, address := range recorder.seen() {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			t.Fatalf("unexpected dial address %q: %v", address, err)
		}
		if host != "127.0.0.1" {
			t.Fatalf("only the validated loopback address may be dialled, got %q", address)
		}
	}

	endpoint.setAnswer(answer(true, "served over local HTTPS through the zoned dial"))
	response, decision, err := env.router.Turn(ctx(), routeRequest("provider.local-https"), turnInput())
	if err != nil {
		t.Fatalf("turn over local HTTPS: %v", err)
	}
	if decision.ProviderID != "provider.local-https" || decision.Egress != EgressLocalOnly {
		t.Fatalf("unexpected decision: %s", describe(decision))
	}
	if strings.TrimSpace(response.Text) == "" {
		t.Fatal("the local HTTPS endpoint must return the answer")
	}
	if endpoint.turnCallCount("/chat/completions") != 1 {
		t.Fatalf("exactly one work turn must be served over HTTPS: %d",
			endpoint.turnCallCount("/chat/completions"))
	}
	turns := endpoint.turnCalls("/chat/completions")
	if len(turns) != 1 || turns[0].Authorization != "Bearer "+testToken {
		t.Fatalf("the credential must be presented over the guarded HTTPS path: %+v", turns)
	}
}

// TestR3P01SafeLocalTransportConfigurationIsStillAccepted proves the fix does not over-refuse: a transport that
// carries only destination-neutral configuration (trust roots, limits) is accepted and guarded.
func TestR3P01SafeLocalTransportConfigurationIsStillAccepted(t *testing.T) {
	endpoint, _ := newFakeTLSEndpoint(t, "")
	safe := &http.Transport{
		TLSClientConfig:     &tls.Config{RootCAs: tlsRootPool(endpoint.server)},
		MaxIdleConns:        7,
		MaxIdleConnsPerHost: 3,
		ForceAttemptHTTP2:   true,
	}
	client, err := NewBoundedClientWithTransport(httpsLocalOnlyCandidate("provider.https-safe",
		endpoint.url()), DefaultTurnTimeout, safe, DialPolicy{})
	if err != nil {
		t.Fatalf("a destination-neutral transport configuration must be accepted: %v", err)
	}
	if client == nil {
		t.Fatal("a client must be returned")
	}
	// the guarded transport is freshly built: no inherited dispatch hook survives on it
	guard, ok := client.Transport.(*egressGuard)
	if !ok {
		t.Fatalf("the client must be guarded, got %T", client.Transport)
	}
	zoned, ok := guard.base.(*http.Transport)
	if !ok {
		t.Fatalf("LOCAL_ONLY must use a concrete zoned transport, got %T", guard.base)
	}
	if zoned.Proxy != nil || zoned.DialTLSContext != nil || zoned.DialTLS != nil || zoned.TLSNextProto != nil ||
		zoned.Dial != nil {
		t.Fatalf("the zoned transport must carry no dispatch hook: proxy=%v dialTLS=%v dialTLSContext=%v "+
			"tlsNextProto=%v dial=%v", zoned.Proxy != nil, zoned.DialTLS != nil, zoned.DialTLSContext != nil,
			zoned.TLSNextProto != nil, zoned.Dial != nil)
	}
	if zoned.TLSClientConfig == nil || zoned.TLSClientConfig.RootCAs == nil {
		t.Fatal("the explicit trust roots of a safe configuration must be preserved")
	}
	if zoned.MaxIdleConnsPerHost != 3 {
		t.Fatalf("destination-neutral limits must be preserved, got %d", zoned.MaxIdleConnsPerHost)
	}
}

// replaceScheme rewrites the scheme and host of a URL, preserving its port and path.
func replaceScheme(raw, scheme, host string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	parsed.Scheme = scheme
	if port := parsed.Port(); port != "" {
		parsed.Host = net.JoinHostPort(host, port)
	} else {
		parsed.Host = host
	}
	return parsed.String()
}
