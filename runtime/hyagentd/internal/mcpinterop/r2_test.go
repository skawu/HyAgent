package mcpinterop

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"os"
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
)

// interceptingTool wraps the real MCP tool so a test can run adversarial attempts at the exact moment the
// accepted loop holds a durable STARTED + ALLOW invocation for this action, and then delegate to the real tool.
// Only the first invocation probes: the loop's own dispatch is the positive proof.
type interceptingTool struct {
	inner *Tool
	once  bool
	probe func(ctx context.Context, real agentloop.ToolRequest)
}

func (t *interceptingTool) Spec() agentloop.ToolSpec { return t.inner.Spec() }

func (t *interceptingTool) Invoke(ctx context.Context, req agentloop.ToolRequest) agentloop.ToolOutcome {
	if !t.once {
		t.once = true
		t.probe(ctx, req)
	}
	return t.inner.Invoke(ctx, req)
}

// TestR2P01ActionPayloadAndTargetAreBoundToTheAdmission proves R2-P0-1: a legitimate current STARTED/ALLOW
// invocation cannot be reused for a different argument payload or a different target. Every negative uses the
// real FactstoreMutationAuthorization over the real fact the accepted loop wrote for this exact action.
func TestR2P01ActionPayloadAndTargetAreBoundToTheAdmission(t *testing.T) {
	fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
	workspace := t.TempDir()
	guard, err := goalguard.Open(ctx(), workspace)
	if err != nil {
		t.Fatalf("guard: %v", err)
	}
	defer func() { _ = guard.Close() }()
	if _, err := guard.BootstrapGoal(ctx(), tp06GoalID, tp06Contract()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	client, err := Connect(ctx(), httpBinding(fixture.endpoint), admissions(), nil, DialPolicy{})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = client.Close() }()

	authorization := openTestAuthorization(t, workspace)
	// the tool the loop will call: the real one, wrapped so the adversarial attempts run while the durable
	// STARTED/ALLOW invocation for this action is genuinely current
	mcpTool, err := NewTool(client, mustAdmission(t, client, "mcp.note"), authorization)
	if err != nil {
		t.Fatalf("tool: %v", err)
	}

	const (
		authorizedText   = "authorized-payload"
		authorizedTarget = "resource.note.authorized"
	)
	attempts := []struct {
		name             string
		args             map[string]string
		targetResourceID string
	}{
		{name: "altered argument", args: map[string]string{"text": "unauthorized-payload"},
			targetResourceID: authorizedTarget},
		{name: "altered target", args: map[string]string{"text": authorizedText},
			targetResourceID: "resource.note.other"},
		{name: "altered argument and target", args: map[string]string{"text": "unauthorized-payload"},
			targetResourceID: "resource.note.other"},
		{name: "extra argument", args: map[string]string{"text": authorizedText, "extra": "1"},
			targetResourceID: authorizedTarget},
	}
	var observedRequests []int
	interceptor := &interceptingTool{inner: mcpTool}
	interceptor.probe = func(ctx context.Context, real agentloop.ToolRequest) {
		if real.Args["text"] != authorizedText || real.TargetResourceID != authorizedTarget {
			t.Fatalf("the loop must dispatch exactly the authorized action: %+v", real)
		}
		before := fixture.observer.count("tools/call")
		for _, attempt := range attempts {
			substituted := real
			substituted.Args = attempt.args
			substituted.TargetResourceID = attempt.targetResourceID
			// the counterexample targets exactly the R2-P0-1 hole: every identity field the pre-R2 check
			// compared is identical to the admitted invocation, and only the payload/target differ, which is
			// why the durable record alone used to be reusable
			if substituted.InvocationID != real.InvocationID || substituted.ExecutionID != real.ExecutionID ||
				substituted.WorkID != real.WorkID || substituted.GoalID != real.GoalID ||
				substituted.GoalRevision != real.GoalRevision || substituted.ActionID != real.ActionID {
				t.Fatalf("%s: the counterexample must reuse the admitted identity, got %+v", attempt.name,
					substituted)
			}
			if agentloop.WorkActionIdentity(substituted.ActionID, "mcp.note", substituted.TargetResourceID,
				substituted.Args) ==
				agentloop.WorkActionIdentity(real.ActionID, "mcp.note", real.TargetResourceID, real.Args) {
				t.Fatalf("%s: a substituted action must be a genuinely different action identity", attempt.name)
			}
			outcome := interceptor.inner.Invoke(ctx, substituted)
			if outcome.Started || outcome.SideEffect != agentloop.SideEffectNotStarted {
				t.Fatalf("%s: a substituted action must never be dispatched: %+v", attempt.name, outcome)
			}
			if outcome.Resolution != agentloop.ResolutionResolved {
				t.Fatalf("%s: a refused known tool is resolved, not NOT_FOUND: %+v", attempt.name, outcome)
			}
			if outcome.AssertionSatisfied {
				t.Fatalf("%s: a refusal is never a PASS: %+v", attempt.name, outcome)
			}
			if outcome.Err == nil || !errors.Is(outcome.Err, ErrMutationNotAuthorized) {
				t.Fatalf("%s: the refusal must be the categorical authorization error, got %v", attempt.name,
					outcome.Err)
			}
		}
		observedRequests = append(observedRequests, fixture.observer.count("tools/call")-before)
	}

	registry, err := agentloop.NewToolRegistry()
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	if err := registry.Register(interceptor); err != nil {
		t.Fatalf("register: %v", err)
	}
	scripted := agentloop.NewScriptedProvider()
	loop, err := agentloop.Open(ctx(), workspace, agentloop.Options{Provider: scripted, Tools: registry})
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	defer func() { _ = loop.Close() }()
	if _, err := loop.RegisterWork(ctx(), agentloop.Work{WorkID: tp06WorkID, Title: "bound action",
		WorkClass: "work.mcp", ActionClass: "work.mcp", ServesOutcome: tp06Contract().ExpectedOutcome,
		MutatesWorkspace: true}); err != nil {
		t.Fatalf("register work: %v", err)
	}
	scripted.Script(tp06WorkID, agentloop.ProviderResponse{Proposals: []agentloop.ToolProposal{
		{ActionID: "act-bound", ToolID: "mcp.note", TargetResourceID: authorizedTarget,
			Args: map[string]string{"text": authorizedText}}}},
		agentloop.ProviderResponse{Final: true, Summary: "done"})
	outcome, err := loop.RunWork(ctx(), tp06WorkID, agentloop.Budget{MaxTurns: 4, MaxToolInvocations: 4})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState != agentloop.WorkSucceeded {
		t.Fatalf("the authorized action must succeed: %+v", outcome)
	}
	if len(observedRequests) != 1 || observedRequests[0] != 0 {
		t.Fatalf("the substituted attempts must produce zero remote calls, observed %v", observedRequests)
	}
	if countCalls(fixture.journal, "write_note") != 1 {
		t.Fatalf("exactly one real remote mutation may happen: %+v", readCalls(fixture.journal))
	}
	if fixture.observer.count("tools/call") != 1 {
		t.Fatalf("exactly one tools/call may reach the server: %v", fixture.observer.snapshot())
	}
	if calls := readCalls(fixture.journal); len(calls) == 0 || calls[0].Arguments != authorizedText {
		t.Fatalf("the server must have received the authorized payload: %+v", calls)
	}
	data, err := os.ReadFile(fixture.notePath)
	if err != nil {
		t.Fatalf("the authorized mutation must have a real effect: %v", err)
	}
	if !strings.Contains(string(data), authorizedText) || strings.Contains(string(data), "unauthorized-payload") {
		t.Fatalf("the remote file must contain only the authorized payload: %q", string(data))
	}

	// a completed invocation is no longer current: rebuilt exactly from the durable record, the very same
	// action is refused after the fact, so a replay cannot reuse the admitted identity
	recorded := recordedInvocation(t, authorization, runInvocationID(t, loop, tp06WorkID))
	completed := MutationRequest{InvocationID: recorded.InvocationID, ExecutionID: recorded.ExecutionID,
		WorkID: recorded.WorkID, GoalID: recorded.GoalID, GoalRevision: recorded.GoalRevision,
		ActionID: recorded.ActionID, ToolID: recorded.ToolID, MutationKind: recorded.MutationKind,
		TargetResourceID: recorded.TargetResource, Args: map[string]string{"text": authorizedText}}
	if recorded.State == agentloop.InvocationStarted {
		t.Fatalf("the fixture must be past the dispatch window, got state %s", recorded.State)
	}
	if err := authorization.AuthorizeMutation(ctx(), completed); !errors.Is(err, ErrMutationNotAuthorized) {
		t.Fatalf("a completed invocation must not authorize anything afterwards, got %v", err)
	}
	if recorded.ActionIdentity != agentloop.WorkActionIdentity(recorded.ActionID, recorded.ToolID,
		recorded.TargetResource, completed.Args) {
		t.Fatal("the durable action identity must be the value the accepted loop computes for this action")
	}

	// and a restart of the runtime does not turn the same action into a new mutation
	if err := loop.Close(); err != nil {
		t.Fatalf("close loop: %v", err)
	}
	reopened, err := agentloop.Open(ctx(), workspace, agentloop.Options{Provider: scripted, Tools: registry})
	if err != nil {
		t.Fatalf("reopen loop: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if _, err := reopened.RunWork(ctx(), tp06WorkID, agentloop.Budget{MaxTurns: 4, MaxToolInvocations: 4}); err == nil {
		t.Log("the reopened loop reported no run error for a completed work")
	}
	if countCalls(fixture.journal, "write_note") != 1 || fixture.observer.count("tools/call") != 1 {
		t.Fatalf("a restart must not repeat the mutation: journal=%+v calls=%d", readCalls(fixture.journal),
			fixture.observer.count("tools/call"))
	}
}

// TestR2P02PlainHTTPIsLoopbackOnlyForEveryEgressClass proves R2-P0-2: an unencrypted endpoint is loopback-only
// under LOCAL_ONLY, ENTERPRISE_NETWORK and PUBLIC_INTERNET alike, checked at registration, at the request host,
// at the eager pre-flight and at every dial.
func TestR2P02PlainHTTPIsLoopbackOnlyForEveryEgressClass(t *testing.T) {
	classes := []provider.EgressBoundary{provider.EgressLocalOnly, provider.EgressEnterpriseNetwork,
		provider.EgressPublicInternet}
	resolutions := map[string][]netip.Addr{
		"private":  {netip.MustParseAddr("10.0.0.5")},
		"public":   {netip.MustParseAddr("203.0.113.10")},
		"mixed":    {netip.MustParseAddr("127.0.0.1"), netip.MustParseAddr("10.0.0.5")},
		"loopback": {netip.MustParseAddr("127.0.0.1")},
	}

	for _, class := range classes {
		egressClass := class
		t.Run(string(egressClass), func(t *testing.T) {
			fixture := newHTTPFixture(t, fixtureOptions{stateless: true, requireToken: testToken})

			// the classification refuses the literals before any transport exists, for every class
			for _, endpoint := range []string{"http://10.0.0.5:8443/mcp", "http://192.168.1.20:8443/mcp",
				"http://[fd00::1]:8443/mcp"} {
				binding := httpBinding(endpoint, func(b *ServerBinding) { b.Egress = egressClass })
				if err := binding.Validate(); !errors.Is(err, ErrInvalidBinding) {
					t.Fatalf("%s: %s must be refused at registration, got %v", egressClass, endpoint, err)
				}
			}

			// a localhost name that resolves outside loopback is refused at the pre-flight, with a credential
			// configured: no socket, no body, no token
			for name, addrs := range resolutions {
				if name == "loopback" {
					continue
				}
				recorder := &dialRecorder{}
				binding := httpBinding("http://localhost:8443/mcp", func(b *ServerBinding) {
					b.Egress = egressClass
					b.Credential = provider.CredentialRef{Kind: provider.CredentialEnv, Name: "MCP90_TOKEN"}
				})
				if _, err := Connect(ctx(), binding, admissions(), testResolver{value: testToken}, DialPolicy{
					ResolveAddr: func(context.Context, string) ([]netip.Addr, error) { return addrs, nil },
					DialContext: recorder.dial}); !errors.Is(err, ErrEgressDenied) {
					t.Fatalf("%s: a %s resolution under plain HTTP must be refused, got %v", egressClass, name, err)
				}
				if recorder.count() != 0 {
					t.Fatalf("%s: %s: no dial may be attempted: %v", egressClass, name, recorder.seen())
				}
				if fixture.requests() != 0 {
					t.Fatalf("%s: %s: the endpoint must receive nothing, got %d requests", egressClass, name,
						fixture.requests())
				}
				for _, authorization := range fixture.observer.authorization() {
					if strings.Contains(authorization, testToken) {
						t.Fatalf("%s: %s: the credential must never travel in clear text", egressClass, name)
					}
				}
			}

			// the same host and the same private resolution under HTTPS do reach the dial, which shows the
			// plain-HTTP rule is keyed on the scheme and not on the declared egress class
			httpsBinding := httpBinding("https://localhost:8443/mcp", func(b *ServerBinding) {
				b.Egress = egressClass
				b.AllowPlainHTTP = false
			})
			httpsRecorder := &dialRecorder{}
			_, _ = Connect(ctx(), httpsBinding, admissions(), nil, DialPolicy{
				ResolveAddr: func(context.Context, string) ([]netip.Addr, error) {
					return []netip.Addr{netip.MustParseAddr("10.0.0.5")}, nil
				}, DialContext: httpsRecorder.dial})
			if egressClass == provider.EgressLocalOnly && httpsRecorder.count() == 0 {
				t.Fatalf("%s: the private zone must still be dialled under HTTPS", egressClass)
			}
			if egressClass != provider.EgressLocalOnly && httpsRecorder.count() == 0 {
				t.Fatalf("%s: HTTPS must not be loopback-restricted by the declared egress class", egressClass)
			}

			// a genuine loopback endpoint still works under every class, with its credential delivered
			loopbackBinding := httpBinding(fixture.endpoint, func(b *ServerBinding) {
				b.Egress = egressClass
				b.Credential = provider.CredentialRef{Kind: provider.CredentialEnv, Name: "MCP90_TOKEN"}
			})
			client, err := Connect(ctx(), loopbackBinding, admissions(), testResolver{value: testToken},
				DialPolicy{})
			if err != nil {
				t.Fatalf("%s: a genuine loopback endpoint must work over plain HTTP: %v", egressClass, err)
			}
			defer func() { _ = client.Close() }()
			tool, err := NewTool(client, mustAdmission(t, client, "mcp.echo"), nil)
			if err != nil {
				t.Fatalf("tool: %v", err)
			}
			if outcome := tool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-loopback"}); !outcome.AssertionSatisfied {
				t.Fatalf("%s: the loopback endpoint must serve: %+v", egressClass, outcome)
			}
			observed := fixture.observer.authorization()
			if len(observed) == 0 || observed[len(observed)-1] != "Bearer "+testToken {
				t.Fatalf("%s: the credential must be presented over the accepted loopback path: %v", egressClass,
					observed)
			}
		})
	}

	t.Run("HTTPS is not loopback-restricted by declared egress", func(t *testing.T) {
		// a public-network HTTPS endpoint keeps working: the loopback rule is a plain-HTTP rule, and the TLS
		// trust decision stays with the declared TLS configuration
		recorder := &dialRecorder{}
		binding := httpBinding("https://api.example.com/mcp", func(b *ServerBinding) {
			b.Egress = provider.EgressPublicInternet
			b.AllowPlainHTTP = false
			b.AllowedHosts = []string{"api.example.com"}
		})
		if err := binding.Validate(); err != nil {
			t.Fatalf("HTTPS to a declared public host must validate: %v", err)
		}
		if _, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{
			ResolveAddr: func(context.Context, string) ([]netip.Addr, error) {
				return []netip.Addr{netip.MustParseAddr("203.0.113.7")}, nil
			}, DialContext: recorder.dial}); err == nil {
			t.Fatal("the dial recorder refuses everything, so the connect must fail")
		}
		if recorder.count() == 0 {
			t.Fatal("a public HTTPS endpoint must still be dialled: the loopback rule is plain-HTTP only")
		}
	})
}

// recordedInvocation reads the durable invocation fact the accepted loop wrote, so a test can rebuild the
// exact action request the loop admitted instead of guessing its fields.
func recordedInvocation(t *testing.T, authorization *FactstoreMutationAuthorization,
	invocationID string) agentloop.ToolInvocation {
	t.Helper()
	fact, err := authorization.Store.CurrentFact(ctx(), agentloop.KindToolInvocation, invocationID,
		agentloop.DefaultAgentScope)
	if err != nil {
		t.Fatalf("read the durable invocation %s: %v", invocationID, err)
	}
	var invocation agentloop.ToolInvocation
	if err := json.Unmarshal(fact.Payload, &invocation); err != nil {
		t.Fatalf("decode the durable invocation %s: %v", invocationID, err)
	}
	return invocation
}

// firstExecutionID returns the latest execution id of a work, so a test can build a durable read of the
// invocation the loop created.
func firstExecutionID(t *testing.T, loop *agentloop.Loop, workID string) string {
	t.Helper()
	work, err := loop.CurrentWork(ctx(), workID)
	if err != nil {
		t.Fatalf("current work: %v", err)
	}
	if len(work.ExecutionIDs) == 0 {
		t.Fatalf("work %s has no execution", workID)
	}
	return work.ExecutionIDs[len(work.ExecutionIDs)-1]
}

// runInvocationID returns the invocation id of the latest execution of a work.
func runInvocationID(t *testing.T, loop *agentloop.Loop, workID string) string {
	t.Helper()
	execution, err := loop.CurrentExecution(ctx(), firstExecutionID(t, loop, workID))
	if err != nil {
		t.Fatalf("current execution: %v", err)
	}
	if len(execution.InvocationIDs) == 0 {
		t.Fatalf("execution %s has no invocation", execution.ExecutionID)
	}
	return execution.InvocationIDs[len(execution.InvocationIDs)-1]
}
