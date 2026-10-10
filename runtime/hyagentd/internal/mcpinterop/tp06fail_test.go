package mcpinterop

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
)

// TP06-06: cancel, timeout, stdio EOF and HTTP disconnect are classified honestly, with no ghost PASS, and a
// started mutating call keeps an UNKNOWN side effect so the accepted non-replay fence applies.
func TestTP0606FailureClassification(t *testing.T) {
	t.Run("cancelled before dispatch", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
		client, err := Connect(ctx(), httpBinding(fixture.endpoint), admissions(), nil, DialPolicy{})
		if err != nil {
			t.Fatalf("connect: %v", err)
		}
		defer func() { _ = client.Close() }()
		cancelled, cancel := context.WithCancel(ctx())
		cancel()
		// the internal dispatch with an already authorized loop path is exercised directly: this test proves the
		// cancellation classification, and it uses no allow-all authorization double (R2: the action-scope proof
		// uses the real factstore implementation)
		outcome, err := client.dispatch(cancelled, "mcp.note", map[string]any{"text": "cancelled"}, true)
		if err == nil || !errors.Is(err, ErrLifecycle) {
			t.Fatalf("a cancelled dispatch must be refused with the lifecycle error: %v", err)
		}
		if outcome.Started || outcome.Ambiguous || outcome.Refusal != RefusalPolicy {
			t.Fatalf("a call refused before dispatch must not be started or uncertain: %+v", outcome)
		}
		if outcome.Sent {
			t.Fatal("nothing was sent, so nothing may be claimed")
		}
		if countCalls(fixture.journal, "write_note") != 0 {
			t.Fatal("no mutating request may reach the server")
		}
	})

	t.Run("timeout during a mutating call", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
		binding := httpBinding(fixture.endpoint, func(b *ServerBinding) { b.CallTimeout = 200 * time.Millisecond })
		// the local admission decides the capability: the deliberately slow remote tool is declared a mutation
		// here, which is exactly how a locally stricter declaration applies to a read-only-claiming tool
		local := []ToolAdmission{{ToolID: "mcp.slow_note", MCPToolName: "slow_read", Admitted: true,
			Capability: agentloop.CapabilityMutation, MutationKind: "workspace.slow", Authority: "owner:tp06"}}
		client, err := Connect(ctx(), binding, local, nil, DialPolicy{})
		if err != nil {
			t.Fatalf("connect: %v", err)
		}
		defer func() { _ = client.Close() }()
		slowCtx, cancel := context.WithTimeout(ctx(), 150*time.Millisecond)
		defer cancel()
		outcome, err := client.dispatch(slowCtx, "mcp.slow_note", map[string]any{}, true)
		if !outcome.Started || !outcome.Ambiguous || !outcome.Sent {
			t.Fatalf("a timed-out call that was written must be reported as started and ambiguous: %+v (%v)",
				outcome, err)
		}
		if outcome.RemoteToolCalls != 1 {
			t.Fatalf("exactly one remote call must have been written: %+v", outcome)
		}
		if outcome.Error == nil {
			t.Fatal("a timeout is an error, never a success")
		}
		// The server records its invocation asynchronously, so asserting the instant the client-side timeout
		// fires is a real race in the fixture: it loses the record whenever the handler is slowed down (the
		// race detector is enough). Wait for the real effect, then assert it exactly once.
		invocationDeadline := time.Now().Add(10 * time.Second)
		for countCalls(fixture.journal, "slow_read") != 1 && time.Now().Before(invocationDeadline) {
			time.Sleep(20 * time.Millisecond)
		}
		if countCalls(fixture.journal, "slow_read") != 1 {
			t.Fatalf("the slow tool must really have been invoked once: %+v", readCalls(fixture.journal))
		}
	})

	t.Run("HTTP disconnect after the request", func(t *testing.T) {
		endpoint, toolCalls := newDropFixture(t)
		client, err := Connect(ctx(), httpBinding(endpoint), admissions(), nil, DialPolicy{})
		if err != nil {
			t.Fatalf("connect: %v", err)
		}
		defer func() { _ = client.Close() }()
		outcome, err := client.dispatch(ctx(), "mcp.note", map[string]any{"text": "dropped"}, true)
		if toolCalls() == 0 {
			t.Fatal("the request must really have been written before the peer dropped it")
		}
		if !outcome.Started || !outcome.Ambiguous || !outcome.Sent || outcome.Error == nil {
			t.Fatalf("a dropped mutating call must stay ambiguous: %+v (%v)", outcome, err)
		}
		if outcome.RemoteToolCalls != 1 {
			t.Fatalf("exactly one remote call must have been written: %+v", outcome)
		}
		if outcome.Content != "" {
			t.Fatalf("a dropped call must never carry a result payload: %q", outcome.Content)
		}
	})

	t.Run("stdio EOF after the child exits", func(t *testing.T) {
		journal := journalPath(t)
		client, err := Connect(ctx(), stdioBinding(t, journal), admissions(), nil, DialPolicy{})
		if err != nil {
			t.Fatalf("connect: %v", err)
		}
		defer func() { _ = client.Close() }()
		exitTool, err := NewTool(client, mustAdmission(t, client, "mcp.exit"), nil)
		if err != nil {
			t.Fatalf("tool: %v", err)
		}
		if outcome := exitTool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-exit"}); !outcome.AssertionSatisfied {
			t.Fatalf("the exit tool must be served before the child leaves: %+v", outcome)
		}
		// the child is gone: the next call must fail honestly instead of reporting a ghost success
		deadline := time.Now().Add(10 * time.Second)
		echoTool, err := NewTool(client, mustAdmission(t, client, "mcp.echo"), nil)
		if err != nil {
			t.Fatalf("tool: %v", err)
		}
		var outcome agentloop.ToolOutcome
		for time.Now().Before(deadline) {
			outcome = echoTool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-after-exit"})
			if !outcome.AssertionSatisfied {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if outcome.AssertionSatisfied {
			t.Fatal("a call to an exited child must never be a PASS")
		}
		if outcome.SideEffect != agentloop.SideEffectNotStarted {
			t.Fatalf("a read-only call may not claim a side effect: %s", outcome.SideEffect)
		}
	})
}

// TP06-09: bounded responses, bounded frames, timeouts and cleanup are enforced, and a bound is never a PASS.
func TestTP0609BoundsTimeoutsAndCleanup(t *testing.T) {
	t.Run("response bound is enforced", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
		binding := httpBinding(fixture.endpoint, func(b *ServerBinding) { b.MaxResponseBytes = 4096 })
		client, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{})
		if err != nil {
			t.Fatalf("connect: %v", err)
		}
		defer func() { _ = client.Close() }()
		tool, err := NewTool(client, mustAdmission(t, client, "mcp.big"), nil)
		if err != nil {
			t.Fatalf("tool: %v", err)
		}
		outcome := tool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-big"})
		if outcome.AssertionSatisfied {
			t.Fatalf("an oversized result must not become a PASS: %+v", outcome)
		}
		if len(outcome.Stdout) > binding.MaxResponseBytes {
			t.Fatalf("the recorded content must respect the bound: %d bytes", len(outcome.Stdout))
		}
		if !strings.Contains(outcome.Stderr+outcome.Summary, "bound") {
			t.Fatalf("the refusal must be reported as a bound violation: %+v", outcome)
		}
	})

	t.Run("frame bound is enforced by the transport", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
		binding := httpBinding(fixture.endpoint, func(b *ServerBinding) { b.MaxEventBytes = 2048 })
		client, err := Connect(ctx(), binding, admissions(), nil, DialPolicy{})
		if err != nil {
			t.Fatalf("connect: %v", err)
		}
		defer func() { _ = client.Close() }()
		tool, err := NewTool(client, mustAdmission(t, client, "mcp.big"), nil)
		if err != nil {
			t.Fatalf("tool: %v", err)
		}
		if outcome := tool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-frame"}); outcome.AssertionSatisfied {
			t.Fatalf("a frame beyond the bound must not become a PASS: %+v", outcome)
		}
	})

	t.Run("declared read-only error is not a PASS", func(t *testing.T) {
		fixture := newHTTPFixture(t, fixtureOptions{stateless: true})
		client, err := Connect(ctx(), httpBinding(fixture.endpoint), admissions(), nil, DialPolicy{})
		if err != nil {
			t.Fatalf("connect: %v", err)
		}
		defer func() { _ = client.Close() }()
		tool, err := NewTool(client, mustAdmission(t, client, "mcp.fail"), nil)
		if err != nil {
			t.Fatalf("tool: %v", err)
		}
		outcome := tool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-fail"})
		if outcome.AssertionSatisfied || outcome.ExitStatus == 0 {
			t.Fatalf("a remote tool error is COMMAND_FAILED, never PASS: %+v", outcome)
		}
		if outcome.Resolution != agentloop.ResolutionResolved || !outcome.Started {
			t.Fatalf("the call really ran and must be reported as such: %+v", outcome)
		}
	})

	t.Run("cleanup after cancel and repeat", func(t *testing.T) {
		journal := journalPath(t)
		client, err := Connect(ctx(), stdioBinding(t, journal), admissions(), nil, DialPolicy{})
		if err != nil {
			t.Fatalf("connect: %v", err)
		}
		echoTool, err := NewTool(client, mustAdmission(t, client, "mcp.echo"), nil)
		if err != nil {
			t.Fatalf("tool: %v", err)
		}
		for attempt := 0; attempt < 3; attempt++ {
			outcome := echoTool.Invoke(ctx(), agentloop.ToolRequest{ActionID: "act-repeat"})
			if !outcome.AssertionSatisfied {
				t.Fatalf("attempt %d must be served: %+v", attempt, outcome)
			}
		}
		if countCalls(journal, "echo") != 3 {
			t.Fatalf("exactly three bounded calls must be served: %+v", readCalls(journal))
		}
		slowTool, err := NewTool(client, mustAdmission(t, client, "mcp.slow"), nil)
		if err != nil {
			t.Fatalf("tool: %v", err)
		}
		slowCtx, cancel := context.WithTimeout(ctx(), 100*time.Millisecond)
		_ = slowTool.Invoke(slowCtx, agentloop.ToolRequest{ActionID: "act-slow"})
		cancel()
		if err := client.Close(); err != nil {
			t.Fatalf("close: %v", err)
		}
		if !client.ChildExited() {
			t.Fatal("closing after a cancelled call must reap the child")
		}
	})
}

// TP06-07 continues here: a durable record must not contain the credential, and the endpoint the run used must
// not be reachable outside its declaration.
func TestTP0607SecretNeverReachesDurableState(t *testing.T) {
	fixture := newHTTPFixture(t, fixtureOptions{stateless: true, requireToken: testToken})
	workspace := t.TempDir()
	binding := httpBinding(fixture.endpoint, func(b *ServerBinding) {
		b.Credential = provider.CredentialRef{Kind: provider.CredentialEnv, Name: "MCP90_TOKEN"}
	})
	run, err := runWorkWithMCPTool(t, workspace, binding, testResolver{value: testToken},
		"mcp.note", map[string]string{"text": "durable-note"})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if run.outcome.WorkState != agentloop.WorkSucceeded {
		t.Fatalf("the work must succeed with an admitted mutation: %+v", run.outcome)
	}
	// the durable facts must contain neither the credential nor the remote session identity
	raw, err := os.ReadFile(run.loop.DBPath())
	if err != nil {
		t.Fatalf("read the durable event store: %v", err)
	}
	if strings.Contains(string(raw), testToken) {
		t.Fatal("the credential must never be written into durable state")
	}
	if run.sessionID != "" && strings.Contains(string(raw), run.sessionID) {
		t.Fatal("the MCP session identity must never become durable Goal/Work identity")
	}
}
