package mcpinterop

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// TestR3P01CollidingArgumentSetsCannotReuseAnAdmittedInvocation proves #90 R3-P0-1 with the real accepted loop:
// two different argument maps share one legacy ActionIdentity, so the legacy equality check alone was not proof
// of the exact payload. The unambiguous argument digest written by the loop is what makes the substitution
// fail, while the identical approved payload still executes exactly once.
func TestR3P01CollidingArgumentSetsCannotReuseAnAdmittedInvocation(t *testing.T) {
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
	mcpTool, err := NewTool(client, mustAdmission(t, client, "mcp.note"), authorization)
	if err != nil {
		t.Fatalf("tool: %v", err)
	}

	const (
		authorizedText   = "authorized;u=1"
		authorizedTarget = "resource.note.r3"
		approvedArgument = "text"
	)
	approved := map[string]string{approvedArgument: authorizedText}
	// the canonical collision: identical legacy identity bytes, different exact payload
	substituted := map[string]string{"text": "authorized", "u": "1"}
	moreCollisions := []struct {
		name       string
		approved   map[string]string
		substitute map[string]string
	}{
		{name: "embedded pair", approved: map[string]string{"a": "x;b=y"},
			substitute: map[string]string{"a": "x", "b": "y"}},
		{name: "three pairs", approved: map[string]string{"p": "1;q=2;r=3"},
			substitute: map[string]string{"p": "1", "q": "2", "r": "3"}},
	}

	// the collision pairs above are about Arguments alone: independently verify them here, so the exploit is
	// demonstrated on the accepted identity function and not merely asserted
	if agentloop.WorkActionIdentity("act-r3", "mcp.note", authorizedTarget, approved) !=
		agentloop.WorkActionIdentity("act-r3", "mcp.note", authorizedTarget, substituted) {
		t.Fatal("the exploit case must be a genuine legacy-identity collision")
	}
	if agentloop.CanonicalActionArgsDigest(approved) == agentloop.CanonicalActionArgsDigest(substituted) {
		t.Fatal("the canonical argument digest must distinguish the colliding maps")
	}
	for _, collision := range moreCollisions {
		collision := collision
		if agentloop.WorkActionIdentity("act-r3", "mcp.note", authorizedTarget, collision.approved) !=
			agentloop.WorkActionIdentity("act-r3", "mcp.note", authorizedTarget, collision.substitute) {
			t.Fatalf("%s: not a genuine legacy collision", collision.name)
		}
	}

	var deltas []int
	interceptor := &interceptingTool{inner: mcpTool}
	interceptor.probe = func(ctx context.Context, real agentloop.ToolRequest) {
		if real.Args[approvedArgument] != authorizedText || real.TargetResourceID != authorizedTarget {
			t.Fatalf("the loop must dispatch exactly the approved action: %+v", real)
		}
		before := fixture.observer.count("tools/call")
		// only substituted payloads are attempted here: the approved map would legitimately be authorized, and
		// the loop's own dispatch right after the probe is the positive proof
		attempts := []struct {
			name string
			args map[string]string
		}{
			{name: "colliding substituted payload", args: substituted},
		}
		for _, collision := range moreCollisions {
			attempts = append(attempts, struct {
				name string
				args map[string]string
			}{name: collision.name, args: collision.substitute})
		}
		// the durable record the loop just wrote: for the substituted payload every check the R2 authorizer
		// performed still passes (same target, same legacy identity), and only the new argument digest differs.
		// That is a mechanical statement that the pre-R3 implementation accepted this payload.
		record := recordedInvocation(t, authorization, real.InvocationID)
		if record.AuthorizedArgsDigest == "" {
			t.Fatal("the accepted loop must persist the argument digest when it creates the invocation")
		}
		if record.TargetResource != real.TargetResourceID {
			t.Fatalf("the recorded target must match the dispatch: %q vs %q", record.TargetResource,
				real.TargetResourceID)
		}
		if record.ActionIdentity != agentloop.WorkActionIdentity(real.ActionID, "mcp.note", real.TargetResourceID,
			substituted) {
			t.Fatal("the colliding payload must share the recorded legacy action identity")
		}
		if record.AuthorizedArgsDigest == agentloop.CanonicalActionArgsDigest(substituted) {
			t.Fatal("the recorded digest must differ for the colliding payload")
		}

		for _, attempt := range attempts {
			substitutedRequest := real
			substitutedRequest.Args = attempt.args
			// every identity field the legacy check compared stays identical: that is exactly why the digest
			// is required as well
			if substitutedRequest.InvocationID != real.InvocationID ||
				substitutedRequest.ExecutionID != real.ExecutionID ||
				substitutedRequest.WorkID != real.WorkID ||
				substitutedRequest.GoalID != real.GoalID ||
				substitutedRequest.GoalRevision != real.GoalRevision ||
				substitutedRequest.ActionID != real.ActionID ||
				substitutedRequest.TargetResourceID != real.TargetResourceID {
				t.Fatalf("%s: the counterexample must reuse the admitted identity", attempt.name)
			}
			outcome := interceptor.inner.Invoke(ctx, substitutedRequest)
			if outcome.Started || outcome.SideEffect != agentloop.SideEffectNotStarted {
				t.Fatalf("%s: a substituted payload must never be dispatched: %+v", attempt.name, outcome)
			}
			if outcome.Resolution != agentloop.ResolutionResolved || outcome.AssertionSatisfied {
				t.Fatalf("%s: a refusal is resolved and never a PASS: %+v", attempt.name, outcome)
			}
			if outcome.Err == nil || !errors.Is(outcome.Err, ErrMutationNotAuthorized) {
				t.Fatalf("%s: the refusal must be the categorical authorization error, got %v", attempt.name,
					outcome.Err)
			}
		}
		deltas = append(deltas, fixture.observer.count("tools/call")-before)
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
	if _, err := loop.RegisterWork(ctx(), agentloop.Work{WorkID: tp06WorkID, Title: "collision bound",
		WorkClass: "work.mcp", ActionClass: "work.mcp", ServesOutcome: tp06Contract().ExpectedOutcome,
		MutatesWorkspace: true}); err != nil {
		t.Fatalf("register work: %v", err)
	}
	scripted.Script(tp06WorkID, agentloop.ProviderResponse{Proposals: []agentloop.ToolProposal{
		{ActionID: "act-r3", ToolID: "mcp.note", TargetResourceID: authorizedTarget, Args: approved}}},
		agentloop.ProviderResponse{Final: true, Summary: "done"})
	runOutcome, err := loop.RunWork(ctx(), tp06WorkID, agentloop.Budget{MaxTurns: 4, MaxToolInvocations: 4})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if runOutcome.WorkState != agentloop.WorkSucceeded {
		t.Fatalf("the approved action must succeed: %+v", runOutcome)
	}
	if len(deltas) != 1 || deltas[0] != 0 {
		t.Fatalf("substituted payloads must produce zero remote calls, observed %v", deltas)
	}
	if countCalls(fixture.journal, "write_note") != 1 {
		t.Fatalf("exactly one real remote mutation may happen: %+v", readCalls(fixture.journal))
	}
	if fixture.observer.count("tools/call") != 1 {
		t.Fatalf("exactly one tools/call may reach the server: %v", fixture.observer.snapshot())
	}
	calls := readCalls(fixture.journal)
	if len(calls) != 1 || calls[0].Arguments != authorizedText {
		t.Fatalf("the server must receive exactly the approved payload: %+v", calls)
	}
	fileContent, err := os.ReadFile(fixture.notePath)
	if err != nil {
		t.Fatalf("the approved mutation must have a real effect: %v", err)
	}
	if strings.TrimSpace(string(fileContent)) != authorizedText {
		t.Fatalf("the remote file must contain exactly the approved payload: %q", string(fileContent))
	}

	// a completed invocation is not current any more, and the restart does not repeat the approved action
	recorded := recordedInvocation(t, authorization, runInvocationID(t, loop, tp06WorkID))
	if recorded.AuthorizedArgsDigest == "" {
		t.Fatal("the accepted loop must persist the argument digest on the invocation it admitted")
	}
	if recorded.AuthorizedArgsDigest != agentloop.CanonicalActionArgsDigest(approved) {
		t.Fatal("the persisted digest must be the digest of the exact admitted arguments")
	}
	after := MutationRequest{InvocationID: recorded.InvocationID, ExecutionID: recorded.ExecutionID,
		WorkID: recorded.WorkID, GoalID: recorded.GoalID, GoalRevision: recorded.GoalRevision,
		ActionID: recorded.ActionID, ToolID: recorded.ToolID, MutationKind: recorded.MutationKind,
		TargetResourceID: recorded.TargetResource, Args: approved}
	if err := authorization.AuthorizeMutation(ctx(), after); !errors.Is(err, ErrMutationNotAuthorized) {
		t.Fatalf("a completed invocation must not authorize a later call, got %v", err)
	}
	if err := loop.Close(); err != nil {
		t.Fatalf("close loop: %v", err)
	}
	reopened, err := agentloop.Open(ctx(), workspace, agentloop.Options{Provider: scripted, Tools: registry})
	if err != nil {
		t.Fatalf("reopen loop: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	_, _ = reopened.RunWork(ctx(), tp06WorkID, agentloop.Budget{MaxTurns: 4, MaxToolInvocations: 4})
	if countCalls(fixture.journal, "write_note") != 1 || fixture.observer.count("tools/call") != 1 {
		t.Fatalf("a restart must not repeat the approved action: journal=%+v calls=%d",
			readCalls(fixture.journal), fixture.observer.count("tools/call"))
	}
}

// TestR3P01LegacyRecordWithoutDigestFailsClosed proves the other half of #90 R3-P0-1: a record written before
// the exact-argument digest existed cannot be used to infer an exact-argument grant. The legacy-shaped record is
// derived from the real one through the accepted factstore API (an additive payload field needs no migration),
// so the only difference is the missing digest.
func TestR3P01LegacyRecordWithoutDigestFailsClosed(t *testing.T) {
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
	mcpTool, err := NewTool(client, mustAdmission(t, client, "mcp.note"), authorization)
	if err != nil {
		t.Fatalf("tool: %v", err)
	}

	args := map[string]string{"text": "legacy-shape"}
	interceptor := &interceptingTool{inner: mcpTool}
	interceptor.probe = func(ctx context.Context, real agentloop.ToolRequest) {
		before := fixture.observer.count("tools/call")
		// rewrite the current invocation record into the pre-R3 shape: same identity, same STARTED/ALLOW, no
		// digest. This is exactly what a record written before the additive field looks like.
		deriveLegacyInvocation(t, authorization, real.InvocationID)
		legacy := MutationRequest{InvocationID: real.InvocationID, ExecutionID: real.ExecutionID,
			WorkID: real.WorkID, GoalID: real.GoalID, GoalRevision: real.GoalRevision, ActionID: real.ActionID,
			ToolID: "mcp.note", MutationKind: "workspace.append",
			TargetResourceID: real.TargetResourceID, Args: args}
		err := authorization.AuthorizeMutation(ctx, legacy)
		if !errors.Is(err, ErrMutationNotAuthorized) {
			t.Fatalf("a legacy record without a digest must fail closed, got %v", err)
		}
		if !strings.Contains(err.Error(), "digest") {
			t.Fatalf("the refusal must name the missing argument digest: %v", err)
		}
		// and a request with no arguments at all cannot match an empty digest either
		emptyArgs := legacy
		emptyArgs.Args = nil
		if err := authorization.AuthorizeMutation(ctx, emptyArgs); !errors.Is(err, ErrMutationNotAuthorized) {
			t.Fatalf("an empty argument request must not bypass the legacy refusal, got %v", err)
		}
		if delta := fixture.observer.count("tools/call") - before; delta != 0 {
			t.Fatalf("a legacy record must not reach the remote server, got %d calls", delta)
		}
		// the real tool is still safe: the loop's own dispatch uses the derived legacy record, which must fail
		// closed as well
		outcome := interceptor.inner.Invoke(ctx, real)
		if outcome.Started || outcome.AssertionSatisfied {
			t.Fatalf("a legacy record must not dispatch even the identical action: %+v", outcome)
		}
		if outcome.Err == nil || !errors.Is(outcome.Err, ErrMutationNotAuthorized) {
			t.Fatalf("the refusal must be categorical, got %v", outcome.Err)
		}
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
	if _, err := loop.RegisterWork(ctx(), agentloop.Work{WorkID: tp06WorkID, Title: "legacy record",
		WorkClass: "work.mcp", ActionClass: "work.mcp", ServesOutcome: tp06Contract().ExpectedOutcome,
		MutatesWorkspace: true}); err != nil {
		t.Fatalf("register work: %v", err)
	}
	scripted.Script(tp06WorkID, agentloop.ProviderResponse{Proposals: []agentloop.ToolProposal{
		{ActionID: "act-legacy", ToolID: "mcp.note", Args: args}}},
		agentloop.ProviderResponse{Final: true, Summary: "done"})
	outcome, _ := loop.RunWork(ctx(), tp06WorkID, agentloop.Budget{MaxTurns: 4, MaxToolInvocations: 4})
	if outcome.WorkState == agentloop.WorkSucceeded {
		t.Fatalf("a work whose admitted record cannot prove its arguments must not succeed: %+v", outcome)
	}
	if countCalls(fixture.journal, "write_note") != 0 {
		t.Fatalf("no remote mutation may happen through a legacy record: %+v", readCalls(fixture.journal))
	}
	if fixture.observer.count("tools/call") != 0 {
		t.Fatalf("zero tools/call may reach the server: %v", fixture.observer.snapshot())
	}
}

// deriveLegacyInvocation rewrites the current invocation fact into the pre-R3 shape (no argument digest) while
// keeping its identity, admission outcome and STARTED state. It writes through the accepted factstore API and
// adds no schema: the payload is opaque JSON, so an additive field needs no migration.
func deriveLegacyInvocation(t *testing.T, authorization *FactstoreMutationAuthorization, invocationID string) {
	t.Helper()
	fact, err := authorization.Store.CurrentFact(ctx(), agentloop.KindToolInvocation, invocationID,
		agentloop.DefaultAgentScope)
	if err != nil {
		t.Fatalf("read the current invocation %s: %v", invocationID, err)
	}
	var invocation agentloop.ToolInvocation
	if err := json.Unmarshal(fact.Payload, &invocation); err != nil {
		t.Fatalf("decode the current invocation %s: %v", invocationID, err)
	}
	invocation.AuthorizedArgsDigest = ""
	payload, err := json.Marshal(invocation)
	if err != nil {
		t.Fatalf("encode the legacy-shaped invocation: %v", err)
	}
	if err := authorization.Store.ResolveCurrentFact(ctx(), agentloop.KindToolInvocation, invocationID,
		agentloop.DefaultAgentScope, factstore.Fact{
			ID:         "test:legacy-invocation:" + invocationID + ":" + time.Now().UTC().Format(time.RFC3339Nano),
			Type:       agentloop.KindToolInvocation,
			Subject:    invocationID,
			Scope:      agentloop.DefaultAgentScope,
			Provenance: fact.Provenance,
			Payload:    payload,
			RecordedAt: time.Now().UTC()}, nil); err != nil {
		t.Fatalf("write the legacy-shaped invocation: %v", err)
	}
}
