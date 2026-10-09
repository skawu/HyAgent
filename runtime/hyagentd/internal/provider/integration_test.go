package provider

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
)

// TP-04 cases 10, 11 and the durable-truth half of case 5. These tests drive the *real* Native Agent Loop: the
// router provider satisfies the loop's Provider boundary unchanged, the Goal Guard admits every proposed
// action, the tool pipeline executes it, and Result/Evidence are recorded by the loop. No alternative path
// exists in the test.

const (
	e2eGoalID   = "goal-provider-e2e"
	e2eEvidence = "ev.pipeline.provider"
	e2eWorkID   = "work.pipeline.provider"
)

func e2eContract() goalguard.GoalContract {
	return goalguard.GoalContract{
		Why:              "reduce pipeline setup time",
		StateChange:      "pipeline setup becomes automated",
		ExpectedOutcome:  "pipeline setup time reduced by 50%",
		Scope:            []string{"work.pipeline"},
		OutOfScope:       []string{"unrelated.refactor"},
		Invariants:       []string{"no silent scope expansion"},
		RequiredEvidence: []string{e2eEvidence},
		Acceptance:       []string{"pipeline setup verified"},
		StopConditions:   []string{"STOP_IF_CANCELLED"},
		BlockingBoundary: "blocked only when required evidence is unavailable",
		HumanDecisions:   []string{"scope change"},
	}
}

// workspaceTool is a real in-process tool: it performs a real workspace write and produces the evidence the
// work requires. It counts its invocations, which is how "the tool never ran twice" is proven.
type workspaceTool struct {
	spec string
	dir  string
	// partial makes the tool start, write partially and exit non-zero: the #88 uncertainty case.
	partial bool
	mu      sync.Mutex
	calls   int
}

func (w *workspaceTool) Spec() agentloop.ToolSpec {
	return agentloop.ToolSpec{ToolID: "repo.edit", Capability: agentloop.CapabilityMutation,
		MutationKind: "workspace.edit", Summary: "edit the workspace"}
}

func (w *workspaceTool) Calls() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.calls
}

func (w *workspaceTool) setPartial(partial bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.partial = partial
}

func (w *workspaceTool) Invoke(_ context.Context, _ agentloop.ToolRequest) agentloop.ToolOutcome {
	w.mu.Lock()
	w.calls++
	partial := w.partial
	w.mu.Unlock()
	if partial {
		// a real partial write followed by a started non-zero exit: the loop must fence this action
		_ = os.WriteFile(filepath.Join(w.dir, "partial.txt"), []byte("partial-change\n"), 0o644)
		return agentloop.ToolOutcome{Resolution: agentloop.ResolutionResolved, Started: true,
			ResolvedExecutable: "in-process workspace tool", Transport: "local", ExitStatus: 1,
			Stderr: "the tool failed after a partial write", Assertion: "the workspace change was applied"}
	}
	_ = os.WriteFile(filepath.Join(w.dir, "pipeline.yaml"), []byte("automated: true\n"), 0o644)
	return agentloop.ToolOutcome{Resolution: agentloop.ResolutionResolved, Started: true,
		ResolvedExecutable: "in-process workspace tool", Transport: "local", ExitStatus: 0,
		Stdout: "wrote pipeline.yaml", Assertion: "the workspace change was applied", AssertionSatisfied: true,
		ProducedEvidence: []string{e2eEvidence}}
}

// harness wires a real agent loop, a real tool and a real provider router over one temporary workspace.
type harness struct {
	t        *testing.T
	root     string
	env      *env
	guard    *goalguard.Guard
	loop     *agentloop.Loop
	tool     *workspaceTool
	tools    *agentloop.ToolRegistry
	provider *RouterProvider
}

func newHarness(t *testing.T, options envOptions, mutate func(policy *Policy)) *harness {
	t.Helper()
	root := t.TempDir()
	e := newEnvOn(t, root, options)
	if mutate != nil {
		policy := e.policy
		mutate(&policy)
		router, err := NewRouter(RouterConfig{Registry: e.registry, Adapters: e.adapters,
			Credentials: e.credentials, Policy: policy, BaseTransport: options.base})
		if err != nil {
			t.Fatalf("router: %v", err)
		}
		e.router = router
		e.policy = policy
	}
	tool := &workspaceTool{spec: "repo.edit", dir: root}
	tools, err := agentloop.NewToolRegistry(tool)
	if err != nil {
		t.Fatalf("tool registry: %v", err)
	}
	guard, err := goalguard.Open(ctx(), root)
	if err != nil {
		t.Fatalf("open goal guard: %v", err)
	}
	if _, err := guard.BootstrapGoal(ctx(), e2eGoalID, e2eContract()); err != nil {
		t.Fatalf("bootstrap goal: %v", err)
	}
	loop := openLoop(t, root, e, tools)
	t.Cleanup(func() {
		_ = loop.Close()
		_ = guard.Close()
	})
	return &harness{t: t, root: root, env: e, guard: guard, loop: loop, tool: tool, tools: tools,
		provider: e.provider}
}

// openLoop opens a loop for the current router provider on an existing root and tool registry.
func openLoop(t *testing.T, root string, e *env, tools *agentloop.ToolRegistry) *agentloop.Loop {
	t.Helper()
	providerImpl, err := NewRouterProvider(e.router, 32)
	if err != nil {
		t.Fatalf("router provider: %v", err)
	}
	loop, err := agentloop.Open(ctx(), root, agentloop.Options{Provider: providerImpl, Tools: tools,
		Responsibility: e.responsibility, WorkspaceRoot: root})
	if err != nil {
		t.Fatalf("open loop: %v", err)
	}
	e.provider = providerImpl
	return loop
}

// registerWork registers the standard mutating work of the e2e tests.
func (h *harness) registerWork(work agentloop.Work) agentloop.Work {
	h.t.Helper()
	if work.WorkID == "" {
		work.WorkID = e2eWorkID
	}
	if work.Title == "" {
		work.Title = "automate pipeline setup"
		work.WorkClass = "work.pipeline"
		work.ActionClass = "work.pipeline"
		work.ServesOutcome = "pipeline setup time reduced by 50%"
		work.AdvancesEvidence = []string{e2eEvidence}
		work.RequiredEvidence = []string{e2eEvidence}
		work.MutatesWorkspace = true
	}
	registered, err := h.loop.RegisterWork(ctx(), work)
	if err != nil {
		h.t.Fatalf("register work: %v", err)
	}
	return registered
}

// TestTP04Case10RouterProviderDrivesTheRealAgentLoop is the minimum end-to-end slice: the router provider is
// the loop's provider, one proposed action is admitted by the Goal Guard and executed once, its Result and
// Evidence are durable, the next turn sees that evidence, and the work completes on a real completion basis.
func TestTP04Case10RouterProviderDrivesTheRealAgentLoop(t *testing.T) {
	endpoint := newFakeEndpoint(t, "")
	h := newHarness(t, envOptions{}, nil)
	h.env.register(localBinding("provider.local", endpoint))
	h.env.probe("provider.local")
	endpoint.setAnswers(
		answer(false, "apply the pipeline change",
			proposal("act-edit", "repo.edit", "res.pipeline", map[string]string{"path": "pipeline.yaml"})),
		answer(true, "the pipeline change is applied"),
	)
	work := h.registerWork(agentloop.Work{})

	outcome, err := h.loop.RunWork(ctx(), work.WorkID, agentloop.Budget{MaxTurns: 6, MaxToolInvocations: 4})
	if err != nil {
		t.Fatalf("run work: %v", err)
	}
	if outcome.WorkState != agentloop.WorkSucceeded {
		t.Fatalf("the work must complete through the real pipeline: %+v", outcome)
	}
	if outcome.CompletionBasis != agentloop.CompletionEvidenceBacked {
		t.Fatalf("the completion must rest on the produced evidence: %+v", outcome)
	}
	if h.tool.Calls() != 1 {
		t.Fatalf("the admitted action must execute exactly once, got %d", h.tool.Calls())
	}
	// the tool really changed the workspace
	content, err := os.ReadFile(filepath.Join(h.root, "pipeline.yaml"))
	if err != nil || !strings.Contains(string(content), "automated: true") {
		t.Fatalf("the tool must have performed a real write: %q (%v)", content, err)
	}

	// two real provider turns were served over HTTP
	if calls := endpoint.turnCallCount("/chat/completions"); calls != 2 {
		t.Fatalf("the loop must have served exactly two provider turns, got %d", calls)
	}

	history, err := h.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("execution history: %+v (%v)", history, err)
	}
	if len(history[0].InvocationIDs) != 1 || len(history[0].ResultIDs) != 1 {
		t.Fatalf("the run must commit one invocation and one result: %+v", history[0])
	}
	invocation, err := h.loop.CurrentInvocation(ctx(), history[0].InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if invocation.AdmissionOutcome != "ALLOW" || invocation.AdmissionFactID == "" {
		t.Fatalf("the action must have been admitted *before* execution: %+v", invocation)
	}
	if invocation.State != agentloop.InvocationCompleted {
		t.Fatalf("the invocation must be complete: %+v", invocation)
	}
	result, err := h.loop.CurrentResult(ctx(), history[0].ResultIDs[0])
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	if result.State != agentloop.ResultPass {
		t.Fatalf("the result must be the tool's real PASS: %+v", result)
	}
	if len(result.ProducedEvidenceIDs) != 1 || result.ProducedEvidenceIDs[0] != e2eEvidence {
		t.Fatalf("the produced evidence must be recorded on the result: %+v", result.ProducedEvidenceIDs)
	}

	// the provider never owned Goal or Work truth: it only served turns
	observations := h.provider.Observations()
	if len(observations) != 2 {
		t.Fatalf("two turn observations must be recorded: %+v", observations)
	}
	current, err := h.guard.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("current goal: %v", err)
	}
	for _, observation := range observations {
		if observation.GoalID != e2eGoalID || observation.GoalRevision != current.Revision ||
			observation.WorkID != work.WorkID {
			t.Fatalf("every turn must carry the durable goal identity: %+v", observation)
		}
		if observation.ProviderID != "provider.local" || observation.Class != ClassLocalEndpoint {
			t.Fatalf("the turn must be attributed to the selected provider: %+v", observation)
		}
		if observation.Outcome != TurnOK {
			t.Fatalf("both turns must succeed: %+v", observation)
		}
	}
	if observations[0].SessionID == "" && observations[1].SessionID == "" {
		t.Log("the fixture endpoint returns a session id; a provider without one is still legal")
	}

	// the second turn was built from the *durable* evidence, not from a chat transcript
	turns := endpoint.turnCalls("/chat/completions")
	if len(turns) != 2 {
		t.Fatalf("two turns expected: %d", len(turns))
	}
	if !strings.Contains(string(turns[1].Body), e2eEvidence) {
		t.Fatalf("the refreshed context must carry the produced evidence: %s", turns[1].Body)
	}
	if !strings.Contains(string(turns[0].Body), "work.pipeline.provider") {
		t.Fatalf("the provider must receive the durable work identity: %s", turns[0].Body)
	}
}

// TestTP04Case5ProviderSwitchAndTransportLossKeepDurableTruth: switching the provider between works, and a
// retryable transport loss with a retry, never move the Goal identity or lose Work/Execution/Result truth.
func TestTP04Case5ProviderSwitchAndTransportLossKeepDurableTruth(t *testing.T) {
	cloud, base := newFakeTLSEndpoint(t, testToken)
	gateway := newFakeEndpoint(t, testToken)
	h := newHarness(t, envOptions{base: base}, func(policy *Policy) {
		policy.PinnedProviderID = "provider.cloud"
	})
	h.env.register(cloudBinding("provider.cloud", cloud, TransportOpenAISDK))
	h.env.register(gatewayBinding("provider.gateway", gateway, TransportOpenAICompatible))
	h.env.probe("provider.cloud")
	h.env.probe("provider.gateway")
	// each provider proposes the real action, so the tool runs once and produces the required evidence
	cloud.setAnswers(
		answer(false, "apply the pipeline change",
			proposal("act-cloud", "repo.edit", "res.pipeline", map[string]string{"path": "pipeline.yaml"})),
		answer(true, "the cloud provider closed the turn"))

	first := h.registerWork(agentloop.Work{WorkID: "work.pipeline.cloud"})
	outcome, err := h.loop.RunWork(ctx(), first.WorkID, agentloop.Budget{})
	if err != nil {
		t.Fatalf("run first work: %v", err)
	}
	if outcome.WorkState != agentloop.WorkSucceeded {
		t.Fatalf("the cloud work must complete: %+v", outcome)
	}
	goalBefore, err := h.guard.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("goal: %v", err)
	}

	// the operator switches the pinned provider: a *new* loop instance consumes the gateway instead
	switched := h.env
	switched.policy.PinnedProviderID = "provider.gateway"
	router, err := NewRouter(RouterConfig{Registry: switched.registry, Adapters: switched.adapters,
		Credentials: switched.credentials, Policy: switched.policy, BaseTransport: base})
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	switched.router = router
	secondLoop := openLoop(t, h.root, switched, h.tools)
	t.Cleanup(func() { _ = secondLoop.Close() })
	gateway.setAnswers(
		answer(false, "apply the pipeline change",
			proposal("act-gateway", "repo.edit", "res.pipeline", map[string]string{"path": "pipeline.yaml"})),
		answer(true, "the gateway closed the turn"))

	second := h.registerWork(agentloop.Work{WorkID: "work.pipeline.gateway"})
	outcome, err = secondLoop.RunWork(ctx(), second.WorkID, agentloop.Budget{})
	if err != nil {
		t.Fatalf("run second work: %v", err)
	}
	if outcome.WorkState != agentloop.WorkSucceeded {
		t.Fatalf("the gateway work must complete: %+v", outcome)
	}
	// each provider served exactly its own work: one proposal turn and one closing turn
	if cloud.turnCallCount("/chat/completions") != 2 || gateway.turnCallCount("/chat/completions") != 2 {
		t.Fatalf("each provider must have served exactly its own work (cloud=%d gateway=%d)",
			cloud.turnCallCount("/chat/completions"), gateway.turnCallCount("/chat/completions"))
	}
	if h.tool.Calls() != 2 {
		t.Fatalf("each work must have executed its admitted action once: %d", h.tool.Calls())
	}
	goalAfter, err := h.guard.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("goal: %v", err)
	}
	if goalAfter.GoalID != goalBefore.GoalID || goalAfter.Revision != goalBefore.Revision {
		t.Fatalf("a provider switch must not move the goal identity: %d -> %d", goalBefore.Revision,
			goalAfter.Revision)
	}

	// a retryable transport loss is not success, and the retry keeps the identity. The endpoint is observed
	// while healthy first: a capability observation of a failing endpoint would verify nothing and the
	// failure would (correctly) be a capability failure rather than a transport failure.
	lossy := newFakeEndpoint(t, "")
	thirdLoop := openLoopWithProvider(t, h.root, h.env, h.tools, "provider.lossy")
	t.Cleanup(func() { _ = thirdLoop.Close() })
	h.env.register(localBinding("provider.lossy", lossy))
	h.env.probe("provider.lossy")
	lossy.setStatus(503)
	third := h.registerWork(agentloop.Work{WorkID: "work.pipeline.lossy"})
	outcome, err = thirdLoop.RunWork(ctx(), third.WorkID, agentloop.Budget{})
	if err != nil {
		t.Fatalf("run lossy work: %v", err)
	}
	if outcome.WorkState == agentloop.WorkSucceeded {
		t.Fatalf("a provider transport failure must never be reported as work success: %+v", outcome)
	}
	if outcome.RetryClass != agentloop.Retryable {
		t.Fatalf("a transient transport failure must be classified retryable: %+v", outcome)
	}
	// the endpoint recovers and the retry succeeds as a new attempt, executing the real action once
	lossy.setStatus(0)
	lossy.setAnswers(
		answer(false, "apply the pipeline change",
			proposal("act-lossy", "repo.edit", "res.pipeline", map[string]string{"path": "pipeline.yaml"})),
		answer(true, "the endpoint recovered"))
	outcome, err = thirdLoop.RetryWork(ctx(), third.WorkID, "the provider transport recovered", agentloop.Budget{})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if outcome.WorkState != agentloop.WorkSucceeded || outcome.Attempt != 2 {
		t.Fatalf("the retry must be a new attempt that succeeds: %+v", outcome)
	}
	history, err := thirdLoop.ExecutionHistory(ctx(), third.WorkID)
	if err != nil || len(history) != 2 {
		t.Fatalf("both attempts must remain durable: %+v (%v)", history, err)
	}
	goalFinal, err := h.guard.CurrentGoal(ctx())
	if err != nil {
		t.Fatalf("goal: %v", err)
	}
	if goalFinal.Revision != goalBefore.Revision {
		t.Fatalf("neither a switch nor a loss may change the goal revision: %d -> %d", goalBefore.Revision,
			goalFinal.Revision)
	}
}

// openLoopWithProvider opens another loop pinned to one provider on the same workspace and tools.
func openLoopWithProvider(t *testing.T, root string, e *env, tools *agentloop.ToolRegistry,
	providerID string) *agentloop.Loop {
	t.Helper()
	policy := e.policy
	policy.PinnedProviderID = providerID
	router, err := NewRouter(RouterConfig{Registry: e.registry, Adapters: e.adapters,
		Credentials: e.credentials, Policy: policy, BaseTransport: e.base})
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	e.router = router
	e.policy = policy
	return openLoop(t, root, e, tools)
}

// TestTP04Case11PositiveNoOpStaysUnsupported: a provider that declares the work complete cannot close it. The
// #130 positive no-op path stays unsupported and fail-closed (#88 R3-P0-1), for every provider class.
func TestTP04Case11PositiveNoOpStaysUnsupported(t *testing.T) {
	for _, tc := range []struct {
		name string
		// token is what the fixture endpoint demands: a local runtime declares none, a gateway declares one
		token  string
		binder func(providerID string, endpoint *fakeEndpoint, transport TransportKind) ProviderBinding
	}{
		{"local", "", func(providerID string, endpoint *fakeEndpoint, _ TransportKind) ProviderBinding {
			return localBinding(providerID, endpoint)
		}},
		{"gateway", testToken, gatewayBinding},
	} {
		t.Run(tc.name, func(t *testing.T) {
			endpoint := newFakeEndpoint(t, tc.token)
			var base http.RoundTripper
			h := newHarness(t, envOptions{base: base}, nil)
			transport := TransportOpenAICompatible
			h.env.register(tc.binder("provider.noop", endpoint, transport))
			h.env.probe("provider.noop")
			endpoint.setAnswer(answer(true, "nothing further is needed"))

			// a no-op declaration with no required evidence: exactly the case #130 would have to authorise
			work := h.registerWork(agentloop.Work{WorkID: "work.pipeline.noop",
				Title: "close without any action", WorkClass: "work.pipeline", ActionClass: "work.pipeline",
				ServesOutcome: "pipeline setup time reduced by 50%", MutatesWorkspace: true,
				NoOpCompletion: true})
			outcome, err := h.loop.RunWork(ctx(), work.WorkID, agentloop.Budget{})
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			if outcome.WorkState == agentloop.WorkSucceeded {
				t.Fatalf("a provider's completion claim must not close the work: %+v", outcome)
			}
			if outcome.CompletionBasis != "" {
				t.Fatalf("no completion basis may be recorded: %+v", outcome)
			}
			joined := strings.Join(outcome.Reasons, " ")
			if !strings.Contains(joined, "UNSUPPORTED_AUTHORITY_PATH") {
				t.Fatalf("the refusal must name the unsupported authority path: %s", joined)
			}
			if h.tool.Calls() != 0 {
				t.Fatal("no action may have been executed for a no-op declaration")
			}
		})
	}
}

// TestTP04Case11UncertainMutationStaysFencedAcrossProviderSwitch: an uncertain side effect from one provider's
// turn cannot be retried by switching providers; the #88 fence is durable and provider-independent.
func TestTP04Case11UncertainMutationStaysFencedAcrossProviderSwitch(t *testing.T) {
	first := newFakeEndpoint(t, "")
	second := newFakeEndpoint(t, "")
	h := newHarness(t, envOptions{}, func(policy *Policy) { policy.PinnedProviderID = "provider.first" })
	h.env.register(localBinding("provider.first", first))
	h.env.register(localBinding("provider.second", second))
	h.env.probe("provider.first")
	h.env.probe("provider.second")
	h.tool.setPartial(true)
	first.setAnswer(answer(false, "apply the pipeline change",
		proposal("act-edit", "repo.edit", "res.pipeline", map[string]string{"path": "pipeline.yaml"})))

	work := h.registerWork(agentloop.Work{WorkID: "work.pipeline.uncertain"})
	outcome, err := h.loop.RunWork(ctx(), work.WorkID, agentloop.Budget{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if outcome.WorkState == agentloop.WorkSucceeded {
		t.Fatalf("a started non-zero mutation must never be success: %+v", outcome)
	}
	if h.tool.Calls() != 1 {
		t.Fatalf("the mutation must have started exactly once: %d", h.tool.Calls())
	}
	history, err := h.loop.ExecutionHistory(ctx(), work.WorkID)
	if err != nil || len(history) != 1 {
		t.Fatalf("history: %+v (%v)", history, err)
	}
	invocation, err := h.loop.CurrentInvocation(ctx(), history[0].InvocationIDs[0])
	if err != nil {
		t.Fatalf("invocation: %v", err)
	}
	if invocation.State != agentloop.InvocationUncertain {
		t.Fatalf("a started non-zero mutation must be UNCERTAIN: %+v", invocation)
	}

	// the operator switches to another provider and retries the same work
	second.setAnswer(answer(false, "apply the pipeline change",
		proposal("act-edit", "repo.edit", "res.pipeline", map[string]string{"path": "pipeline.yaml"})))
	switched := h.env
	policy := switched.policy
	policy.PinnedProviderID = "provider.second"
	router, err := NewRouter(RouterConfig{Registry: switched.registry, Adapters: switched.adapters,
		Credentials: switched.credentials, Policy: policy, BaseTransport: switched.base})
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	switched.router = router
	switched.policy = policy
	secondLoop := openLoop(t, h.root, switched, h.tools)
	t.Cleanup(func() { _ = secondLoop.Close() })

	outcome, err = secondLoop.RetryWork(ctx(), work.WorkID, "the provider was replaced", agentloop.Budget{})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if outcome.WorkState == agentloop.WorkSucceeded {
		t.Fatalf("the retry must not succeed while the effect is uncertain: %+v", outcome)
	}
	if h.tool.Calls() != 1 {
		t.Fatalf("the fenced action must not run again after a provider switch: %d", h.tool.Calls())
	}
	content, err := os.ReadFile(filepath.Join(h.root, "partial.txt"))
	if err != nil {
		t.Fatalf("read partial write: %v", err)
	}
	if strings.Count(string(content), "partial-change") != 1 {
		t.Fatalf("exactly one partial write must exist: %q", content)
	}
	joined := strings.Join(outcome.Reasons, " ")
	if !strings.Contains(joined, "requires recovery") ||
		!strings.Contains(joined, "may already have taken effect") {
		t.Fatalf("the refusal must explain the uncertainty fence: %s", joined)
	}
	if second.turnCallCount("/chat/completions") == 0 {
		t.Log("the switched provider was not called before the fence was evaluated: acceptable and safer")
	}
}
