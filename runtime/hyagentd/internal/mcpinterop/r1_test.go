package mcpinterop

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
)

// ownersClaimingHyAgent is the ungrounded self-ascription the Owner review used: a complete owner table whose
// SERVICE owner claims HyAgent by declaration only.
func ownersClaimingHyAgent() []provider.OwnerFact {
	owners := unknownOwners()
	owners[0] = provider.OwnerFact{Dimension: provider.OwnerService, State: provider.OwnerKnown,
		Party: provider.PartyHyAgent, Basis: provider.BasisDeclaration, Source: "self-claim"}
	return owners
}

// TestR1P01UngroundedHyAgentOwnershipIsRefused proves R1-P0-1: the ownership gate is enforced at the binding
// and at the connection entry point, before any transport exists, so no child starts and no request is sent.
func TestR1P01UngroundedHyAgentOwnershipIsRefused(t *testing.T) {
	t.Run("HTTP binding refuses the claim and never sends", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
		binding := httpBinding(fixture.endpoint, func(b *ServerBinding) { b.Owners = ownersClaimingHyAgent() })
		if err := binding.Validate(); !errors.Is(err, ErrOwnershipClaim) {
			t.Fatalf("an ungrounded HyAgent ownership claim must be refused at validation, got %v", err)
		}
		dials := &dialRecorder{}
		if _, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{
			DialContext: dials.dial}); !errors.Is(err, ErrOwnershipClaim) {
			t.Fatalf("Connect must refuse the claim before any transport exists, got %v", err)
		}
		if dials.count() != 0 {
			t.Fatalf("nothing may be dialled: %v", dials.seen())
		}
		if fixture.requests() != 0 {
			t.Fatalf("the endpoint must receive nothing, got %d requests", fixture.requests())
		}
		if fixture.observer.count("server/discover") != 0 || fixture.observer.count("tools/call") != 0 {
			t.Fatalf("no discovery and no tool call may happen: %v", fixture.observer.snapshot())
		}
	})

	t.Run("stdio binding refuses the claim and starts no child", func(t *testing.T) {
		journal := journalPath(t)
		binding := stdioBinding(t, journal)
		binding.Owners = ownersClaimingHyAgent()
		if err := binding.Validate(); !errors.Is(err, ErrOwnershipClaim) {
			t.Fatalf("an ungrounded HyAgent ownership claim must be refused at validation, got %v", err)
		}
		if _, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{}); !errors.Is(err,
			ErrOwnershipClaim) {
			t.Fatalf("Connect must refuse the claim before starting a child, got %v", err)
		}
		if calls := readCalls(journal); len(calls) != 0 {
			t.Fatalf("no child may start and no tool call may be served: %+v", calls)
		}
		if _, err := os.Stat(journal); err == nil {
			t.Fatal("the child writes its startup marker immediately; its absence proves no child started")
		}
	})

	t.Run("a party-less KNOWN claim is refused too", func(t *testing.T) {
		binding := fixtureBinding()
		owners := unknownOwners()
		owners[0] = provider.OwnerFact{Dimension: provider.OwnerService, State: provider.OwnerKnown,
			Basis: provider.BasisDeclaration, Source: "party omitted"}
		binding.Owners = owners
		if err := binding.Validate(); !errors.Is(err, ErrInvalidBinding) {
			t.Fatalf("a KNOWN claim without a party must be refused, got %v", err)
		}
	})

	t.Run("UNKNOWN remains usable", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
		client, err := Connect(ctx(), httpBinding(fixture.endpoint), admissions(), nil, DialPolicy{})
		if err != nil {
			t.Fatalf("an UNKNOWN ownership statement is legal: %v", err)
		}
		defer func() { _ = client.Close() }()
		tool, err := NewTool(client, mustAdmission(t, client, "mcp.echo"), nil)
		if err != nil {
			t.Fatalf("tool: %v", err)
		}
		if outcome := tool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-owner"}); !outcome.AssertionSatisfied {
			t.Fatalf("the server must remain usable under UNKNOWN ownership: %+v", outcome)
		}
	})
}

// TestR1P02DirectMutationBypassIsClosed proves R1-P0-2: neither the raw SDK session nor a public direct call
// can dispatch a mutation, and no caller-supplied string can either: only a durable, current ALLOW admission
// recorded by the accepted loop authorizes one.
func TestR1P02DirectMutationBypassIsClosed(t *testing.T) {
	clientType := reflect.TypeOf(&Client{})
	if _, exported := clientType.MethodByName("Session"); exported {
		t.Fatal("the raw SDK session must not be exported: it would be a general CallTool escape")
	}
	if _, exported := clientType.MethodByName("CallAdmitted"); exported {
		t.Fatal("the old unrestricted direct-call surface must be gone")
	}
	if _, exported := clientType.MethodByName("CallReadOnly"); !exported {
		t.Fatal("the read-only direct-call surface must exist")
	}

	fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
	client, err := Connect(ctx(), httpBinding(fixture.endpoint), admissions(), nil, DialPolicy{})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = client.Close() }()
	noteAdmission := mustAdmission(t, client, "mcp.note")

	t.Run("public direct call refuses a mutation", func(t *testing.T) {
		outcome, err := client.CallReadOnly(ctx(), "mcp.note", map[string]any{"text": "bypass"})
		if !errors.Is(err, ErrMutationRequiresLoop) {
			t.Fatalf("the public direct call must refuse a mutation, got %v", err)
		}
		if outcome.Sent || outcome.Started || outcome.RemoteToolCalls != 0 || outcome.Refusal != RefusalPolicy {
			t.Fatalf("no remote call may be attempted: %+v", outcome)
		}
	})

	t.Run("a mutating tool cannot be bound without the seam", func(t *testing.T) {
		if _, err := NewTool(client, noteAdmission, nil); !errors.Is(err, ErrMutationRequiresLoop) {
			t.Fatalf("a mutating tool must not be constructible without an authorization, got %v", err)
		}
		registry, err := agentloop.NewToolRegistry()
		if err != nil {
			t.Fatalf("registry: %v", err)
		}
		if _, err := RegisterAdmitted(registry, client, nil); !errors.Is(err, ErrMutationRequiresLoop) {
			t.Fatalf("a mutating tool must not be registerable without an authorization, got %v", err)
		}
	})

	t.Run("a forged invocation identity is refused by the accepted durable state", func(t *testing.T) {
		// an empty workspace: no invocation fact exists, so nothing can authorize a mutation there
		authorization := openTestAuthorization(t, t.TempDir())
		tool, err := NewTool(client, noteAdmission, authorization)
		if err != nil {
			t.Fatalf("tool: %v", err)
		}
		outcome := tool.Invoke(ctx(), agentloop.ToolRequest{
			InvocationID: "inv:forged", ExecutionID: "work.mcp.dispatch#1", WorkID: tp06WorkID,
			GoalID: tp06GoalID, GoalRevision: 1, ActionID: "act-forged",
			Args: map[string]string{"text": "forged"}})
		if outcome.Started || outcome.SideEffect != agentloop.SideEffectNotStarted {
			t.Fatalf("a forged identity must not dispatch or claim a side effect: %+v", outcome)
		}
		if outcome.Resolution != agentloop.ResolutionResolved {
			t.Fatalf("a refused known tool is resolved, not NOT_FOUND: %+v", outcome)
		}
		if outcome.Err == nil || !errors.Is(outcome.Err, ErrMutationNotAuthorized) {
			t.Fatalf("the refusal must be the categorical authorization error, got %v", outcome.Err)
		}
	})

	// no Work at all: the accepted loop refuses before any invocation exists
	t.Run("no Work means no mutation", func(t *testing.T) {
		workspace := t.TempDir()
		guard, err := goalguard.Open(ctx(), workspace)
		if err != nil {
			t.Fatalf("guard: %v", err)
		}
		defer func() { _ = guard.Close() }()
		if _, err := guard.BootstrapGoal(ctx(), tp06GoalID, tp06Contract()); err != nil {
			t.Fatalf("bootstrap: %v", err)
		}
		registry, err := agentloop.NewToolRegistry()
		if err != nil {
			t.Fatalf("registry: %v", err)
		}
		authorization := openTestAuthorization(t, workspace)
		if _, err := RegisterAdmitted(registry, client, authorization); err != nil {
			t.Fatalf("register: %v", err)
		}
		scripted := agentloop.NewScriptedProvider()
		loop, err := agentloop.Open(ctx(), workspace, agentloop.Options{Provider: scripted, Tools: registry})
		if err != nil {
			t.Fatalf("loop: %v", err)
		}
		defer func() { _ = loop.Close() }()
		scripted.Script(tp06WorkID, agentloop.ProviderResponse{Proposals: []agentloop.ToolProposal{
			{ActionID: "act-nowork", ToolID: "mcp.note", Args: map[string]string{"text": "no-work"}}}})
		if _, err := loop.RunWork(ctx(), tp06WorkID, agentloop.Budget{MaxTurns: 2, MaxToolInvocations: 2}); err == nil {
			t.Fatal("a Work that was never registered must not run")
		}
	})

	// a Work the Goal Guard does not admit: the loop records a denied invocation and never invokes the tool
	t.Run("a goal guard refusal means no mutation", func(t *testing.T) {
		workspace := t.TempDir()
		guard, err := goalguard.Open(ctx(), workspace)
		if err != nil {
			t.Fatalf("guard: %v", err)
		}
		defer func() { _ = guard.Close() }()
		if _, err := guard.BootstrapGoal(ctx(), tp06GoalID, tp06Contract()); err != nil {
			t.Fatalf("bootstrap: %v", err)
		}
		registry, err := agentloop.NewToolRegistry()
		if err != nil {
			t.Fatalf("registry: %v", err)
		}
		authorization := openTestAuthorization(t, workspace)
		if _, err := RegisterAdmitted(registry, client, authorization); err != nil {
			t.Fatalf("register: %v", err)
		}
		scripted := agentloop.NewScriptedProvider()
		loop, err := agentloop.Open(ctx(), workspace, agentloop.Options{Provider: scripted, Tools: registry})
		if err != nil {
			t.Fatalf("loop: %v", err)
		}
		defer func() { _ = loop.Close() }()
		// the contract scope is work.mcp; this Work declares an action class the guard does not allow
		if _, err := loop.RegisterWork(ctx(), agentloop.Work{WorkID: "work.mcp.denied", Title: "out of scope",
			WorkClass: "work.mcp", ActionClass: "work.out.of.scope",
			ServesOutcome:    tp06Contract().ExpectedOutcome,
			MutatesWorkspace: true}); err != nil {
			t.Fatalf("register work: %v", err)
		}
		scripted.Script("work.mcp.denied", agentloop.ProviderResponse{Proposals: []agentloop.ToolProposal{
			{ActionID: "act-denied", ToolID: "mcp.note", Args: map[string]string{"text": "denied"}}}},
			agentloop.ProviderResponse{Final: true, Summary: "denied"})
		outcome, _ := loop.RunWork(ctx(), "work.mcp.denied", agentloop.Budget{MaxTurns: 2, MaxToolInvocations: 2})
		if outcome.WorkState == agentloop.WorkSucceeded {
			t.Fatalf("a Work the guard does not admit must not succeed: %+v", outcome)
		}
	})

	if countCalls(fixture.journal, "write_note") != 0 {
		t.Fatalf("no bypass path may have performed a remote mutation: %+v", readCalls(fixture.journal))
	}
	if fixture.observer.count("tools/call") != 0 {
		t.Fatalf("zero tools/call may reach the server: %v", fixture.observer.snapshot())
	}
	if data, err := os.ReadFile(fixture.notePath); err == nil && len(data) > 0 {
		t.Fatalf("the remote file must be unchanged: %q", string(data))
	}

	// and the legitimate path still performs exactly one real mutation under a durable ALLOW admission
	t.Run("the admitted loop path performs exactly one mutation", func(t *testing.T) {
		positive := newHTTPFixture(t, fixtureOptions{stateless: true})
		run, err := runWorkWithMCPTool(t, t.TempDir(), httpBinding(positive.endpoint), nil, "mcp.note",
			map[string]string{"text": "authorized"})
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if run.outcome.WorkState != agentloop.WorkSucceeded {
			t.Fatalf("the admitted mutation must succeed: %+v", run.outcome)
		}
		if countCalls(positive.journal, "write_note") != 1 || positive.observer.count("tools/call") != 1 {
			t.Fatalf("exactly one remote mutation must be served: journal=%+v calls=%d",
				readCalls(positive.journal), positive.observer.count("tools/call"))
		}
		if data, err := os.ReadFile(positive.notePath); err != nil ||
			!strings.Contains(string(data), "authorized") {
			t.Fatalf("the authorized mutation must have a real effect: %q (%v)", string(data), err)
		}
	})
}

// TestR1P03PlainHTTPIsLoopbackOnly proves R1-P0-3: PRIVATE != LOOPBACK. Plain HTTP is refused for any private
// or ULA literal at registration, and a localhost-style name must resolve to loopback at the dial, not merely
// into the private zone. HTTPS keeps the accepted private-LAN capability.
func TestR1P03PlainHTTPIsLoopbackOnly(t *testing.T) {
	for _, endpoint := range []string{
		"http://10.0.0.5:8443/mcp",
		"http://192.168.1.20:8443/mcp",
		"http://[fd00::1]:8443/mcp",
		"http://172.16.4.9:8443/mcp",
	} {
		binding := httpBinding(endpoint)
		if err := binding.Validate(); !errors.Is(err, ErrInvalidBinding) {
			t.Fatalf("%s: plain HTTP to a non-loopback private address must be refused, got %v", endpoint, err)
		}
	}

	t.Run("a localhost name resolving into the private zone is refused at the dial", func(t *testing.T) {
		recorder := &dialRecorder{}
		binding := httpBinding("http://localhost:8443/mcp")
		if err := binding.Validate(); err != nil {
			t.Fatalf("a localhost name is accepted at registration and checked at the dial: %v", err)
		}
		if _, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{
			ResolveAddr: func(context.Context, string) ([]netip.Addr, error) {
				return []netip.Addr{netip.MustParseAddr("10.0.0.5")}, nil
			}, DialContext: recorder.dial}); !errors.Is(err, ErrEgressDenied) {
			t.Fatalf("a private resolution under plain HTTP must be refused, got %v", err)
		}
		if recorder.count() != 0 {
			t.Fatalf("no connection may be attempted: %v", recorder.seen())
		}
	})

	t.Run("a public resolution under plain HTTP is refused too", func(t *testing.T) {
		recorder := &dialRecorder{}
		binding := httpBinding("http://localhost:8443/mcp")
		if _, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{
			ResolveAddr: func(context.Context, string) ([]netip.Addr, error) {
				return []netip.Addr{netip.MustParseAddr("203.0.113.10")}, nil
			}, DialContext: recorder.dial}); !errors.Is(err, ErrEgressDenied) {
			t.Fatalf("a public resolution under plain HTTP must be refused, got %v", err)
		}
		if recorder.count() != 0 {
			t.Fatalf("no connection may be attempted: %v", recorder.seen())
		}
	})

	t.Run("loopback positives still work", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
		client, err := Connect(ctx(), httpBinding(fixture.endpoint), admissions(), nil, DialPolicy{})
		if err != nil {
			t.Fatalf("plain HTTP to a real loopback endpoint must work: %v", err)
		}
		defer func() { _ = client.Close() }()
		tool, err := NewTool(client, mustAdmission(t, client, "mcp.echo"), nil)
		if err != nil {
			t.Fatalf("tool: %v", err)
		}
		if outcome := tool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-lo"}); !outcome.AssertionSatisfied {
			t.Fatalf("the loopback endpoint must serve: %+v", outcome)
		}
		// the IPv6 loopback literal is loopback and therefore a legal plain-HTTP endpoint
		ipv6 := httpBinding("http://[::1]:8443/mcp")
		if err := ipv6.Validate(); err != nil {
			t.Fatalf("the IPv6 loopback literal must be accepted: %v", err)
		}
	})

	t.Run("HTTPS private LAN remains available", func(t *testing.T) {
		binding := httpBinding("https://192.168.1.20:8443/mcp", func(b *ServerBinding) {
			b.AllowPlainHTTP = false
		})
		if err := binding.Validate(); err != nil {
			t.Fatalf("HTTPS to a private-network MCP server must stay supported with TLS: %v", err)
		}
		recorder := &dialRecorder{}
		// a private address is inside the LOCAL_ONLY zone, so the dial is attempted (and then refused only by
		// the recorder, which is a test double): this proves the zone rule still admits the private zone
		if _, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{
			ResolveAddr: func(context.Context, string) ([]netip.Addr, error) {
				return []netip.Addr{netip.MustParseAddr("192.168.1.20")}, nil
			}, DialContext: recorder.dial}); err == nil {
			t.Fatal("the test double refuses the dial, so the connect must fail")
		}
		if recorder.count() == 0 {
			t.Fatal("the private zone must still be dialled under HTTPS")
		}
	})
}

// TestR1P14RefusalIsNotMisclassifiedAsNotFound proves R1-P1-4: only a genuinely unresolved tool or executable
// identity is NOT_FOUND; a policy refusal of a resolved tool stays RESOLVED with a categorical error and no
// side effect.
func TestR1P14RefusalIsNotMisclassifiedAsNotFound(t *testing.T) {
	fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
	local := append(admissions(), ToolAdmission{ToolID: "mcp.ghost", MCPToolName: "not_on_this_server",
		Admitted: true, Capability: agentloop.CapabilityReadOnly, Authority: "owner:tp06"},
		ToolAdmission{ToolID: "mcp.unadmitted", MCPToolName: "read_declared_readonly",
			Capability: agentloop.CapabilityReadOnly})
	client, err := Connect(ctx(), httpBinding(fixture.endpoint), local, nil, DialPolicy{})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = client.Close() }()

	cases := []struct {
		name       string
		toolID     string
		wantRes    agentloop.ResolutionState
		wantErr    error
		cancelCtx  bool
		wantSide   agentloop.SideEffectState
		setupClose bool
		// viaClient marks a case that cannot be constructed as a Tool at all (an unknown or unadmitted tool is
		// deliberately not constructible), so the refusal is observed on the public read-only surface instead.
		viaClient bool
		wantRefus RefusalKind
	}{
		{name: "unknown tool id", toolID: "mcp.never.declared",
			wantErr: ErrNotAdmitted, wantSide: agentloop.SideEffectNotStarted, viaClient: true,
			wantRefus: RefusalToolIdentity, wantRes: agentloop.ResolutionNotFound},
		{name: "admitted but absent from the listing", toolID: "mcp.ghost",
			wantRes: agentloop.ResolutionNotFound, wantErr: ErrToolNotFound,
			wantSide: agentloop.SideEffectNotStarted},
		{name: "discovered but not admitted", toolID: "mcp.unadmitted",
			wantErr: ErrNotAdmitted, wantSide: agentloop.SideEffectNotStarted, viaClient: true,
			wantRefus: RefusalPolicy, wantRes: agentloop.ResolutionResolved},
		{name: "cancelled before dispatch", toolID: "mcp.echo",
			wantRes: agentloop.ResolutionResolved, wantErr: ErrLifecycle, cancelCtx: true,
			wantSide: agentloop.SideEffectNotStarted},
		{name: "closed session", toolID: "mcp.echo",
			wantRes: agentloop.ResolutionResolved, wantErr: ErrLifecycle, setupClose: true,
			wantSide: agentloop.SideEffectNotStarted},
	}
	for _, testCase := range cases {
		tc := testCase
		t.Run(tc.name, func(t *testing.T) {
			if tc.viaClient {
				outcome, err := client.CallReadOnly(ctx(), tc.toolID, map[string]any{"text": "x"})
				if outcome.Refusal != tc.wantRefus {
					t.Fatalf("the refusal kind must be %s, got %+v", tc.wantRefus, outcome)
				}
				if outcome.Sent || outcome.Started || outcome.RemoteToolCalls != 0 {
					t.Fatalf("nothing may be dispatched: %+v", outcome)
				}
				if err == nil || !errors.Is(err, tc.wantErr) {
					t.Fatalf("the reason must be %v, got %v", tc.wantErr, err)
				}
				return
			}
			tool, err := NewTool(client, mustAdmission(t, client, tc.toolID), nil)
			if err != nil {
				t.Fatalf("tool: %v", err)
			}
			callCtx := ctx()
			if tc.cancelCtx {
				cancelled, cancel := context.WithCancel(ctx())
				cancel()
				callCtx = cancelled
			}
			if tc.setupClose {
				// a second client is used so the closed-session case is real, not simulated
				second, err := Connect(ctx(), httpBinding(fixture.endpoint), local, nil, DialPolicy{})
				if err != nil {
					t.Fatalf("second connect: %v", err)
				}
				tool, err = NewTool(second, mustAdmission(t, second, tc.toolID), nil)
				if err != nil {
					t.Fatalf("second tool: %v", err)
				}
				if err := second.Close(); err != nil {
					t.Fatalf("close: %v", err)
				}
			}
			outcome := tool.Invoke(callCtx, agentloop.ToolRequest{ActionID: "act-classify",
				Args: map[string]string{"text": "x"}})
			if outcome.Resolution != tc.wantRes {
				t.Fatalf("resolution must be %s, got %+v", tc.wantRes, outcome)
			}
			if outcome.Started || outcome.SideEffect != tc.wantSide || outcome.AssertionSatisfied {
				t.Fatalf("a refusal must be unstarted, side-effect free and no PASS: %+v", outcome)
			}
			if outcome.Err == nil || !errors.Is(outcome.Err, tc.wantErr) {
				t.Fatalf("the reason must be %v, got %v", tc.wantErr, outcome.Err)
			}
		})
	}

	// a genuinely unresolved stdio executable is NOT_FOUND, and no child starts
	t.Run("unresolvable stdio command", func(t *testing.T) {
		journal := journalPath(t)
		binding := stdioBinding(t, journal)
		binding.Command = []string{"hyagent-mcp-executable-that-does-not-exist-90"}
		if _, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{}); !errors.Is(err,
			ErrExecutableNotFound) {
			t.Fatalf("an unresolvable executable must be reported as a resolution failure, got %v", err)
		}
		if calls := readCalls(journal); len(calls) != 0 {
			t.Fatalf("nothing may be started or served: %+v", calls)
		}
	})

	if count := countCalls(fixture.journal, "echo"); count != 0 {
		t.Fatalf("no classification case may have dispatched a remote call, got %d", count)
	}
	if fixture.observer.count("tools/call") != 0 {
		t.Fatalf("zero tools/call may reach the server: %v", fixture.observer.snapshot())
	}
}
