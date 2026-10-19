// Package trialrun executes a Human-confirmed plan through the real Native Agent Loop.
//
// This is the M1 slice of the first trial-able version: a plan is a list of steps a Human reviewed, each
// naming a declared tool and its exact arguments. The package does not decide anything the loop owns —
// it registers the steps as Work, lets the loop admit them through Goal Guard, invokes the declared tools
// and reports the durable outcome of every step. It never invents a completion: a step that did not
// succeed is reported as it is.
//
// A plan is deliberately explicit. The decomposer that produces plans from a natural-language goal is a
// separate concern (M2/M3); until it exists, the Human is the decomposer, and this package is the honest
// executor of that decision.
package trialrun

import (
	"context"
	"errors"
	"fmt"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// Step is one Human-confirmed action. It names a declared tool and the exact arguments; nothing here is
// inferred from a title or a tool name.
type Step struct {
	WorkID           string
	Title            string
	ToolID           string
	ActionID         string
	TargetResourceID string
	Args             map[string]string
	// MutatesWorkspace declares that this step changes workspace state. It is a declaration by the plan
	// author, never an inference: the loop and Goal Guard decide what it means.
	MutatesWorkspace bool
	// ActionClass must be inside the goal contract's scope, or admission refuses the step.
	ActionClass string
	// ProducesEvidence names the evidence this step produces, when the goal declares required evidence.
	// The identity is declared by the plan; the tool only attests that it produced the artifact.
	ProducesEvidence string
}

// Plan is the Human-confirmed work list for one goal.
type Plan struct {
	GoalID   string
	Contract goalguard.GoalContract
	Steps    []Step
}

// Ownership declares who is responsible for the resource a plan acts on, and the Human evidence that
// says so. A tool that acts on a resource is refused unless this is registered first: responsibility is
// never inferred from the fact that the file happens to sit in a workspace.
type Ownership struct {
	// ResourceID names the managed resource the plan's tools act on.
	ResourceID string
	// ResourceKind is the accepted resource kind, for example "workspace".
	ResourceKind string
	// DisplayName is the Human-readable resource name.
	DisplayName string
	// EvidenceID identifies the registered responsibility evidence.
	EvidenceID string
	// HumanEvidenceID names the Human evidence the decision rests on. It is required by the accepted
	// responsibility contract for a Human-decision claim and must match the locator's content.
	HumanEvidenceID string
	// HumanEvidenceRef is the locator of the Human evidence the claim rests on, for example a file under
	// .agents/requirements/evidence/. It must exist: an unverifiable locator cannot carry responsibility.
	HumanEvidenceRef string
	// Basis states why this party is responsible.
	Basis string
	// Party is the responsible party, and PartyRef identifies it concretely.
	Party    responsibility.ResponsibleParty
	PartyRef string
}

// Validate checks an ownership declaration before anything is registered.
func (o Ownership) Validate() error {
	switch {
	case o.ResourceID == "":
		return errors.New("trialrun: ownership needs a resource id")
	case o.EvidenceID == "":
		return errors.New("trialrun: ownership needs an evidence id")
	case o.HumanEvidenceID == "":
		return errors.New("trialrun: ownership needs the Human evidence id it rests on")
	case o.HumanEvidenceRef == "":
		return errors.New("trialrun: ownership needs a Human evidence locator")
	case o.Basis == "":
		return errors.New("trialrun: ownership needs a basis")
	case o.PartyRef == "":
		return errors.New("trialrun: ownership needs a party reference")
	}
	if !knownParty(o.Party) {
		return fmt.Errorf("trialrun: %q is not a known responsible party", o.Party)
	}
	return nil
}

// knownParty mirrors the accepted responsibility contract without importing its unexported table twice.
func knownParty(party responsibility.ResponsibleParty) bool {
	switch party {
	case responsibility.PartyUser, responsibility.PartyHyAgent, responsibility.PartyEnterprise,
		responsibility.PartyThirdParty, responsibility.PartyProvider,
		responsibility.PartyExecutionTarget, responsibility.PartyExternalService:
		return true
	default:
		return false
	}
}

// RegisterOwnership records the resource, the Human evidence and the responsibility claims for the given
// dimensions. It is idempotent per evidence id: registering the same evidence twice is refused by the
// accepted registry, so a caller that re-runs a plan on the same workspace must reuse the recorded
// evidence.
func RegisterOwnership(ctx context.Context, registry *responsibility.Registry, o Ownership,
	dimensions ...responsibility.Dimension) error {
	if err := o.Validate(); err != nil {
		return err
	}
	if len(dimensions) == 0 {
		return errors.New("trialrun: ownership must cover at least one responsibility dimension")
	}
	// The resource must exist before a claim can name it. A claim about an unknown resource is exactly
	// the "relation fact upgraded to responsibility fact" mistake the accepted contract refuses.
	if _, err := registry.RegisterResource(ctx, responsibility.Resource{
		ResourceID:  o.ResourceID,
		Kind:        o.ResourceKind,
		DisplayName: o.DisplayName,
		Locator:     o.HumanEvidenceRef,
	}); err != nil {
		return fmt.Errorf("trialrun: registering the resource: %w", err)
	}
	if _, err := registry.RegisterResponsibilityEvidence(ctx, responsibility.ResponsibilityEvidence{
		EvidenceID:      o.EvidenceID,
		Kind:            responsibility.EvidenceHumanDecision,
		HumanEvidenceID: o.HumanEvidenceID,
		Locator:         o.HumanEvidenceRef,
		Basis:           o.Basis,
	}); err != nil {
		return fmt.Errorf("trialrun: registering responsibility evidence: %w", err)
	}
	for _, dimension := range dimensions {
		if _, err := registry.WriteResponsibilityClaim(ctx, responsibility.WriteClaimInput{
			ClaimID:    fmt.Sprintf("claim.%s.%s", o.ResourceID, dimension),
			ResourceID: o.ResourceID,
			Dimension:  dimension,
			Party:      o.Party,
			PartyRef:   o.PartyRef,
			EvidenceID: o.EvidenceID,
			Basis:      o.Basis,
			AssertedBy: o.PartyRef,
		}); err != nil {
			return fmt.Errorf("trialrun: recording the %s claim: %w", dimension, err)
		}
	}
	return nil
}

// RequiredDimensions collects the responsibility dimensions the declared tools demand, so a caller can
// register ownership for exactly what the plan needs instead of guessing.
func RequiredDimensions(tools []agentloop.Tool) []responsibility.Dimension {
	seen := map[responsibility.Dimension]bool{}
	var out []responsibility.Dimension
	for _, tool := range tools {
		for _, check := range tool.Spec().ResponsibilityChecks {
			if !seen[check.Dimension] {
				seen[check.Dimension] = true
				out = append(out, check.Dimension)
			}
		}
	}
	return out
}

// StepResult is what actually happened to one step. Success is only ever read from the loop's own
// outcome, never asserted by this package.
type StepResult struct {
	Step      Step
	Outcome   agentloop.RunOutcome
	Err       error
	Succeeded bool
}

// Completed reports whether the loop itself completed this step. A step that was blocked, failed,
// deferred or left uncertain is not completed, and this package never repairs that reading.
func (r StepResult) Completed() bool {
	return r.Err == nil &&
		r.Outcome.StopReason == agentloop.StopCompleted &&
		r.Outcome.WorkState == agentloop.WorkSucceeded
}

// PlanProvider proposes exactly the declared action of one step, then finishes the turn. It exists so a
// confirmed plan can be executed deterministically: the model boundary is not consulted, and no
// capability is proposed that the plan did not declare.
type PlanProvider struct {
	steps map[string]Step
}

// Turn implements agentloop.Provider for one declared plan.
func (p PlanProvider) Turn(_ context.Context, req agentloop.ProviderRequest) (agentloop.ProviderResponse, error) {
	step, ok := p.steps[req.WorkID]
	if !ok {
		return agentloop.ProviderResponse{}, fmt.Errorf("trialrun: no declared step for work %q", req.WorkID)
	}
	if req.TurnNumber <= 1 {
		return agentloop.ProviderResponse{Proposals: []agentloop.ToolProposal{{
			ActionID:         step.ActionID,
			ToolID:           step.ToolID,
			TargetResourceID: step.TargetResourceID,
			Args:             step.Args,
		}}}, nil
	}
	return agentloop.ProviderResponse{Final: true, Summary: "declared step finished"}, nil
}

// Validate checks a plan before anything is opened or executed. It refuses an empty plan, duplicate work
// ids, steps without a declared tool or action, and an action class outside the contract scope.
func (p Plan) Validate() error {
	if p.GoalID == "" {
		return errors.New("trialrun: a goal id is required")
	}
	if len(p.Steps) == 0 {
		return errors.New("trialrun: a plan needs at least one confirmed step")
	}
	scope := map[string]bool{}
	for _, class := range p.Contract.Scope {
		scope[class] = true
	}
	seen := map[string]bool{}
	for i, step := range p.Steps {
		switch {
		case step.WorkID == "":
			return fmt.Errorf("trialrun: step %d has no work id", i)
		case step.ToolID == "":
			return fmt.Errorf("trialrun: step %q declares no tool", step.WorkID)
		case step.ActionID == "":
			return fmt.Errorf("trialrun: step %q declares no action id", step.WorkID)
		case step.ActionClass == "":
			return fmt.Errorf("trialrun: step %q declares no action class", step.WorkID)
		}
		if seen[step.WorkID] {
			return fmt.Errorf("trialrun: duplicate work id %q", step.WorkID)
		}
		seen[step.WorkID] = true
		if len(scope) > 0 && !scope[step.ActionClass] {
			return fmt.Errorf("trialrun: step %q uses action class %q outside the goal scope", step.WorkID, step.ActionClass)
		}
	}
	return nil
}

// Execute runs one confirmed plan against one workspace and returns the outcome of every step in order.
//
// Ownership is registered before any step runs. When ownership is nil the plan still executes, and every
// resource-acting step is refused by the accepted responsibility gate — which is the correct fail-closed
// behaviour, not an error this package repairs.
//
// A step that fails does not abort the plan by default: the caller decides what a non-successful step
// means, exactly as a Human would.
func Execute(ctx context.Context, workspaceRoot string, plan Plan, ownership *Ownership,
	tools []agentloop.Tool) ([]StepResult, error) {
	if err := plan.Validate(); err != nil {
		return nil, err
	}
	registry, err := agentloop.NewToolRegistry(tools...)
	if err != nil {
		return nil, fmt.Errorf("trialrun: registering tools: %w", err)
	}
	byStep := map[string]Step{}
	for _, step := range plan.Steps {
		if !registry.Declares(step.ToolID) {
			return nil, fmt.Errorf("trialrun: step %q uses undeclared tool %q", step.WorkID, step.ToolID)
		}
		// The evidence identity the step declares is handed to the tool as an argument. The tool attests
		// that it produced the artifact; the plan decides what the artifact proves.
		if step.ProducesEvidence != "" {
			args := make(map[string]string, len(step.Args)+1)
			for k, v := range step.Args {
				args[k] = v
			}
			args["evidence_id"] = step.ProducesEvidence
			step.Args = args
		}
		byStep[step.WorkID] = step
	}
	responsibilityRegistry, err := responsibility.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, fmt.Errorf("trialrun: opening responsibility: %w", err)
	}
	defer func() { _ = responsibilityRegistry.Close() }()

	if ownership != nil {
		if err := RegisterOwnership(ctx, responsibilityRegistry, *ownership, RequiredDimensions(tools)...); err != nil {
			return nil, err
		}
	}

	// The goal is bootstrapped on the same workspace the loop will open, so both observe one factstore.
	guard, err := goalguard.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, fmt.Errorf("trialrun: opening goal guard: %w", err)
	}
	if _, err := guard.BootstrapGoal(ctx, plan.GoalID, plan.Contract); err != nil {
		_ = guard.Close()
		return nil, fmt.Errorf("trialrun: bootstrapping the goal: %w", err)
	}
	if err := guard.Close(); err != nil {
		return nil, fmt.Errorf("trialrun: closing the bootstrap guard: %w", err)
	}

	loop, err := agentloop.Open(ctx, workspaceRoot, agentloop.Options{
		Provider:       PlanProvider{steps: byStep},
		Tools:          registry,
		Responsibility: responsibilityRegistry,
	})
	if err != nil {
		return nil, fmt.Errorf("trialrun: opening the loop: %w", err)
	}
	defer func() { _ = loop.Close() }()

	results := make([]StepResult, 0, len(plan.Steps))
	for _, step := range plan.Steps {
		work := agentloop.Work{
			WorkID:           step.WorkID,
			GoalID:           plan.GoalID,
			Title:            step.Title,
			WorkClass:        step.ActionClass,
			ActionClass:      step.ActionClass,
			ServesOutcome:    plan.Contract.ExpectedOutcome,
			AdvancesEvidence: plan.Contract.RequiredEvidence,
			MutatesWorkspace: step.MutatesWorkspace,
		}
		registered, err := loop.RegisterWork(ctx, work)
		if err != nil {
			results = append(results, StepResult{Step: step, Err: fmt.Errorf("registering work: %w", err)})
			continue
		}
		outcome, runErr := loop.RunWork(ctx, registered.WorkID, agentloop.Budget{})
		results = append(results, StepResult{Step: step, Outcome: outcome, Err: runErr})
	}
	return results, nil
}
