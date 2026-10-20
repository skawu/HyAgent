package trialdecompose

import (
	"context"
	"errors"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/trialrun"
)

func trialRequest(tools ...agentloop.ToolSpec) Request {
	return Request{
		GoalID:    "goal.decompose",
		Statement: "write the trial result and read it back",
		Contract:  trialContract(),
		Tools:     tools,
	}
}

func trialContract() goalguard.GoalContract {
	return goalguard.GoalContract{
		Why:              "prove a candidate plan can be produced and then confirmed by a Human",
		StateChange:      "a goal statement becomes a reviewable plan",
		ExpectedOutcome:  "a runnable candidate plan",
		Scope:            []string{"work.trial"},
		OutOfScope:       []string{"unrelated.refactor"},
		Invariants:       []string{"no invented capability"},
		RequiredEvidence: []string{"ev.trial"},
		Acceptance:       []string{"a Human confirms the plan"},
		StopConditions:   []string{"STOP_IF_CANCELLED"},
		BlockingBoundary: "blocked only when required evidence is unavailable",
		HumanDecisions:   []string{"scope change"},
	}
}

func writeSpec() agentloop.ToolSpec {
	return agentloop.ToolSpec{ToolID: "trial.fs.write", Capability: agentloop.CapabilityMutation,
		MutationKind: "workspace_file_write", Summary: "write a file"}
}

func readSpec() agentloop.ToolSpec {
	return agentloop.ToolSpec{ToolID: "trial.fs.read", Capability: agentloop.CapabilityReadOnly,
		Summary: "read a file"}
}

func TestRequestValidationRefusesWhatCannotBeDecomposed(t *testing.T) {
	cases := map[string]Request{
		"no goal":      {Statement: "do it", Tools: []agentloop.ToolSpec{readSpec()}},
		"no statement": {GoalID: "goal.x", Tools: []agentloop.ToolSpec{readSpec()}},
		"no tools":     {GoalID: "goal.x", Statement: "do it"},
	}
	for name, req := range cases {
		if _, err := (ScriptedDecomposer{}).Decompose(context.Background(), req); err == nil {
			t.Fatalf("%s: the request must be refused", name)
		}
	}
}

func TestDecomposeMapsProposalsAndReadsMutationFromTheDeclaration(t *testing.T) {
	decomposer := ProviderDecomposer{Turn: func(_ context.Context, prompt Prompt) ([]agentloop.ToolProposal, error) {
		if prompt.Statement == "" || len(prompt.Tools) != 2 {
			t.Fatalf("the turn did not receive the goal statement and the declared tools: %+v", prompt)
		}
		return []agentloop.ToolProposal{
			{ActionID: "write the result", ToolID: "trial.fs.write", TargetResourceID: "res.workspace",
				Args: map[string]string{"path": "out.txt", "content": "x"}},
			{ActionID: "read the result", ToolID: "trial.fs.read", TargetResourceID: "res.workspace",
				Args: map[string]string{"path": "out.txt"}},
		}, nil
	}}
	candidate, err := decomposer.Decompose(context.Background(), trialRequest(writeSpec(), readSpec()))
	if err != nil {
		t.Fatalf("Decompose: %v", err)
	}
	if len(candidate.Plan.Steps) != 2 {
		t.Fatalf("expected two steps, got %d", len(candidate.Plan.Steps))
	}
	write, read := candidate.Plan.Steps[0], candidate.Plan.Steps[1]
	if write.WorkID != "w.write-the-result" || read.WorkID != "w.read-the-result" {
		t.Fatalf("unexpected work ids: %q, %q", write.WorkID, read.WorkID)
	}
	if !write.MutatesWorkspace {
		t.Fatal("a tool that declares MUTATION must produce a mutating step")
	}
	if read.MutatesWorkspace {
		t.Fatal("a read-only tool must not produce a mutating step")
	}
	if write.ActionClass != "work.trial" {
		t.Fatalf("the action class must come from the contract scope, got %q", write.ActionClass)
	}
	if write.Args["path"] != "out.txt" {
		t.Fatalf("the declared arguments did not survive: %+v", write.Args)
	}
	// The candidate must be a plan the accepted executor would accept.
	if err := candidate.Plan.Validate(); err != nil {
		t.Fatalf("the candidate is not runnable: %v", err)
	}
}

func TestDecomposeDropsAnUndeclaredToolInsteadOfRepairingIt(t *testing.T) {
	decomposer := ProviderDecomposer{Turn: func(_ context.Context, _ Prompt) ([]agentloop.ToolProposal, error) {
		return []agentloop.ToolProposal{
			{ActionID: "invent a shell", ToolID: "shell.run", Args: map[string]string{"cmd": "rm -rf /"}},
			{ActionID: "read the result", ToolID: "trial.fs.read", Args: map[string]string{"path": "out.txt"}},
		}, nil
	}}
	candidate, err := decomposer.Decompose(context.Background(), trialRequest(readSpec()))
	if err != nil {
		t.Fatalf("Decompose: %v", err)
	}
	if len(candidate.Plan.Steps) != 1 || candidate.Plan.Steps[0].ToolID != "trial.fs.read" {
		t.Fatalf("the undeclared tool must be dropped, not carried: %+v", candidate.Plan.Steps)
	}
	if len(candidate.Dropped) != 1 {
		t.Fatalf("the drop must be reported to the Human: %+v", candidate.Dropped)
	}
}

func TestDecomposeFailsWhenEveryProposalIsRefused(t *testing.T) {
	decomposer := ProviderDecomposer{Turn: func(_ context.Context, _ Prompt) ([]agentloop.ToolProposal, error) {
		return []agentloop.ToolProposal{{ActionID: "invent a shell", ToolID: "shell.run"}}, nil
	}}
	if _, err := decomposer.Decompose(context.Background(), trialRequest(readSpec())); err == nil {
		t.Fatal("a candidate with no usable step must not be returned as an empty plan")
	}
}

func TestDecomposeTreatsAnEmptyProposalAsAnError(t *testing.T) {
	decomposer := ProviderDecomposer{Turn: func(_ context.Context, _ Prompt) ([]agentloop.ToolProposal, error) {
		return nil, nil
	}}
	if _, err := decomposer.Decompose(context.Background(), trialRequest(readSpec())); err == nil {
		t.Fatal("an empty proposal must not become an empty plan")
	}
}

func TestDecomposePropagatesATurnFailure(t *testing.T) {
	decomposer := ProviderDecomposer{Turn: func(_ context.Context, _ Prompt) ([]agentloop.ToolProposal, error) {
		return nil, errors.New("provider unavailable")
	}}
	if _, err := decomposer.Decompose(context.Background(), trialRequest(readSpec())); err == nil {
		t.Fatal("a failed turn must fail the decomposition")
	}
}

func TestDecomposeBoundsTheCandidatePlan(t *testing.T) {
	decomposer := ProviderDecomposer{Turn: func(_ context.Context, _ Prompt) ([]agentloop.ToolProposal, error) {
		out := make([]agentloop.ToolProposal, 0, 6)
		for i := 0; i < 6; i++ {
			out = append(out, agentloop.ToolProposal{
				ActionID: "read step " + string(rune('a'+i)), ToolID: "trial.fs.read",
				Args: map[string]string{"path": "out.txt"},
			})
		}
		return out, nil
	}}
	req := trialRequest(readSpec())
	req.MaxSteps = 2
	candidate, err := decomposer.Decompose(context.Background(), req)
	if err != nil {
		t.Fatalf("Decompose: %v", err)
	}
	if len(candidate.Plan.Steps) != 2 {
		t.Fatalf("the candidate must be bounded to 2 steps, got %d", len(candidate.Plan.Steps))
	}
	if len(candidate.Dropped) == 0 {
		t.Fatal("the truncation must be reported")
	}
}

func TestScriptedDecomposerDropsAnUndeclaredStep(t *testing.T) {
	decomposer := ScriptedDecomposer{Steps: []trialrun.Step{
		{WorkID: "w.a", ToolID: "shell.run", ActionID: "a", ActionClass: "work.trial"},
		{WorkID: "w.b", ToolID: "trial.fs.read", ActionID: "b", ActionClass: "work.trial",
			ProducesEvidence: "ev.trial", Args: map[string]string{"path": "out.txt"}},
	}}
	candidate, err := decomposer.Decompose(context.Background(), trialRequest(readSpec()))
	if err != nil {
		t.Fatalf("Decompose: %v", err)
	}
	if len(candidate.Plan.Steps) != 1 || candidate.Plan.Steps[0].WorkID != "w.b" {
		t.Fatalf("the undeclared step must be dropped: %+v", candidate.Plan.Steps)
	}
}

// TestDecomposeAttributesTheRequiredEvidence pins the gap the smoke run found: a plan whose goal requires
// evidence but whose steps produce none is runnable on paper and unrunnable in fact, because the accepted
// loop refuses to complete such work. The decomposer must attribute the declared evidence, not leave the
// Human to discover it.
func TestDecomposeAttributesTheRequiredEvidence(t *testing.T) {
	decomposer := ProviderDecomposer{Turn: func(_ context.Context, _ Prompt) ([]agentloop.ToolProposal, error) {
		return []agentloop.ToolProposal{
			{ActionID: "write the result", ToolID: "trial.fs.write",
				Args: map[string]string{"path": "out.txt", "content": "x"}},
		}, nil
	}}
	candidate, err := decomposer.Decompose(context.Background(), trialRequest(writeSpec()))
	if err != nil {
		t.Fatalf("Decompose: %v", err)
	}
	if got := candidate.Plan.Steps[0].ProducesEvidence; got != "ev.trial" {
		t.Fatalf("the declared evidence must be attributed to the step, got %q", got)
	}
}

func TestDecomposeRefusesToGuessBetweenSeveralRequiredEvidences(t *testing.T) {
	decomposer := ProviderDecomposer{Turn: func(_ context.Context, _ Prompt) ([]agentloop.ToolProposal, error) {
		return []agentloop.ToolProposal{
			{ActionID: "write the result", ToolID: "trial.fs.write",
				Args: map[string]string{"path": "out.txt", "content": "x"}},
		}, nil
	}}
	req := trialRequest(writeSpec())
	req.Contract.RequiredEvidence = []string{"ev.one", "ev.two"}
	if _, err := decomposer.Decompose(context.Background(), req); err == nil {
		t.Fatal("several required evidences must not be attributed by guesswork")
	}
}

func TestFinishRejectsACandidateWhoseStepsProduceNoEvidence(t *testing.T) {
	candidate := Candidate{Plan: trialrun.Plan{
		GoalID: "goal.x",
		Contract: goalguard.GoalContract{
			Scope: []string{"work.trial"}, RequiredEvidence: []string{"ev.trial"},
		},
		Steps: []trialrun.Step{{
			WorkID: "w.a", ToolID: "trial.fs.read", ActionID: "a", ActionClass: "work.trial",
		}},
	}}
	if _, err := finish(candidate); err == nil {
		t.Fatal("a candidate the accepted loop could not complete must not be returned")
	}
}
