package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// Deterministic fixtures for the provider boundary tests. Every test drives real invoked local HTTP: a
// scripted struct is never accepted as transport evidence.

const (
	// testToken is deliberately secret-shaped so redaction can be proven.
	testToken = "sk-testtoken-0123456789abcdefghijklmnopqrstuvwxyz"
	// keyEnvName is the environment variable name used as the credential reference.
	keyEnvName = "HYAGENT_TEST_PROVIDER_KEY"
	// testModel is the declared model identity used by the fixtures.
	testModel = "hyagent-test-model"
	// testSourceDocument is the accepted authority the deterministic ownership statements cite.
	testSourceDocument = "docs/technology/technology-selection-v3.md"
)

func ctx() context.Context { return context.Background() }

// recordedRequest is one request a fake endpoint actually received.
type recordedRequest struct {
	Method        string
	Path          string
	Authorization string
	HasToken      bool
	Body          []byte
	// IsProbe marks a bounded capability observation (R1-P1-5), so a test can distinguish "the runtime probed"
	// from "the runtime served a work turn".
	IsProbe bool
}

// fakeEndpoint is a real HTTP endpoint. It records what it received and answers the OpenAI-compatible
// surface so both adapters can be exercised through the same transport.
type fakeEndpoint struct {
	mu sync.Mutex
	// serve sets the current answer for /chat/completions.
	answer string
	// answers, when non-empty, is consumed one answer per turn before answer is reused.
	answers []string
	// status forces a status code for /chat/completions when non-zero.
	status int
	// models is the model catalogue /v1/models reports.
	models []string
	// token, when set, is required on every request.
	token string
	// modelsStatus forces a status code for /v1/models when non-zero.
	modelsStatus int
	// capable false means the endpoint lists models but does not satisfy the bounded capability observations.
	capable *bool
	// hold, when set, makes the endpoint wait until it is closed or the caller cancels.
	hold     chan struct{}
	requests []recordedRequest
	server   *httptest.Server
}

// setCapable controls whether the endpoint satisfies the bounded capability observations. A non-capable
// endpoint still answers /models with 200 and the declared model (R1-P1-5 counterexample).
func (f *fakeEndpoint) setCapable(capable bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.capable = &capable
}

func (f *fakeEndpoint) isCapable() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.capable == nil || *f.capable
}

// probeAnswer renders the answer of one bounded capability observation, or reports that the request is not a
// probe observation.
func (f *fakeEndpoint) probeAnswer(body []byte) (string, bool) {
	text := string(body)
	if !strings.Contains(text, "HYAGENT-CAPABILITY-PROBE") {
		return "", false
	}
	if !f.isCapable() {
		// the endpoint lists models but cannot satisfy the required answer shape
		return "I am not able to answer with the required structure.", true
	}
	if strings.Contains(text, ProbeSyntheticToolID) {
		return answer(false, "schema probe", proposal("probe-1", ProbeSyntheticToolID, "", nil)), true
	}
	return answer(true, "capability probe"), true
}

// setHold makes subsequent requests wait until release is called.
func (f *fakeEndpoint) setHold() func() {
	f.mu.Lock()
	defer f.mu.Unlock()
	hold := make(chan struct{})
	var once sync.Once
	f.hold = hold
	return func() {
		once.Do(func() { close(hold) })
		f.mu.Lock()
		f.hold = nil
		f.mu.Unlock()
	}
}

func newFakeEndpoint(t *testing.T, token string) *fakeEndpoint {
	t.Helper()
	// the token is bound at construction so the closure captures a stable value
	bound := token
	endpoint := &fakeEndpoint{token: bound, models: []string{testModel},
		answer: answer(true, "nothing to do")}
	endpoint.server = httptest.NewServer(http.HandlerFunc(endpoint.serveHTTP))
	t.Cleanup(endpoint.server.Close)
	return endpoint
}

func (f *fakeEndpoint) url() string { return f.server.URL + "/v1" }

func (f *fakeEndpoint) host() string {
	return strings.TrimPrefix(strings.TrimPrefix(f.server.URL, "http://"), "https://")
}

// newFakeTLSEndpoint serves the same surface over TLS, so the cloud class can be exercised with the declared
// public-internet egress boundary without weakening the https rule. The returned base transport trusts only
// this test server's certificate; the egress guard still enforces the allowlist.
func newFakeTLSEndpoint(t *testing.T, token string) (*fakeEndpoint, http.RoundTripper) {
	t.Helper()
	endpoint := &fakeEndpoint{token: token, models: []string{testModel}, answer: answer(true, "nothing to do")}
	endpoint.server = httptest.NewTLSServer(http.HandlerFunc(endpoint.serveHTTP))
	t.Cleanup(endpoint.server.Close)
	return endpoint, endpoint.server.Client().Transport
}

func (f *fakeEndpoint) serveHTTP(w http.ResponseWriter, r *http.Request) {
	body := make([]byte, 0)
	if r.Body != nil {
		body, _ = ReadBounded(r.Body, DefaultMaxResponseBytes)
	}
	_, isProbe := f.probeAnswer(body)
	// a model listing is only ever used by a bounded capability observation, never by a work turn
	if strings.HasSuffix(r.URL.Path, "/models") && r.Method == http.MethodGet {
		isProbe = true
	}
	f.mu.Lock()
	f.requests = append(f.requests, recordedRequest{Method: r.Method, Path: r.URL.Path,
		Authorization: r.Header.Get("Authorization"), HasToken: r.Header.Get("Authorization") != "",
		Body: body, IsProbe: isProbe})
	required := f.token
	status := f.status
	answerText := f.answer
	if len(f.answers) > 0 {
		answerText = f.answers[0]
		f.answers = f.answers[1:]
	}
	models := append([]string{}, f.models...)
	modelsStatus := f.modelsStatus
	hold := f.hold
	f.mu.Unlock()

	if hold != nil {
		// the endpoint deliberately does not answer until the test releases it or the caller gives up
		select {
		case <-hold:
		case <-r.Context().Done():
			return
		}
	}

	if required != "" && r.Header.Get("Authorization") != "Bearer "+required {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"missing or invalid credential"}}`))
		return
	}
	switch {
	case strings.HasSuffix(r.URL.Path, "/models") && r.Method == http.MethodGet:
		if modelsStatus != 0 {
			w.WriteHeader(modelsStatus)
			_, _ = w.Write([]byte(`{"error":{"message":"no catalogue"}}`))
			return
		}
		items := make([]map[string]string, 0, len(models))
		for _, id := range models {
			items = append(items, map[string]string{"id": id})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": items})
	case strings.HasSuffix(r.URL.Path, "/chat/completions") && r.Method == http.MethodPost:
		if status != 0 {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"error":{"message":"forced failure"}}`))
			return
		}
		// a bounded capability observation is answered by the observation semantics, never by the work script
		content := answerText
		if probeText, ok := f.probeAnswer(body); ok {
			content = probeText
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "chatcmpl-fixture", "model": testModel,
			"choices": []map[string]any{{"index": 0, "finish_reason": "stop",
				"message": map[string]string{"role": "assistant", "content": content}}},
		})
	default:
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"message":"unknown path"}}`))
	}
}

func (f *fakeEndpoint) calls(path string) []recordedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []recordedRequest
	for _, request := range f.requests {
		if strings.HasSuffix(request.Path, path) {
			out = append(out, request)
		}
	}
	return out
}

func (f *fakeEndpoint) callCount(path string) int { return len(f.calls(path)) }

// turnCalls returns the served *work turns* (provider turns), excluding bounded capability observations.
func (f *fakeEndpoint) turnCalls(path string) []recordedRequest {
	var out []recordedRequest
	for _, request := range f.calls(path) {
		if !request.IsProbe {
			out = append(out, request)
		}
	}
	return out
}

// turnCallCount counts served work turns, which is what "no forbidden network call" means: probing is allowed,
// serving a turn is not.
func (f *fakeEndpoint) turnCallCount(path string) int { return len(f.turnCalls(path)) }

// probeCallCount counts the bounded capability observations the runtime performed.
func (f *fakeEndpoint) probeCallCount(path string) int {
	count := 0
	for _, request := range f.calls(path) {
		if request.IsProbe {
			count++
		}
	}
	return count
}

func (f *fakeEndpoint) setAnswer(text string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answer = text
	f.answers = nil
}

// setAnswers queues one answer per turn, so a multi-turn conversation can be scripted deterministically.
func (f *fakeEndpoint) setAnswers(texts ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answers = append([]string{}, texts...)
	if len(texts) > 0 {
		f.answer = texts[len(texts)-1]
	}
}

func (f *fakeEndpoint) setStatus(status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status = status
}

func (f *fakeEndpoint) setModelsStatus(status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.modelsStatus = status
}

func (f *fakeEndpoint) setModels(models ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.models = models
}

// answer renders one model answer in the required turn protocol.
func answer(final bool, summary string, proposals ...ProposedAction) string {
	payload := map[string]any{"final": final, "summary": summary}
	if len(proposals) > 0 {
		payload["proposals"] = proposals
	}
	data, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	return string(data)
}

// proposal builds one proposed action.
func proposal(actionID, toolID, target string, args map[string]string) ProposedAction {
	return ProposedAction{ActionID: actionID, ToolID: toolID, TargetResourceID: target, Args: args}
}

// ownerFacts records the responsibility boundary of a deployment explicitly. The provider boundary never
// infers these from the endpoint.
func ownerFacts(service, runtime, lifecycle, resource OwnerParty) []OwnerFact {
	const source = testSourceDocument + " §10 (external model runtime boundary)"
	return []OwnerFact{
		{Dimension: OwnerService, State: OwnerKnown, Party: service, Basis: BasisProductAuthority,
			Source: source},
		{Dimension: OwnerRuntime, State: OwnerKnown, Party: runtime, Basis: BasisProductAuthority,
			Source: source},
		{Dimension: OwnerLifecycle, State: OwnerKnown, Party: lifecycle, Basis: BasisProductAuthority,
			Source: source},
		{Dimension: OwnerResource, State: OwnerKnown, Party: resource, Basis: BasisProductAuthority,
			Source: source},
		{Dimension: OwnerPackaging, State: OwnerUnknown, Basis: BasisDeclaration,
			Source: "no accepted packaging authority for an external runtime"},
		{Dimension: OwnerData, State: OwnerUnknown, Basis: BasisDeclaration,
			Source: "no accepted data authority for an external runtime"},
		{Dimension: OwnerAuthority, State: OwnerUnknown, Basis: BasisDeclaration,
			Source: "no accepted authority statement for an external runtime"},
	}
}

// cloudBinding describes a vendor cloud API reached through the official SDK over TLS.
func cloudBinding(providerID string, endpoint *fakeEndpoint, transport TransportKind) ProviderBinding {
	return ProviderBinding{
		ProviderID:      providerID,
		Class:           ClassCloudAPI,
		AdapterID:       adapterIDFor(transport),
		DisplayName:     "vendor cloud API",
		ServiceIdentity: testModel,
		Endpoint:        endpoint.url(),
		Transport:       transport,
		Egress:          EgressPublicInternet,
		AllowedHosts:    []string{endpoint.host()},
		Credential:      CredentialRef{Kind: CredentialEnv, Name: keyEnvName, SourceID: "workspace:test"},
		Capabilities: CapabilityProfile{Declared: []Capability{CapabilityTurnToolProposal,
			CapabilityTurnFinalSummary, CapabilityStructuredJSON}, Model: testModel},
		Owners:  ownerFacts(PartyExternal, PartyExternal, PartyExternal, PartyExternal),
		Managed: false,
		Provenance: Provenance{SourceDocument: testSourceDocument,
			Authority: "docs/technology/technology-selection-v3.md §11", RecordedBy: "operator:test",
			ConfigDigest: "config:cloud"},
	}
}

// gatewayBinding describes an organization gateway reached through the compatible adapter.
func gatewayBinding(providerID string, endpoint *fakeEndpoint, transport TransportKind) ProviderBinding {
	binding := cloudBinding(providerID, endpoint, transport)
	binding.Class = ClassEnterpriseGateway
	binding.DisplayName = "enterprise gateway"
	binding.Egress = EgressEnterpriseNetwork
	binding.AllowInsecure = true
	binding.Owners = ownerFacts(PartyEnterprise, PartyEnterprise, PartyEnterprise, PartyEnterprise)
	binding.Provenance.ConfigDigest = "config:gateway"
	return binding
}

// localBinding describes a loopback/private endpoint, owned by whoever runs it.
func localBinding(providerID string, endpoint *fakeEndpoint) ProviderBinding {
	binding := cloudBinding(providerID, endpoint, TransportOpenAICompatible)
	binding.Class = ClassLocalEndpoint
	binding.DisplayName = "local runtime endpoint"
	binding.Egress = EgressLocalOnly
	binding.AllowInsecure = true
	// a local runtime normally needs no credential; requiring one would be an invented boundary
	binding.Credential = CredentialRef{Kind: CredentialNone}
	// a local runtime is run by whoever started it: the workspace user, never HyAgent by default
	binding.Owners = ownerFacts(PartyUser, PartyUser, PartyUser, PartyUser)
	binding.Provenance.ConfigDigest = "config:local"
	return binding
}

func adapterIDFor(transport TransportKind) string {
	if transport == TransportOpenAISDK {
		return OpenAISDKAdapterID
	}
	return CompatAdapterID
}

// dials reports how many connection attempts were made through the env's dial recorder.
func (e *env) dials() int {
	if e.dialRecorder == nil {
		return 0
	}
	return e.dialRecorder.count()
}

// dialAddresses lists the addresses the env actually dialled.
func (e *env) dialAddresses() []string {
	if e.dialRecorder == nil {
		return nil
	}
	return e.dialRecorder.seen()
}

// env is a wired registry + router over a temporary workspace.
type env struct {
	t              *testing.T
	root           string
	token          string
	policy         Policy
	base           http.RoundTripper
	options        envOptions
	registry       *Registry
	responsibility *responsibility.Registry
	adapters       *AdapterSet
	credentials    CredentialBoundary
	router         *Router
	// dialRecorder records actual dial attempts when a test installs one.
	dialRecorder *dialRecorder
	// provider is the router provider last opened on this environment (set by the integration harness).
	provider *RouterProvider
}

type envOptions struct {
	policy         Policy
	base           http.RoundTripper
	token          string
	withRouter     bool
	credentialErr  error
	withoutKeyring bool
	// dialPolicy supplies the resolver/dialer seams for outbound connections; it never relaxes the
	// destination-zone rule (R2-P0-1).
	dialPolicy DialPolicy
	// dialRecorder, when set, records every actual dial attempt for the "nothing was sent" assertions.
	dialRecorder *dialRecorder
}

func newEnvWith(t *testing.T, options envOptions) *env {
	t.Helper()
	return newEnvOn(t, t.TempDir(), options)
}

// newEnvOn wires the registry, adapters and router on an existing workspace root.
func newEnvOn(t *testing.T, root string, options envOptions) *env {
	t.Helper()
	token := options.token
	if token == "" {
		token = testToken
	}
	resp, err := responsibility.Open(ctx(), root)
	if err != nil {
		t.Fatalf("open responsibility: %v", err)
	}
	registry, err := OpenWithOptions(ctx(), root, Options{Responsibility: resp})
	if err != nil {
		t.Fatalf("open provider registry: %v", err)
	}
	t.Cleanup(func() { _ = registry.Close(); _ = resp.Close() })
	adapters, err := NewAdapterSet(OpenAISDKAdapter{}, CompatAdapter{})
	if err != nil {
		t.Fatalf("adapter set: %v", err)
	}
	var resolver CredentialResolver = EnvResolver{Lookup: func(name string) (string, bool) {
		if options.withoutKeyring {
			return "", false
		}
		if name == keyEnvName {
			return token, true
		}
		return "", false
	}}
	if options.credentialErr != nil {
		resolver = StaticResolver{Err: options.credentialErr}
	}
	e := &env{t: t, root: root, token: token, policy: options.policy, base: options.base,
		options: options, registry: registry, responsibility: resp, adapters: adapters,
		dialRecorder: options.dialRecorder,
		credentials:  CredentialBoundary{Resolver: resolver}}
	router, err := NewRouter(RouterConfig{Registry: registry, Adapters: adapters,
		Credentials: e.credentials, Policy: e.policy, BaseTransport: options.base,
		DialPolicy: options.dialPolicy})
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	e.router = router
	return e
}

func newEnv(t *testing.T) *env {
	t.Helper()
	return newEnvWith(t, envOptions{})
}

// reopen simulates a runtime process restart: every handle is closed and the registry/router are rebuilt on
// the same workspace, so durability claims are proven against real durable facts.
func (e *env) reopen() *env {
	e.t.Helper()
	_ = e.registry.Close()
	_ = e.responsibility.Close()
	reopened := newEnvOn(e.t, e.root, e.options)
	return reopened
}

// registerManagedLocalRuntime establishes the *accepted* #93 facts that can ground HyAgent management of a
// local runtime: a resource, a managed-resource-contract evidence and a KNOWN/HYAGENT lifecycle claim.
func registerManagedLocalRuntime(t *testing.T, e *env, resourceID, contractID string) {
	t.Helper()
	if _, err := e.responsibility.RegisterResource(ctx(), responsibility.Resource{
		ResourceID: resourceID, Kind: "PROCESS", DisplayName: "HyAgent launched helper",
		Locator: "127.0.0.1:11499"}); err != nil {
		t.Fatalf("register resource: %v", err)
	}
	// a managed resource contract must name the resource it covers and the dimensions it establishes
	if _, err := e.responsibility.RegisterResponsibilityEvidence(ctx(),
		responsibility.ResponsibilityEvidence{
			EvidenceID: contractID, Kind: responsibility.EvidenceManagedResourceContract,
			Locator:           "docs/design/managed-resource-contract-v1.md",
			Basis:             "the HyAgent launch contract for this helper",
			ManagedResourceID: resourceID,
			CoveredDimensions: []responsibility.Dimension{responsibility.DimensionLifecycle,
				responsibility.DimensionResource}}); err != nil {
		t.Fatalf("register managed contract evidence: %v", err)
	}
	if _, err := e.responsibility.WriteResponsibilityClaim(ctx(), responsibility.WriteClaimInput{
		ClaimID: "claim." + resourceID + ".lifecycle", ResourceID: resourceID,
		Dimension: responsibility.DimensionLifecycle, Party: responsibility.PartyHyAgent,
		EvidenceID: contractID, Basis: "MANAGED_RESOURCE_CONTRACT", AssertedBy: "operator:test"}); err != nil {
		t.Fatalf("write lifecycle claim: %v", err)
	}
	attribution, err := e.responsibility.WhoIsResponsible(ctx(), resourceID,
		responsibility.DimensionLifecycle)
	if err != nil {
		t.Fatalf("who is responsible: %v", err)
	}
	if attribution.State != responsibility.StateKnown || attribution.Party != responsibility.PartyHyAgent {
		t.Fatalf("the fixture must establish KNOWN/HYAGENT lifecycle responsibility, got %+v", attribution)
	}
}

// register records one binding and fails the test if it is rejected.
func (e *env) register(binding ProviderBinding) ProviderBinding {
	e.t.Helper()
	stored, err := e.registry.RegisterBinding(ctx(), binding)
	if err != nil {
		e.t.Fatalf("register binding %s: %v", binding.ProviderID, err)
	}
	return stored
}

// probe performs a real bounded capability probe and records it.
func (e *env) probe(providerID string) ProbeResult {
	e.t.Helper()
	result, err := e.router.ProbeProvider(ctx(), providerID)
	if err != nil {
		e.t.Fatalf("probe %s: %v", providerID, err)
	}
	return result
}

// prepare resolves one turn without invoking the provider.
func (e *env) prepare(request RouteRequest) (PreparedTurn, error) {
	e.t.Helper()
	return e.router.Prepare(ctx(), request)
}

// turnInput is a minimal deterministic turn request.
func turnInput(tools ...ToolContract) TurnInput {
	return TurnInput{GoalID: "goal-provider", GoalRevision: 3, WorkID: "work.pipeline",
		ExecutionID: "work.pipeline#1", TurnNumber: 0, SystemPrompt: SystemPrompt,
		UserPrompt: BuildUserPrompt(TurnContext{GoalID: "goal-provider", GoalRevision: 3,
			WorkID: "work.pipeline", WorkState: "IN_PROGRESS", Tools: tools}),
		Tools: tools}
}

// routeRequest is a minimal deterministic routing question for one turn.
func routeRequest(providerID string, capabilities ...Capability) RouteRequest {
	if len(capabilities) == 0 {
		capabilities = []Capability{CapabilityStructuredJSON, CapabilityTurnToolProposal,
			CapabilityTurnFinalSummary}
	}
	return RouteRequest{RequiredCapabilities: capabilities, ProviderID: providerID,
		GoalID: "goal-provider", GoalRevision: 3, WorkID: "work.pipeline",
		ExecutionID: "work.pipeline#1", TurnNumber: 0}
}

// mustError fails the test unless the error wraps the expected sentinel.
func mustError(t *testing.T, err error, target error, context string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected an error wrapping %v, got nil", context, target)
	}
	if !isError(err, target) {
		t.Fatalf("%s: expected an error wrapping %v, got %v", context, target, err)
	}
}

// exclusionFor returns the recorded exclusion of one candidate.
func exclusionFor(decision RouteDecision, providerID string) (RouteExclusion, bool) {
	for _, exclusion := range decision.Excluded {
		if exclusion.ProviderID == providerID {
			return exclusion, true
		}
	}
	return RouteExclusion{}, false
}

// describe renders a decision for assertion messages.
func describe(decision RouteDecision) string {
	return fmt.Sprintf("provider=%s adapter=%s class=%s availability=%s reasons=%v excluded=%v",
		decision.ProviderID, decision.AdapterID, decision.Class, decision.Availability, decision.Reasons,
		decision.Excluded)
}
