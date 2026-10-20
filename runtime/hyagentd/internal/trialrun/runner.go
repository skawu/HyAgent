package trialrun

import (
	"context"
	"fmt"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// Runner executes a confirmed plan with restart resumability.
//
// Concurrency is deliberately fixed at one step at a time. The accepted loop admits every action against
// one goal revision and records it in one factstore transaction, and a parallel second step was measured
// to fail with SQLITE_BUSY on the same workspace rather than to wait. Advertising a bound we cannot keep
// would be exactly the kind of unbacked capability claim this project refuses, so the runner runs steps
// in plan order until the accepted runtime proves concurrent admission.
type Runner struct{}

// Session is one open execution context: the loop and the responsibility registry stay open across steps
// so a run can be resumed.
type Session struct {
	loop           *agentloop.Loop
	responsibility *responsibility.Registry
	plan           Plan
	steps          []Step
	closed         bool
}

// OpenSession validates the plan, bootstraps the goal, registers ownership and opens the loop. Registering
// work is idempotent here: a step whose work already exists is not registered again, which is what makes
// a resumed run possible without a duplicate-work refusal.
func OpenSession(ctx context.Context, workspaceRoot string, plan Plan, ownership *Ownership,
	tools []agentloop.Tool, runner Runner) (*Session, error) {
	if err := plan.Validate(); err != nil {
		return nil, err
	}
	registry, err := agentloop.NewToolRegistry(tools...)
	if err != nil {
		return nil, fmt.Errorf("trialrun: registering tools: %w", err)
	}
	prepared := make([]Step, 0, len(plan.Steps))
	for _, step := range plan.Steps {
		if !registry.Declares(step.ToolID) {
			return nil, fmt.Errorf("trialrun: step %q uses undeclared tool %q", step.WorkID, step.ToolID)
		}
		if step.ProducesEvidence != "" {
			args := make(map[string]string, len(step.Args)+1)
			for k, v := range step.Args {
				args[k] = v
			}
			args["evidence_id"] = step.ProducesEvidence
			step.Args = args
		}
		prepared = append(prepared, step)
	}

	responsibilityRegistry, err := responsibility.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, fmt.Errorf("trialrun: opening responsibility: %w", err)
	}
	if ownership != nil {
		if err := RegisterOwnership(ctx, responsibilityRegistry, *ownership, RequiredDimensions(tools)...); err != nil {
			_ = responsibilityRegistry.Close()
			return nil, err
		}
	}

	guard, err := goalguard.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, fmt.Errorf("trialrun: opening goal guard: %w", err)
	}
	// A resumed run must not try to bootstrap a goal that already exists. The current goal is read first;
	// a different goal on the same workspace is a conflict this package refuses to paper over.
	current, goalErr := guard.CurrentGoal(ctx)
	switch {
	case goalErr != nil:
		if _, err := guard.BootstrapGoal(ctx, plan.GoalID, plan.Contract); err != nil {
			_ = guard.Close()
			return nil, fmt.Errorf("trialrun: bootstrapping the goal: %w", err)
		}
	case current.GoalID != plan.GoalID:
		_ = guard.Close()
		return nil, fmt.Errorf("trialrun: workspace already carries goal %q, plan declares %q",
			current.GoalID, plan.GoalID)
	}
	if err := guard.Close(); err != nil {
		return nil, fmt.Errorf("trialrun: closing the bootstrap guard: %w", err)
	}

	loop, err := agentloop.Open(ctx, workspaceRoot, agentloop.Options{
		Provider:       PlanProvider{steps: indexSteps(prepared)},
		Tools:          registry,
		Responsibility: responsibilityRegistry,
	})
	if err != nil {
		_ = responsibilityRegistry.Close()
		return nil, fmt.Errorf("trialrun: opening the loop: %w", err)
	}
	session := &Session{loop: loop, responsibility: responsibilityRegistry, plan: plan, steps: prepared}
	for _, step := range prepared {
		existing, err := loop.CurrentWork(ctx, step.WorkID)
		if err == nil && existing.WorkID == step.WorkID {
			continue // a resumed run must not re-register work it already has
		}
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
		if _, err := loop.RegisterWork(ctx, work); err != nil {
			_ = loop.Close()
			return nil, fmt.Errorf("trialrun: registering work %q: %w", step.WorkID, err)
		}
	}
	return session, nil
}

func indexSteps(steps []Step) map[string]Step {
	out := make(map[string]Step, len(steps))
	for _, step := range steps {
		out[step.WorkID] = step
	}
	return out
}

// Close releases the loop and the responsibility registry. It is safe to call more than once.
func (s *Session) Close() error {
	if s.closed {
		return nil
	}
	s.closed = true
	err := s.loop.Close()
	if closeErr := s.responsibility.Close(); err == nil {
		err = closeErr
	}
	return err
}

// Run executes every step of the plan in plan order and returns one result per step. A step whose work
// already succeeded is skipped, never re-run: re-running a mutating step is exactly the double side effect
// the loop exists to prevent.
func (s *Session) Run(ctx context.Context) []StepResult {
	results := make([]StepResult, len(s.steps))
	for i, step := range s.steps {
		results[i] = s.runOne(ctx, step)
	}
	return results
}

// runOne runs one step unless its work already succeeded.
func (s *Session) runOne(ctx context.Context, step Step) StepResult {
	current, err := s.loop.CurrentWork(ctx, step.WorkID)
	if err == nil && current.State == agentloop.WorkSucceeded {
		return StepResult{Step: step, Outcome: agentloop.RunOutcome{
			WorkID: step.WorkID, WorkState: agentloop.WorkSucceeded,
			StopReason: agentloop.StopCompleted,
		}}
	}
	outcome, runErr := s.loop.RunWork(ctx, step.WorkID, agentloop.Budget{})
	return StepResult{Step: step, Outcome: outcome, Err: runErr}
}

// Status reports the durable state of one step without executing anything. It is what a Human reads to
// decide whether to resume, to accept, or to stop: the state and the reason come from the loop, never
// from this package's opinion.
func (s *Session) Status(ctx context.Context, workID string) (string, error) {
	work, err := s.loop.CurrentWork(ctx, workID)
	if err != nil {
		return "", fmt.Errorf("trialrun: reading work %q: %w", workID, err)
	}
	lastStop := "-"
	lastExecution := "-"
	if history, err := s.loop.ExecutionHistory(ctx, workID); err == nil && len(history) > 0 {
		last := history[len(history)-1]
		lastStop = string(last.StopReason)
		lastExecution = last.ExecutionID
	}
	reason := work.StateReason
	if reason == "" {
		reason = "-"
	}
	return fmt.Sprintf("%-28s %-14s executions=%-3d last=%s stop=%s reason=%s",
		work.WorkID, work.State, len(work.ExecutionIDs), lastExecution, lastStop, reason), nil
}

// Execute keeps the one-shot behaviour of M1 for callers that do not need resumability.
func Execute(ctx context.Context, workspaceRoot string, plan Plan, ownership *Ownership,
	tools []agentloop.Tool) ([]StepResult, error) {
	return ExecuteWith(ctx, workspaceRoot, plan, ownership, tools, Runner{})
}

// ExecuteWith runs a plan with an explicit runner configuration.
func ExecuteWith(ctx context.Context, workspaceRoot string, plan Plan, ownership *Ownership,
	tools []agentloop.Tool, runner Runner) ([]StepResult, error) {
	session, err := OpenSession(ctx, workspaceRoot, plan, ownership, tools, runner)
	if err != nil {
		return nil, err
	}
	defer func() { _ = session.Close() }()
	return session.Run(ctx), nil
}
