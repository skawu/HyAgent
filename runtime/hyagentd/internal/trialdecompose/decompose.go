// Package trialdecompose turns a Human's goal statement into a CANDIDATE plan.
//
// This is the missing piece that keeps a Human in the loop: until now the plan was written by hand. A
// candidate plan is never executed. It is written to a file, shown to the Human, and only a
// Human-confirmed plan reaches trialrun. The decomposer therefore optimises for "nothing is invented",
// not for "the proposal is clever":
//
//   - every proposed step must name a DECLARED tool; a proposal for an undeclared tool is dropped and
//     reported, never repaired into something plausible;
//   - the action class is taken from the goal contract's declared scope, never from the tool name;
//   - the mutation declaration is read from the tool's own declared capability, never guessed from a
//     name or from the wording of the goal;
//   - an empty proposal set is an error, not an empty plan;
//   - the result must pass trialrun.Plan.Validate before it is returned.
//
// Model boundary: the accepted agentloop.Provider surface carries no free-text statement channel (its
// ProviderRequest has goal identity, context and tool specs only), so this package defines the trial's
// own narrow turn function. Wiring it to the accepted provider routing (#89) is future work; this is not
// a second model router and it selects no model.
package trialdecompose

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/trialrun"
)

// DefaultMaxSteps bounds a candidate plan so a single decomposition cannot produce an unbounded work list.
const DefaultMaxSteps = 12

// Request is one decomposition attempt.
type Request struct {
	// GoalID is the goal the plan will serve.
	GoalID string
	// Statement is the Human's own words about what should happen.
	Statement string
	// Contract is the goal contract the candidate plan must respect.
	Contract goalguard.GoalContract
	// Tools are the declared tool specs the plan may use. A proposal outside this set is dropped.
	Tools []agentloop.ToolSpec
	// MaxSteps bounds the candidate plan. Zero selects DefaultMaxSteps.
	MaxSteps int
}

// Prompt is everything one decomposition turn may know: the goal statement, the contract and the declared
// tools. Nothing else is passed, so a model cannot be tempted to invent beyond the declarations.
type Prompt struct {
	GoalID    string
	Statement string
	Contract  goalguard.GoalContract
	Tools     []agentloop.ToolSpec
}

// TurnFunc is one model turn. It returns proposed actions; it never executes anything.
type TurnFunc func(ctx context.Context, prompt Prompt) ([]agentloop.ToolProposal, error)

// Candidate is a plan awaiting Human confirmation. It is not a plan: trialrun never sees it until a Human
// writes it out and confirms it.
type Candidate struct {
	Plan      trialrun.Plan `json:"plan"`
	Rationale string        `json:"rationale"`
	// Dropped records what the decomposer refused to carry into the plan, so the Human sees the gaps
	// instead of a silently cleaned-up proposal.
	Dropped []string `json:"dropped,omitempty"`
}

// Decomposer proposes a candidate plan for one goal statement.
type Decomposer interface {
	Decompose(ctx context.Context, req Request) (Candidate, error)
}

// ProviderDecomposer asks one turn for proposals and maps them into a candidate plan. It never executes
// anything and never repairs a proposal.
type ProviderDecomposer struct {
	// Turn is the model boundary. Required.
	Turn TurnFunc
	// WorkPrefix prefixes generated work ids so a candidate plan is readable before confirmation.
	WorkPrefix string
}

// Decompose runs one turn and maps its proposals into a candidate plan.
func (d ProviderDecomposer) Decompose(ctx context.Context, req Request) (Candidate, error) {
	if d.Turn == nil {
		return Candidate{}, errors.New("trialdecompose: a turn function is required")
	}
	if err := validateRequest(req); err != nil {
		return Candidate{}, err
	}
	declared := map[string]agentloop.ToolSpec{}
	for _, spec := range req.Tools {
		declared[spec.ToolID] = spec
	}
	proposals, err := d.Turn(ctx, Prompt{
		GoalID: req.GoalID, Statement: req.Statement, Contract: req.Contract, Tools: req.Tools,
	})
	if err != nil {
		return Candidate{}, fmt.Errorf("trialdecompose: the turn failed: %w", err)
	}
	if len(proposals) == 0 {
		// An empty proposal is not an empty plan: the Human is told the decomposer produced nothing.
		return Candidate{}, errors.New("trialdecompose: the turn proposed no steps")
	}
	return buildCandidate(req, declared, proposals, d.WorkPrefix)
}

// ScriptedDecomposer is a deterministic decomposer for proofs and for callers that already know the plan
// shape. It carries the same guarantees as ProviderDecomposer: nothing is invented, everything declared.
type ScriptedDecomposer struct {
	Steps []trialrun.Step
}

// Decompose returns the scripted steps as a candidate plan after the same validation.
func (d ScriptedDecomposer) Decompose(_ context.Context, req Request) (Candidate, error) {
	if err := validateRequest(req); err != nil {
		return Candidate{}, err
	}
	declared := map[string]agentloop.ToolSpec{}
	for _, spec := range req.Tools {
		declared[spec.ToolID] = spec
	}
	candidate := Candidate{Plan: trialrun.Plan{GoalID: req.GoalID, Contract: req.Contract}}
	for _, step := range d.Steps {
		if _, ok := declared[step.ToolID]; !ok {
			candidate.Dropped = append(candidate.Dropped,
				fmt.Sprintf("dropped %s: tool %q is not declared", step.WorkID, step.ToolID))
			continue
		}
		candidate.Plan.Steps = append(candidate.Plan.Steps, step)
	}
	return finish(candidate)
}

func buildCandidate(req Request, declared map[string]agentloop.ToolSpec,
	proposals []agentloop.ToolProposal, prefix string) (Candidate, error) {
	if prefix == "" {
		prefix = "w"
	}
	candidate := Candidate{Plan: trialrun.Plan{GoalID: req.GoalID, Contract: req.Contract}}
	scope := map[string]bool{}
	for _, class := range req.Contract.Scope {
		scope[class] = true
	}
	seen := map[string]bool{}
	for _, proposal := range proposals {
		spec, ok := declared[proposal.ToolID]
		if !ok {
			candidate.Dropped = append(candidate.Dropped,
				fmt.Sprintf("dropped %s: tool %q is not declared", proposal.ActionID, proposal.ToolID))
			continue
		}
		class := actionClass(req.Contract)
		if len(scope) > 0 && !scope[class] {
			candidate.Dropped = append(candidate.Dropped,
				fmt.Sprintf("dropped %s: action class %q is outside the goal scope", proposal.ActionID, class))
			continue
		}
		workID := prefix + "." + slug(proposal.ActionID)
		if workID == "" || seen[workID] {
			candidate.Dropped = append(candidate.Dropped,
				fmt.Sprintf("dropped %s: it produced no usable or a duplicate work id", proposal.ActionID))
			continue
		}
		seen[workID] = true
		candidate.Plan.Steps = append(candidate.Plan.Steps, trialrun.Step{
			WorkID:           workID,
			Title:            proposal.ActionID,
			ToolID:           proposal.ToolID,
			ActionID:         proposal.ActionID,
			TargetResourceID: proposal.TargetResourceID,
			Args:             proposal.Args,
			// The mutation declaration is read from the tool's own declared capability. A tool that
			// declares MUTATION mutates; nothing here is inferred from wording.
			MutatesWorkspace: spec.Capability == agentloop.CapabilityMutation,
			ActionClass:      class,
		})
	}
	if len(candidate.Plan.Steps) == 0 {
		return Candidate{}, fmt.Errorf("trialdecompose: every proposed step was refused: %s",
			strings.Join(candidate.Dropped, "; "))
	}
	if limit := maxSteps(req.MaxSteps); len(candidate.Plan.Steps) > limit {
		candidate.Dropped = append(candidate.Dropped, fmt.Sprintf(
			"truncated to %d steps: the turn proposed %d", limit, len(candidate.Plan.Steps)))
		candidate.Plan.Steps = candidate.Plan.Steps[:limit]
	}
	// A goal that declares required evidence needs steps that declare producing it, or the accepted loop
	// will refuse to complete them. The draft path attributes the single declared evidence to every step;
	// with several declared evidences it cannot know which step produces which, so it refuses instead of
	// guessing.
	evidence, err := requiredEvidence(req.Contract)
	if err != nil {
		return Candidate{}, err
	}
	if evidence != "" {
		for i := range candidate.Plan.Steps {
			candidate.Plan.Steps[i].ProducesEvidence = evidence
		}
	}
	return finish(candidate)
}

// requiredEvidence returns the single evidence identity the contract requires, or an error when the
// contract declares none or several. A draft that cannot attribute evidence is not a runnable plan.
func requiredEvidence(contract goalguard.GoalContract) (string, error) {
	switch len(contract.RequiredEvidence) {
	case 0:
		return "", nil
	case 1:
		return contract.RequiredEvidence[0], nil
	default:
		return "", fmt.Errorf("trialdecompose: the contract declares %d required evidences; "+
			"the draft path cannot attribute them to steps, confirm the plan by hand",
			len(contract.RequiredEvidence))
	}
}

func finish(candidate Candidate) (Candidate, error) {
	// The candidate must be a plan the accepted executor would accept, or the Human is being shown
	// something that cannot run.
	if err := candidate.Plan.Validate(); err != nil {
		return Candidate{}, fmt.Errorf("trialdecompose: the candidate is not a runnable plan: %w", err)
	}
	// A goal that requires evidence but a plan that produces none is runnable on paper and unrunnable in
	// fact: the loop refuses to complete the work. Catch it here, before a Human is asked to confirm it.
	if len(candidate.Plan.Contract.RequiredEvidence) > 0 {
		for _, step := range candidate.Plan.Steps {
			if step.ProducesEvidence == "" {
				return Candidate{}, fmt.Errorf(
					"trialdecompose: the contract requires evidence %v but step %q declares none",
					candidate.Plan.Contract.RequiredEvidence, step.WorkID)
			}
		}
	}
	candidate.Rationale = fmt.Sprintf("%d steps proposed, %d refused or truncated",
		len(candidate.Plan.Steps), len(candidate.Dropped))
	return candidate, nil
}

func validateRequest(req Request) error {
	switch {
	case req.GoalID == "":
		return errors.New("trialdecompose: a goal id is required")
	case strings.TrimSpace(req.Statement) == "":
		return errors.New("trialdecompose: a goal statement is required")
	case len(req.Tools) == 0:
		return errors.New("trialdecompose: at least one declared tool is required")
	}
	return nil
}

// actionClass picks the plan's action class. It is taken from the goal contract's declared scope, never
// from the tool name: a tool does not get to choose which class of work it performs.
func actionClass(contract goalguard.GoalContract) string {
	if len(contract.Scope) > 0 {
		return contract.Scope[0]
	}
	return "work.trial"
}

func maxSteps(requested int) int {
	if requested > 0 {
		return requested
	}
	return DefaultMaxSteps
}

// slug renders an action id as a work-id fragment, keeping only characters that cannot confuse a reader
// or a later identity computation.
func slug(actionID string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(actionID)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_' || r == '.':
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}
