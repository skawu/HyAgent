package mcpinterop

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
)

// TP06-04: a tool's capability comes from the local admission record, and an unknown, discovered-only or
// unadmitted tool produces ZERO remote CallTool requests.
func TestTP0604NoRemoteCallWithoutLocalAdmission(t *testing.T) {
	fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
	local := []ToolAdmission{
		{ToolID: "mcp.echo", MCPToolName: "echo", Admitted: true,
			Capability: agentloop.CapabilityReadOnly, Authority: "owner:tp06"},
		// discovered, deliberately not admitted
		{ToolID: "mcp.unadmitted", MCPToolName: "read_declared_readonly", Admitted: false,
			Capability: agentloop.CapabilityReadOnly},
	}
	client, err := Connect(ctx(), httpBinding(fixture.endpoint), local, nil, DialPolicy{})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = client.Close() }()

	admittedTool, err := NewTool(client, mustAdmission(t, client, "mcp.echo"), nil)
	if err != nil {
		t.Fatalf("admitted tool: %v", err)
	}
	if _, err := NewTool(client, mustAdmission(t, client, "mcp.unadmitted"), nil); !errors.Is(err, ErrNotAdmitted) {
		t.Fatalf("an unadmitted tool must not even be constructible, got %v", err)
	}

	// the discovered-but-unadmitted tool, called by an id that has no admission record at all
	for _, toolID := range []string{"mcp.unadmitted", "mcp.does.not.exist"} {
		outcome, err := client.CallReadOnly(ctx(), toolID, map[string]any{"text": "x"})
		if !errors.Is(err, ErrNotAdmitted) {
			t.Fatalf("%s: an unadmitted tool must be refused, got %v", toolID, err)
		}
		if outcome.Sent || outcome.Started || outcome.RemoteToolCalls != 0 {
			t.Fatalf("%s: no remote call may be attempted: %+v", toolID, outcome)
		}
	}
	if count := fixture.observer.count("tools/call"); count != 0 {
		t.Fatalf("zero remote CallTool requests may reach the server, got %d (%v)", count,
			fixture.observer.snapshot())
	}
	if calls := readCalls(fixture.journal); len(calls) != 0 {
		t.Fatalf("the server must have served nothing: %+v", calls)
	}

	// the admitted tool still works, so the refusal above is not a blanket failure
	if outcome := admittedTool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-allowed"}); !outcome.AssertionSatisfied {
		t.Fatalf("the admitted tool must still work: %+v", outcome)
	}
	if fixture.observer.count("tools/call") != 1 {
		t.Fatalf("exactly one admitted call: %v", fixture.observer.snapshot())
	}
}

// TP06-04: no ToolSpec permission is inferred from an MCP capability or annotation, and a contradiction
// between a destructive server claim and a READ_ONLY admission is refused.
func TestTP0604CapabilityIsLocalAndContradictionIsRefused(t *testing.T) {
	fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
	local := []ToolAdmission{
		// the server claims readOnlyHint=true; the local decision is stricter and wins
		{ToolID: "mcp.withdraw", MCPToolName: "read_declared_readonly", Admitted: true,
			Capability: agentloop.CapabilityMutation, MutationKind: "workspace.withdraw",
			Authority: "owner:tp06"},
		// the server claims destructiveHint=true while the local admission says READ_ONLY: refused
		{ToolID: "mcp.destructive", MCPToolName: "write_declared_destructive", Admitted: true,
			Capability: agentloop.CapabilityReadOnly, Authority: "owner:tp06"},
	}
	client, err := Connect(ctx(), httpBinding(fixture.endpoint), local, nil, DialPolicy{})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = client.Close() }()

	// this test only inspects the declared capability; the seam is the real one, opened over an empty workspace
	tool, err := NewTool(client, mustAdmission(t, client, "mcp.withdraw"), openTestAuthorization(t, t.TempDir()))
	if err != nil {
		t.Fatalf("tool: %v", err)
	}
	spec := tool.Spec()
	if spec.Capability != agentloop.CapabilityMutation || spec.MutationKind != "workspace.withdraw" {
		t.Fatalf("the local admission must define the capability, got %+v", spec)
	}
	conflicts := AdmissionConflicts(client.Discovery(), local)
	if len(conflicts) == 0 {
		t.Fatal("the disagreement with the remote claim must be reported")
	}
	if !containsSubstring(conflicts, "readOnlyHint=true") {
		t.Fatalf("the read-only claim conflict must be named: %v", conflicts)
	}

	registry, err := agentloop.NewToolRegistry()
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	if _, err := RegisterAdmitted(registry, client, nil); !errors.Is(err, ErrNotAdmitted) {
		t.Fatalf("a destructive claim behind a READ_ONLY admission must be refused, got %v", err)
	}
	if _, ok := registry.Get("mcp.destructive"); ok {
		t.Fatal("the refused tool must not be registered")
	}

	// a mutation without a mutation kind is refused before any session work
	if err := fixtureBinding().ValidateAdmissions([]ToolAdmission{{ToolID: "mcp.x", MCPToolName: "echo",
		Admitted: true, Capability: agentloop.CapabilityMutation, Authority: "owner:tp06"}}); err == nil {
		t.Fatal("a mutating admission without a mutation kind must be refused")
	}
	// a capability that is not declared at all is refused
	if err := fixtureBinding().ValidateAdmissions([]ToolAdmission{{ToolID: "mcp.x", MCPToolName: "echo",
		Admitted: true, Authority: "owner:tp06"}}); err == nil {
		t.Fatal("an admission without an explicit capability must be refused")
	}
	if count := fixture.observer.count("tools/call"); count != 0 {
		t.Fatalf("none of the refused declarations may reach the server, got %d", count)
	}
}

// TP06-07: absent or wrong credentials, and forbidden HTTP egress or hosts, fail closed with zero forbidden
// network requests, and the secret never reaches a log, an error or a recorded structure.
func TestTP0607CredentialAndEgressBoundaries(t *testing.T) {
	t.Run("absent credential value", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true, requireToken: testToken})
		binding := httpBinding(fixture.endpoint, func(b *ServerBinding) {
			b.Credential = provider.CredentialRef{Kind: provider.CredentialEnv, Name: "MCP90_TOKEN"}
		})
		dials := &dialRecorder{}
		if _, err := Connect(ctx(), binding, admissions(), testResolver{}, DialPolicy{
			DialContext: dials.dial}); !errors.Is(err, ErrCredentialBoundary) {
			t.Fatalf("a declared credential that resolves to nothing must fail closed, got %v", err)
		}
		if dials.count() != 0 {
			t.Fatalf("no connection may be attempted: %v", dials.seen())
		}
		if fixture.requests() != 0 {
			t.Fatalf("the endpoint must receive nothing, got %d requests", fixture.requests())
		}
	})

	t.Run("wrong credential", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true, requireToken: testToken})
		const wrong = "mcp-wrong-token-4a7b"
		binding := httpBinding(fixture.endpoint, func(b *ServerBinding) {
			b.Credential = provider.CredentialRef{Kind: provider.CredentialEnv, Name: "MCP90_TOKEN"}
		})
		client, err := Connect(ctx(), binding, admissions(), testResolver{value: wrong}, DialPolicy{})
		if err == nil {
			_ = client.Close()
			t.Fatal("a rejected credential must not produce a usable session")
		}
		if strings.Contains(err.Error(), wrong) {
			t.Fatalf("the secret must never appear in an error: %v", err)
		}
		if fixture.observer.count("tools/call") != 0 {
			t.Fatalf("a rejected credential must not reach a tool call: %v", fixture.observer.snapshot())
		}
	})

	t.Run("credential is attached and never recorded", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true, requireToken: testToken})
		binding := httpBinding(fixture.endpoint, func(b *ServerBinding) {
			b.Credential = provider.CredentialRef{Kind: provider.CredentialEnv, Name: "MCP90_TOKEN"}
		})
		client, err := Connect(ctx(), binding, admissions(), testResolver{value: testToken}, DialPolicy{})
		if err != nil {
			t.Fatalf("connect with a valid credential: %v", err)
		}
		defer func() { _ = client.Close() }()
		authorization := fixture.observer.authorization()
		if len(authorization) == 0 || authorization[0] != "Bearer "+testToken {
			t.Fatalf("the credential must be presented by reference at request time: %v", authorization)
		}
		discovery := client.Discovery()
		if strings.Contains(describeDiscovery(discovery), testToken) {
			t.Fatal("the credential must never appear in the discovery record")
		}
		tool, err := NewTool(client, mustAdmission(t, client, "mcp.echo"), nil)
		if err != nil {
			t.Fatalf("tool: %v", err)
		}
		outcome := tool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-cred",
			Args: map[string]string{"text": "with-credential"}})
		if !outcome.AssertionSatisfied {
			t.Fatalf("the credential-bound call must work: %+v", outcome)
		}
		if strings.Contains(outcome.Stdout+outcome.Stderr+outcome.Summary, testToken) {
			t.Fatal("the secret must never appear in a tool outcome")
		}
	})

	t.Run("forbidden egress and hosts", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
		_, port := splitEndpoint(t, fixture.endpoint)

		// the declaration and the endpoint disagree about the host
		binding := httpBinding(fixture.endpoint, func(b *ServerBinding) { b.AllowedHosts = []string{"127.0.0.1"} })
		binding.Endpoint = "http://localhost:" + port + "/mcp"
		dials := &dialRecorder{}
		if _, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{DialContext: dials.dial}); !errors.Is(err,
			ErrEgressDenied) {
			t.Fatalf("a host outside the allowlist must be refused, got %v", err)
		}

		// LOCAL_ONLY with a name-shaped remote host: no DNS is attempted at all
		binding = httpBinding("https://mcp.internal.example/mcp", func(b *ServerBinding) {
			b.AllowPlainHTTP = false
		})
		if _, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{DialContext: dials.dial}); !errors.Is(err,
			ErrEgressDenied) {
			t.Fatalf("a non-local name must be refused under LOCAL_ONLY, got %v", err)
		}

		// LOCAL_ONLY with a public resolution of a local-looking name
		binding = httpBinding("http://localhost:"+port+"/mcp", func(b *ServerBinding) { b.AllowPlainHTTP = true })
		if _, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{
			ResolveAddr: func(_ context.Context, _ string) ([]netip.Addr, error) {
				return []netip.Addr{netip.MustParseAddr("203.0.113.9")}, nil
			}, DialContext: dials.dial}); !errors.Is(err, ErrEgressDenied) {
			t.Fatalf("a public resolution under LOCAL_ONLY must be refused, got %v", err)
		}

		// a boundary that does not name the endpoint host: refused, not silently widened
		binding = httpBinding(fixture.endpoint, func(b *ServerBinding) {
			b.Egress = provider.EgressPublicInternet
			b.AllowedHosts = []string{"api.example.com"}
		})
		if _, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{DialContext: dials.dial}); !errors.Is(err,
			ErrEgressDenied) {
			t.Fatalf("an endpoint outside the declared allowlist must be refused, got %v", err)
		}

		if dials.count() != 0 {
			t.Fatalf("no forbidden connection may be attempted: %v", dials.seen())
		}
		if fixture.requests() != 0 {
			t.Fatalf("the fixture endpoint must receive nothing, got %d requests", fixture.requests())
		}
	})

	t.Run("ownership stays external and secrets are redacted", func(t *testing.T) {
		binding := fixtureBinding()
		if err := binding.Validate(); err != nil {
			t.Fatalf("an UNKNOWN-owner declaration is legal: %v", err)
		}
		discovery := Discovery{ServerID: binding.ServerID, Ownership: binding.Owners}
		if err := discovery.OwnershipStaysExternal(); err != nil {
			t.Fatalf("UNKNOWN ownership must be accepted as a statement: %v", err)
		}
		claimed := Discovery{ServerID: binding.ServerID, Ownership: []provider.OwnerFact{
			{Dimension: provider.OwnerService, State: provider.OwnerKnown, Party: provider.PartyHyAgent,
				Basis: provider.BasisDeclaration, Source: "self-claim"}}}
		if err := claimed.OwnershipStaysExternal(); !errors.Is(err, ErrOwnershipClaim) {
			t.Fatalf("a self-claimed HyAgent ownership must be refused, got %v", err)
		}
		// silence about ownership is not a declaration
		silent := fixtureBinding()
		silent.Owners = nil
		if err := silent.Validate(); err == nil {
			t.Fatal("a binding that says nothing about ownership must be refused")
		}
		secret := provider.NewSecret("mcp-secret-value-2b8f1c", provider.CredentialRef{})
		redacted := Redact("authorization: Bearer mcp-secret-value-2b8f1c at /mcp", secret)
		if strings.Contains(redacted, "mcp-secret-value-2b8f1c") {
			t.Fatalf("redaction must remove the secret: %q", redacted)
		}
		if !strings.Contains(redacted, secretMarker) {
			t.Fatalf("redaction must leave a visible marker: %q", redacted)
		}
	})
}

// dialRecorder observes the addresses a transport really dialled.
type dialRecorder struct {
	addresses []string
}

func (d *dialRecorder) dial(_ context.Context, _ string, address string) (net.Conn, error) {
	d.addresses = append(d.addresses, address)
	return nil, errors.New("dial recorder refuses everything")
}

func (d *dialRecorder) count() int { return len(d.addresses) }
func (d *dialRecorder) seen() []string {
	return append([]string{}, d.addresses...)
}

func fixtureBinding() ServerBinding {
	return ServerBinding{ServerID: testServerID, Transport: TransportStreamableHTTP,
		Endpoint: "https://127.0.0.1:8443/mcp", Egress: provider.EgressLocalOnly,
		Credential: provider.CredentialRef{Kind: provider.CredentialNone}, Owners: unknownOwners(),
		Provenance: testProvenance(), Revision: 1}
}

func splitEndpoint(t *testing.T, endpoint string) (string, string) {
	t.Helper()
	withoutScheme := strings.TrimPrefix(strings.TrimPrefix(endpoint, "https://"), "http://")
	hostPort := strings.SplitN(withoutScheme, "/", 2)[0]
	parts := strings.SplitN(hostPort, ":", 2)
	if len(parts) != 2 {
		t.Fatalf("unexpected endpoint %q", endpoint)
	}
	return parts[0], parts[1]
}

func describeDiscovery(discovery Discovery) string {
	var builder strings.Builder
	builder.WriteString(discovery.ServerID + discovery.ObservedName + discovery.NegotiatedVersion +
		discovery.SessionID)
	for _, tool := range discovery.Tools {
		builder.WriteString(tool.Name + tool.Description + string(tool.InputSchema))
	}
	return builder.String()
}

func containsSubstring(values []string, want string) bool {
	for _, value := range values {
		if strings.Contains(value, want) {
			return true
		}
	}
	return false
}
