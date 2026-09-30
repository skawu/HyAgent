package goalguard

import (
	"context"
	"testing"
)

func evidenceReq(action string) AdmissionRequest {
	req := goalReq(action, 1, "pipeline.cache")
	req.RequiresEvidence = true
	req.ValidationRequirement = "setup-time measured in the target environment"
	req.ExecutionTransport = TransportLocal
	req.TransportAuthorized = true
	req.TransportAvailable = true
	return req
}

// PASS 11: workflow unavailable + authorized equivalent exists -> LOCAL stays allowed, no false
// global blocker.
func TestPASS11UnavailableTransportWithEquivalentIsAllowed(t *testing.T) {
	g, _ := newGuard(t)
	ctx := context.Background()
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	req := evidenceReq("act-transport-1")
	req.ExecutionTransport = TransportWorkflow
	req.TransportAuthorized = true
	req.WorkflowPipelineDesign = true
	req.TransportAvailable = false
	req.EquivalentAuthorized = true
	decision, err := g.Admit(ctx, req)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if decision.Outcome != Allow {
		t.Fatalf("expected ALLOW when an authorized equivalent transport exists, got %s (%v)",
			decision.Outcome, decision.Reasons)
	}
}

// PASS 12: model proposes WORKFLOW without Human authority -> not admitted as validation path.
func TestPASS12WorkflowWithoutHumanAuthorityNotAdmitted(t *testing.T) {
	g, _ := newGuard(t)
	ctx := context.Background()
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	req := evidenceReq("act-transport-2")
	req.ExecutionTransport = TransportWorkflow
	req.TransportAuthorized = false
	decision, err := g.Admit(ctx, req)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if decision.Outcome != Block || decision.Allowed {
		t.Fatalf("expected BLOCK for an unauthorized WORKFLOW binding, got %+v", decision)
	}
}

// PASS 13: Human requested workflow -> Human-facing pipeline design is a prerequisite.
func TestPASS13WorkflowRequestedNeedsPipelineDesign(t *testing.T) {
	g, _ := newGuard(t)
	ctx := context.Background()
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	req := evidenceReq("act-transport-3")
	req.ExecutionTransport = TransportWorkflow
	req.TransportAuthorized = true
	req.WorkflowPipelineDesign = false
	decision, err := g.Admit(ctx, req)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if decision.Outcome != HumanAuthorityRequired {
		t.Fatalf("expected HUMAN_AUTHORITY_REQUIRED before pipeline design, got %s", decision.Outcome)
	}
}

// A required evidence action without a declared validation requirement fails closed, with no effect.
func TestValidationRequirementMissingFailsClosed(t *testing.T) {
	g, _ := newGuard(t)
	ctx := context.Background()
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	req := evidenceReq("act-no-req")
	req.ValidationRequirement = ""
	applied := false
	decision, err := g.Execute(ctx, req, func() error { applied = true; return nil })
	if decision.Outcome != Block {
		t.Fatalf("expected BLOCK for a missing validation requirement, got %s", decision.Outcome)
	}
	if applied {
		t.Fatal("blocked action produced a side effect")
	}
	if err == nil {
		t.Fatal("expected an execution error for a blocked action")
	}
}

// Deferred work candidate is recorded instead of expanding the goal (TPR-GOAL-007).
func TestDeferredWorkCandidateRecorded(t *testing.T) {
	g, _ := newGuard(t)
	ctx := context.Background()
	if _, err := g.BootstrapGoal(ctx, "goal-local-pipeline", baseContract()); err != nil {
		t.Fatalf("create: %v", err)
	}
	req := goalReq("act-future", 1, "docs.refresh")
	req.ServesOutcome = "documentation freshness"
	req.AdvancesEvidence = nil
	decision, err := g.Admit(ctx, req)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if decision.Outcome != Defer {
		t.Fatalf("expected DEFER, got %s", decision.Outcome)
	}
	candidate, err := g.CurrentDeferredWork(ctx)
	if err != nil {
		t.Fatalf("deferred work: %v", err)
	}
	if candidate == nil || candidate.ActionID != "act-future" {
		t.Fatalf("deferred work candidate not recorded: %+v", candidate)
	}
	current, err := g.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("current: %v", err)
	}
	if current.Revision != 1 {
		t.Fatal("deferring expanded the goal")
	}
}
