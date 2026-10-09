package mcpinterop

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
)

// TP06-01: the official SDK client launches a real controlled child MCP server, discovers tools, invokes a
// read-only tool, reports actual process/transport facts, and cleans the child up on exit and cancel.
func TestTP0601StdioRealChildProcess(t *testing.T) {
	journal := journalPath(t)
	binding := stdioBinding(t, journal)
	client, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{})
	if err != nil {
		t.Fatalf("connect over stdio: %v", err)
	}
	discovery := client.Discovery()

	if discovery.Transport != TransportStdio {
		t.Fatalf("transport must be reported truthfully, got %s", discovery.Transport)
	}
	if discovery.ProcessID == 0 {
		t.Fatal("a stdio session must report the child process id it really started")
	}
	info, err := os.Stat(discovery.ResolvedExe)
	if err != nil || info.IsDir() {
		t.Fatalf("the reported executable must really resolve: %v (%s)", err, discovery.ResolvedExe)
	}
	if discovery.NegotiatedVersion != protocolStatelessVersion {
		t.Fatalf("the official SDK client negotiates the stateless revision over stdio too, got %q",
			discovery.NegotiatedVersion)
	}
	if discovery.ProtocolModel != ProtocolStateless {
		t.Fatalf("protocol model: %s", discovery.ProtocolModel)
	}
	names := observedNames(discovery)
	for _, want := range []string{"echo", "write_note", "slow_read", "big_read"} {
		if !contains(names, want) {
			t.Fatalf("tool %s was not discovered: %v", want, names)
		}
	}
	echo, ok := client.ObservedTool("echo")
	if !ok || echo.ReadOnlyHint == nil || !*echo.ReadOnlyHint {
		t.Fatalf("the remote read-only claim must be recorded: %+v", echo)
	}
	note, ok := client.ObservedTool("write_note")
	if !ok || note.ReadOnlyHint == nil || *note.ReadOnlyHint {
		t.Fatalf("the remote mutation claim must be recorded: %+v", note)
	}
	if len(echo.InputSchema) == 0 || echo.SchemaTruncated {
		t.Fatalf("the declared schema must be recorded within bounds: %+v", echo)
	}

	tool, err := NewTool(client, mustAdmission(t, client, "mcp.echo"), nil)
	if err != nil {
		t.Fatalf("tool: %v", err)
	}
	outcome := tool.Invoke(ctx(), agentloop.ToolRequest{InvocationID: "inv-1", ExecutionID: "exec-1",
		WorkID: "work-1", GoalID: "goal-1", GoalRevision: 1, ActionID: "act-1",
		Args: map[string]string{"text": "hello"}})
	if outcome.Resolution != agentloop.ResolutionResolved || !outcome.Started {
		t.Fatalf("a served read-only call must be resolved and started: %+v", outcome)
	}
	if !outcome.AssertionSatisfied || outcome.ExitStatus != 0 {
		t.Fatalf("the semantic assertion must be satisfied: %+v", outcome)
	}
	if outcome.SideEffect != agentloop.SideEffectNotStarted {
		t.Fatalf("a read-only MCP call must not claim a side effect: %s", outcome.SideEffect)
	}
	if outcome.Transport != string(TransportStdio) || outcome.ResolvedExecutable != discovery.ResolvedExe {
		t.Fatalf("the outcome must report the real transport and executable: %+v", outcome)
	}
	if !strings.Contains(outcome.Stdout, "echo_ok") {
		t.Fatalf("the real result content must be reported: %q", outcome.Stdout)
	}
	calls := readCalls(journal)
	if countCalls(journal, "echo") != 1 {
		t.Fatalf("exactly one remote tool call must be served by the child: %+v", calls)
	}
	started := false
	for _, call := range calls {
		if call.Tool == childStartedMarker {
			started = true
			if call.PID != discovery.ProcessID {
				t.Fatalf("the startup marker must come from the reported child: journal pid=%d reported=%d",
					call.PID, discovery.ProcessID)
			}
		}
		if call.Tool == "echo" && call.PID != discovery.ProcessID {
			t.Fatalf("the served call must come from the reported child: journal pid=%d reported=%d", call.PID,
				discovery.ProcessID)
		}
	}
	if !started {
		t.Fatal("the child process must really have started and recorded its startup marker")
	}

	if err := client.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if !client.ChildExited() {
		t.Fatal("closing the session must reap the child process")
	}
	if outcome := tool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-2"}); outcome.Started {
		t.Fatal("a closed session must not serve another call")
	}
	if countCalls(journal, "echo") != 1 {
		t.Fatal("no call may reach the child after the session closed")
	}
}

// TP06-02: the official SDK client and a real stateless Streamable HTTP server negotiate 2026-07-28, with
// server/discover, per-request _meta, and no dependence on a legacy stateful session.
func TestTP0602StreamableHTTPStatelessNegotiation(t *testing.T) {
	fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
	client, err := Connect(ctx(), httpBinding(fixture.endpoint), admissions(), nil, DialPolicy{})
	if err != nil {
		t.Fatalf("connect over streamable HTTP: %v", err)
	}
	defer func() { _ = client.Close() }()
	discovery := client.Discovery()

	if discovery.NegotiatedVersion != protocolStatelessVersion || discovery.ProtocolModel != ProtocolStateless {
		t.Fatalf("the stateless revision must be negotiated: version=%q model=%s",
			discovery.NegotiatedVersion, discovery.ProtocolModel)
	}
	if discovery.SessionID != "" {
		t.Fatalf("a stateless session must not depend on a session identity, got %q", discovery.SessionID)
	}
	if fixture.observer.count("server/discover") == 0 {
		t.Fatalf("the discovery RPC must really be exercised: %v", fixture.observer.snapshot())
	}
	if fixture.observer.count("tools/list") != 1 {
		t.Fatalf("exactly one bounded listing must be issued: %v", fixture.observer.snapshot())
	}
	versions := fixture.observer.versions()
	if len(versions) == 0 {
		t.Fatal("every 2026-07-28 request must carry per-request _meta instead of a handshake")
	}
	for _, seen := range versions {
		if !strings.HasSuffix(seen, "="+protocolStatelessVersion) {
			t.Fatalf("each request must carry the negotiated version in _meta: %v", versions)
		}
	}
	if !contains(versions, "server/discover="+protocolStatelessVersion) ||
		!contains(versions, "tools/list="+protocolStatelessVersion) {
		t.Fatalf("discovery and listing must be request-scoped: %v", versions)
	}

	tool, err := NewTool(client, mustAdmission(t, client, "mcp.echo"), nil)
	if err != nil {
		t.Fatalf("tool: %v", err)
	}
	outcome := tool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-http", Args: map[string]string{"text": "x"}})
	if !outcome.AssertionSatisfied || outcome.ExitStatus != 0 {
		t.Fatalf("the served HTTP call must satisfy its assertion: %+v", outcome)
	}
	if countCalls(fixture.journal, "echo") != 1 {
		t.Fatalf("exactly one real remote call must be served: %+v", readCalls(fixture.journal))
	}
	if fixture.observer.count("tools/call") != 1 {
		t.Fatalf("exactly one tools/call must reach the server: %v", fixture.observer.snapshot())
	}
	if !contains(fixture.observer.versions(), "tools/call="+protocolStatelessVersion) {
		t.Fatalf("the work request must carry per-request _meta as well: %v", fixture.observer.versions())
	}
	if client.RequestCount() == 0 {
		t.Fatal("the guarded HTTP client must report the requests it really wrote")
	}
	for _, dial := range client.Dials() {
		if !strings.HasPrefix(dial, "127.0.0.1:") {
			t.Fatalf("LOCAL_ONLY must dial only the validated loopback address, got %q", dial)
		}
	}
}

// TP06-03: an older-compatible peer negotiates a supported downgrade through initialize, and a peer with no
// mutually supported version fails honestly instead of producing a fabricated PASS.
func TestTP0603LegacyNegotiationAndIncompatiblePeer(t *testing.T) {
	legacy := newHTTPFixture(t, fixtureOptions{stateless: false, versions: []string{"2025-06-18"}})
	binding := httpBinding(legacy.endpoint, func(b *ServerBinding) { b.ExpectProtocol = ProtocolStateless })
	client, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{})
	if err != nil {
		t.Fatalf("connect to the legacy peer: %v", err)
	}
	discovery := client.Discovery()
	if discovery.NegotiatedVersion != "2025-06-18" {
		t.Fatalf("the downgrade must be negotiated honestly, got %q", discovery.NegotiatedVersion)
	}
	if discovery.ProtocolModel != ProtocolLegacy {
		t.Fatalf("the downgrade must be reported as the legacy model, got %s", discovery.ProtocolModel)
	}
	if !discovery.ProtocolMismatch {
		t.Fatal("an expectation mismatch must be reported instead of hidden")
	}
	if discovery.SessionID == "" {
		t.Fatal("the legacy model uses a session identity; the absence must be reported truthfully")
	}
	if legacy.observer.count("initialize") == 0 {
		t.Fatalf("the legacy handshake must really happen: %v", legacy.observer.snapshot())
	}
	tool, err := NewTool(client, mustAdmission(t, client, "mcp.echo"), nil)
	if err != nil {
		t.Fatalf("tool: %v", err)
	}
	if outcome := tool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-legacy"}); !outcome.AssertionSatisfied {
		t.Fatalf("a downgraded session must still serve a real call: %+v", outcome)
	}
	if countCalls(legacy.journal, "echo") != 1 {
		t.Fatalf("exactly one real call over the legacy model: %+v", readCalls(legacy.journal))
	}
	if err := client.Close(); err != nil {
		t.Fatalf("close legacy session: %v", err)
	}

	// a peer that advertises no version any client supports: the connect must fail, with no fake success
	endpoint, peerRequests, peerToolCalls := newIncompatiblePeer(t)
	if _, err := Connect(ctx(), httpBinding(endpoint), admissions(), nil, DialPolicy{}); err == nil {
		t.Fatal("an incompatible peer must not produce a session")
	} else if !errors.Is(err, ErrTransport) && !errors.Is(err, ErrProtocol) {
		t.Fatalf("the failure must be classified honestly, got %v", err)
	}
	if peerRequests() == 0 {
		t.Fatal("the client must really have attempted the exchange")
	}
	if peerToolCalls() != 0 {
		t.Fatal("an incompatible peer must never be sent a tools/call")
	}
}

// TP06-08: the deprecated roots/sampling/logging features are absent from the runtime's dependencies and the
// MCP session identity is never Goal, Work, Execution or Evidence identity.
func TestTP0608DeprecatedFeaturesAbsentAndIdentityIndependent(t *testing.T) {
	legacy := newHTTPFixture(t, fixtureOptions{stateless: false, versions: []string{"2025-11-25"}})
	client, err := Connect(ctx(), httpBinding(legacy.endpoint), admissions(), nil, DialPolicy{})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = client.Close() }()
	discovery := client.Discovery()

	if !contains(discovery.Capabilities, "tools") {
		t.Fatalf("the tools capability must be recorded: %v", discovery.Capabilities)
	}
	for _, capability := range discovery.Capabilities {
		if strings.HasPrefix(capability, "sampling") || strings.HasPrefix(capability, "roots") {
			t.Fatalf("a deprecated capability must not become a dependency: %v", discovery.Capabilities)
		}
	}
	for _, method := range legacy.observer.snapshot() {
		if strings.HasPrefix(method, "sampling/") || strings.HasPrefix(method, "roots/") {
			t.Fatalf("the client must not use a deprecated feature: %v", legacy.observer.snapshot())
		}
	}
	if discovery.SessionID == "" {
		t.Fatal("the fixture must expose a real session identity for this proof")
	}

	tool, err := NewTool(client, mustAdmission(t, client, "mcp.echo"), nil)
	if err != nil {
		t.Fatalf("tool: %v", err)
	}
	spec := tool.Spec()
	if strings.Contains(spec.ToolID, discovery.SessionID) ||
		strings.Contains(spec.Summary, discovery.SessionID) {
		t.Fatalf("session identity must never become tool identity: %+v", spec)
	}
	request := agentloop.ToolRequest{InvocationID: "inv-8", ExecutionID: "exec-8", WorkID: "work.goal-8",
		GoalID: "goal-8", GoalRevision: 4, ActionID: "act-8",
		TargetResourceID: "resource-8", Args: map[string]string{"text": "identity"}}
	outcome := tool.Invoke(ctx(), request)
	if !outcome.AssertionSatisfied {
		t.Fatalf("tools must work without the deprecated features: %+v", outcome)
	}
	if strings.Contains(outcome.Stdout, discovery.SessionID) {
		t.Fatal("the result must not carry the session identity")
	}
}

func observedNames(discovery Discovery) []string {
	names := make([]string, 0, len(discovery.Tools))
	for _, tool := range discovery.Tools {
		names = append(names, tool.Name)
	}
	return names
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func mustAdmission(t *testing.T, client *Client, toolID string) ToolAdmission {
	t.Helper()
	admission, ok := client.AdmissionFor(toolID)
	if !ok {
		t.Fatalf("tool %s has no admission record", toolID)
	}
	return admission
}
