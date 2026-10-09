package mcpinterop

import (
	"os"
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
)

const (
	tp06GoalID   = "goal-mcp-interop"
	tp06WorkID   = "work.mcp.dispatch"
	tp06Evidence = "ev.mcp"
)

func tp06Contract() goalguard.GoalContract {
	return goalguard.GoalContract{
		Why:              "interoperate with external MCP servers without widening authority",
		StateChange:      "MCP tools are reachable through the admitted Native Agent Loop path",
		ExpectedOutcome:  "an admitted MCP tool call produces durable, truthful result evidence",
		Scope:            []string{"work.mcp"},
		OutOfScope:       []string{"mcp.governance.wrapper"},
		Invariants:       []string{"an MCP response alone never closes a Work"},
		RequiredEvidence: []string{tp06Evidence},
		Acceptance:       []string{"the durable result is reviewed by the Owner"},
		StopConditions:   []string{"STOP_IF_CANCELLED"},
		BlockingBoundary: "blocked only when the external MCP server is unavailable",
		HumanDecisions:   []string{"scope change"},
	}
}

type mcpRun struct {
	outcome   agentloop.RunOutcome
	work      agentloop.Work
	execution agentloop.Execution
	result    agentloop.Result
	sessionID string
	journal   string
	notePath  string
	loop      *agentloop.Loop
	client    *Client
}

// runWorkWithMCPTool drives one Work through the accepted Native Agent Loop with an MCP tool registered in the
// accepted tool registry: the loop owns admission, the invocation, the durable Result/Evidence and the
// uncertainty fence, and this package only supplies the tool.
func runWorkWithMCPTool(t *testing.T, workspace string, binding ServerBinding,
	resolver provider.CredentialResolver, toolID string, args map[string]string) (mcpRun, error) {
	t.Helper()
	run := mcpRun{}
	guard, err := goalguard.Open(ctx(), workspace)
	if err != nil {
		return run, err
	}
	t.Cleanup(func() { _ = guard.Close() })
	if _, err := guard.BootstrapGoal(ctx(), tp06GoalID, tp06Contract()); err != nil {
		return run, err
	}
	client, err := Connect(ctx(), binding, admissions(), resolver, DialPolicy{})
	if err != nil {
		return run, err
	}
	run.client = client
	t.Cleanup(func() { _ = client.Close() })
	registry, err := agentloop.NewToolRegistry()
	if err != nil {
		return run, err
	}
	// the real authorization seam: a mutating MCP tool is dispatchable only while the accepted loop durably
	// records this exact invocation under an ALLOW admission
	if _, err := RegisterAdmitted(registry, client, openTestAuthorization(t, workspace)); err != nil {
		return run, err
	}
	scripted := agentloop.NewScriptedProvider()
	loop, err := agentloop.Open(ctx(), workspace, agentloop.Options{Provider: scripted, Tools: registry})
	if err != nil {
		return run, err
	}
	run.loop = loop
	t.Cleanup(func() { _ = loop.Close() })

	admission, ok := client.AdmissionFor(toolID)
	if !ok {
		t.Fatalf("tool %s has no admission record", toolID)
	}
	// No AdvancesEvidence is declared on purpose: an MCP tool result is a Result, never workspace Evidence, so
	// a Work must not claim that this call produces the goal's evidence. Completion then rests on the accepted
	// obligation mapping (an admitted, genuinely applied action), not on the remote answer.
	work, err := loop.RegisterWork(ctx(), agentloop.Work{
		WorkID: tp06WorkID, Title: "dispatch one MCP tool call", WorkClass: "work.mcp",
		ActionClass: "work.mcp", ServesOutcome: tp06Contract().ExpectedOutcome,
		MutatesWorkspace: admission.Capability == agentloop.CapabilityMutation,
	})
	if err != nil {
		return run, err
	}
	run.work = work
	scripted.Script(tp06WorkID, agentloop.ProviderResponse{Proposals: []agentloop.ToolProposal{
		{ActionID: "act-mcp", ToolID: toolID, Args: args}}},
		agentloop.ProviderResponse{Final: true, Summary: "the MCP tool was dispatched"})
	outcome, runErr := loop.RunWork(ctx(), tp06WorkID, agentloop.Budget{MaxTurns: 4, MaxToolInvocations: 4})
	run.outcome = outcome
	current, err := loop.CurrentWork(ctx(), tp06WorkID)
	if err != nil {
		return run, err
	}
	run.work = current
	if len(current.ExecutionIDs) > 0 {
		execution, err := loop.CurrentExecution(ctx(), current.ExecutionIDs[len(current.ExecutionIDs)-1])
		if err != nil {
			return run, err
		}
		run.execution = execution
		if len(execution.ResultIDs) > 0 {
			result, err := loop.CurrentResult(ctx(), execution.ResultIDs[len(execution.ResultIDs)-1])
			if err != nil {
				return run, err
			}
			run.result = result
		}
	}
	run.sessionID = client.Discovery().SessionID
	return run, runErr
}

// TP06-05: an admitted agentloop tool performs one real official-SDK CallTool and the accepted loop writes a
// durable, truthful Result and Evidence under a stable Goal/Work, without writing Acceptance.
func TestTP0605AdmittedMCPToolProducesDurableResult(t *testing.T) {
	// the legacy peer is used on purpose: it has a real remote session identity, so "the MCP session is not
	// Goal/Work identity" is provable rather than vacuous
	fixture := newHTTPFixture(t, fixtureOptions{stateless: false, versions: []string{"2025-11-25"}})
	workspace := t.TempDir()
	run, err := runWorkWithMCPTool(t, workspace, httpBinding(fixture.endpoint), nil, "mcp.note",
		map[string]string{"text": "durable-mcp-note"})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if run.outcome.WorkState != agentloop.WorkSucceeded {
		t.Fatalf("the work must succeed: %+v", run.outcome)
	}
	if run.outcome.CompletionBasis == "" || len(run.outcome.CompletionFacts) == 0 {
		t.Fatalf("success must carry its auditable basis: %+v", run.outcome)
	}
	if countCalls(fixture.journal, "write_note") != 1 {
		t.Fatalf("exactly one real remote mutation must be served: %+v", readCalls(fixture.journal))
	}
	if fixture.observer.count("tools/call") != 1 {
		t.Fatalf("exactly one tools/call must reach the server: %v", fixture.observer.snapshot())
	}
	note, err := os.ReadFile(fixture.notePath)
	if err != nil {
		t.Fatalf("the mutation must have a real effect: %v", err)
	}
	if !strings.Contains(string(note), "durable-mcp-note") {
		t.Fatalf("the remote effect must be observable: %q", string(note))
	}

	// the durable Result is written by the accepted loop and refers to this Goal/Work, not to the MCP session
	if run.result.ResultID == "" {
		t.Fatal("a durable Result must exist for the executed invocation")
	}
	if run.result.WorkID != run.work.WorkID || run.result.GoalID != tp06GoalID {
		t.Fatalf("the durable Result must carry the stable Goal/Work identity: %+v", run.result)
	}
	if run.result.GoalRevision != run.work.GoalRevisionAtRegistration {
		t.Fatalf("the goal revision must stay stable across the MCP call: result=%d work=%d",
			run.result.GoalRevision, run.work.GoalRevisionAtRegistration)
	}
	if run.result.ToolID != "mcp.note" || run.result.Transport != string(TransportStreamableHTTP) {
		t.Fatalf("the durable Result must name the real tool and transport: %+v", run.result)
	}
	if !run.result.ProcessStarted || !run.result.AssertionSatisfied ||
		run.result.SideEffect != agentloop.SideEffectApplied {
		t.Fatalf("the durable Result must report the real execution truth: %+v", run.result)
	}
	if run.result.StdoutDigest == "" || run.result.RecordedAt.IsZero() {
		t.Fatalf("the Result must be a real durable record: %+v", run.result)
	}
	if run.sessionID == "" {
		t.Fatal("this fixture must expose a session identity for the independence proof")
	}
	if strings.Contains(run.result.ResultID+run.result.ToolID+run.result.Transport+
		run.result.ResolvedExecutable+run.result.StdoutExcerpt, run.sessionID) {
		t.Fatal("the MCP session identity must not become Result identity")
	}
	authored, err := run.loop.RequirementAccepted(ctx(), "req.mcp")
	if err != nil {
		t.Fatalf("requirement status: %v", err)
	}
	if authored {
		t.Fatal("an MCP response must never write Requirement Acceptance")
	}
	schema, err := run.loop.SchemaVersion(ctx())
	if err != nil {
		t.Fatalf("schema version: %v", err)
	}
	if schema != 11 {
		t.Fatalf("the accepted Factstore schema must stay 11, got %d", schema)
	}
	// the durable event store must not contain the credential or the session identity
	raw, err := os.ReadFile(run.loop.DBPath())
	if err != nil {
		t.Fatalf("read durable state: %v", err)
	}
	if strings.Contains(string(raw), run.sessionID) {
		t.Fatal("the MCP session identity must never be persisted as durable identity")
	}
}

// TP06-05 negative: with no local admission for the mutating tool, the loop cannot dispatch it, so the server
// receives zero mutating calls and the Work does not succeed.
func TestTP0605UnadmittedMutationNeverReachesTheServer(t *testing.T) {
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
	local := []ToolAdmission{{ToolID: "mcp.echo", MCPToolName: "echo", Admitted: true,
		Capability: agentloop.CapabilityReadOnly, Authority: "owner:tp06"},
		{ToolID: "mcp.note", MCPToolName: "write_note", Admitted: false,
			Capability: agentloop.CapabilityMutation, MutationKind: "workspace.append"}}
	client, err := Connect(ctx(), httpBinding(fixture.endpoint), local, nil, DialPolicy{})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = client.Close() }()
	registry, err := agentloop.NewToolRegistry()
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	registered, err := RegisterAdmitted(registry, client, nil)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if len(registered) != 1 || registered[0] != "mcp.echo" {
		t.Fatalf("only the admitted tool may be registered: %v", registered)
	}
	scripted := agentloop.NewScriptedProvider()
	loop, err := agentloop.Open(ctx(), workspace, agentloop.Options{Provider: scripted, Tools: registry})
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	defer func() { _ = loop.Close() }()
	if _, err := loop.RegisterWork(ctx(), agentloop.Work{WorkID: tp06WorkID, Title: "unadmitted mutation",
		WorkClass: "work.mcp", ActionClass: "work.mcp", ServesOutcome: tp06Contract().ExpectedOutcome,
		AdvancesEvidence: []string{tp06Evidence}, MutatesWorkspace: true}); err != nil {
		t.Fatalf("register work: %v", err)
	}
	scripted.Script(tp06WorkID, agentloop.ProviderResponse{Proposals: []agentloop.ToolProposal{
		{ActionID: "act-unadmitted", ToolID: "mcp.note", Args: map[string]string{"text": "must-not-run"}}}},
		agentloop.ProviderResponse{Final: true, Summary: "no action"})
	outcome, _ := loop.RunWork(ctx(), tp06WorkID, agentloop.Budget{MaxTurns: 4, MaxToolInvocations: 4})
	if outcome.WorkState == agentloop.WorkSucceeded {
		t.Fatalf("an unadmitted mutation must not close the work: %+v", outcome)
	}
	if countCalls(fixture.journal, "write_note") != 0 {
		t.Fatalf("zero mutating remote calls may be made: %+v", readCalls(fixture.journal))
	}
	if fixture.observer.count("tools/call") != 0 {
		t.Fatalf("zero tools/call may reach the server: %v", fixture.observer.snapshot())
	}
}

// TP06-06 (loop level): a started mutating call whose response was lost stays UNCERTAIN, and the same action
// identity is not executed a second time across a runtime restart.
func TestTP0606UncertainMutationIsNotReplayedAcrossRestart(t *testing.T) {
	endpoint, toolCalls := newDropFixture(t)
	workspace := t.TempDir()
	guard, err := goalguard.Open(ctx(), workspace)
	if err != nil {
		t.Fatalf("guard: %v", err)
	}
	defer func() { _ = guard.Close() }()
	if _, err := guard.BootstrapGoal(ctx(), tp06GoalID, tp06Contract()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	client, err := Connect(ctx(), httpBinding(endpoint), admissions(), nil, DialPolicy{})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = client.Close() }()
	registry, err := agentloop.NewToolRegistry()
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	if _, err := RegisterAdmitted(registry, client, openTestAuthorization(t, workspace)); err != nil {
		t.Fatalf("register: %v", err)
	}
	scripted := agentloop.NewScriptedProvider()
	loop, err := agentloop.Open(ctx(), workspace, agentloop.Options{Provider: scripted, Tools: registry})
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if _, err := loop.RegisterWork(ctx(), agentloop.Work{WorkID: tp06WorkID, Title: "uncertain mutation",
		WorkClass: "work.mcp", ActionClass: "work.mcp", ServesOutcome: tp06Contract().ExpectedOutcome,
		MutatesWorkspace: true}); err != nil {
		t.Fatalf("register work: %v", err)
	}
	scripted.Script(tp06WorkID, agentloop.ProviderResponse{Proposals: []agentloop.ToolProposal{
		{ActionID: "act-uncertain", ToolID: "mcp.note", Args: map[string]string{"text": "uncertain"}}}},
		agentloop.ProviderResponse{Proposals: []agentloop.ToolProposal{
			{ActionID: "act-uncertain", ToolID: "mcp.note", Args: map[string]string{"text": "uncertain"}}}},
		agentloop.ProviderResponse{Final: true, Summary: "attempted"})
	first, _ := loop.RunWork(ctx(), tp06WorkID, agentloop.Budget{MaxTurns: 4, MaxToolInvocations: 4})
	if first.WorkState == agentloop.WorkSucceeded {
		t.Fatalf("a lost mutation response must not succeed: %+v", first)
	}
	if toolCalls() == 0 {
		t.Fatal("the mutating request must really have been written")
	}
	attempts := toolCalls()
	if err := loop.Close(); err != nil {
		t.Fatalf("close loop: %v", err)
	}
	// restart the runtime against the same workspace: the uncertainty must survive the process boundary
	reopened, err := agentloop.Open(ctx(), workspace, agentloop.Options{Provider: scripted, Tools: registry})
	if err != nil {
		t.Fatalf("reopen loop: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	second, _ := reopened.RunWork(ctx(), tp06WorkID, agentloop.Budget{MaxTurns: 4, MaxToolInvocations: 4})
	if second.WorkState == agentloop.WorkSucceeded {
		t.Fatalf("an uncertain mutation must not succeed after a restart: %+v", second)
	}
	if toolCalls() != attempts {
		t.Fatalf("the same action identity must execute at most once across a restart: before=%d after=%d",
			attempts, toolCalls())
	}
}
