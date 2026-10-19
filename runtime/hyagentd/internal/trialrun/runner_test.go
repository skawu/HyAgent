package trialrun

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// TestRunnerRunsStepsInPlanOrder documents the one-step-at-a-time execution the accepted runtime can
// actually keep: a parallel second admission was measured to fail with SQLITE_BUSY on one workspace, so the
// runner refuses to advertise a concurrency it cannot hold.
func TestRunnerRunsStepsInPlanOrder(t *testing.T) {
	root := t.TempDir()
	plan := trialPlan()
	results, err := Execute(context.Background(), root, plan, trialOwnership(humanEvidence(t)), toolsOn(t, root))
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(results) != len(plan.Steps) {
		t.Fatalf("expected one result per step, got %d", len(results))
	}
	for i, result := range results {
		if result.Step.WorkID != plan.Steps[i].WorkID {
			t.Fatalf("result %d is for %q, expected %q: the order was not preserved", i, result.Step.WorkID, plan.Steps[i].WorkID)
		}
		if !result.Completed() {
			t.Fatalf("step %q did not complete: %+v", result.Step.WorkID, result.Outcome)
		}
	}
}

func TestRunnerResumesWithoutReRunningASucceededMutation(t *testing.T) {
	root := t.TempDir()
	plan := trialPlan()
	ownership := trialOwnership(humanEvidence(t))

	session, err := OpenSession(context.Background(), root, plan, ownership, toolsOn(t, root), Runner{})
	if err != nil {
		t.Fatalf("OpenSession: %v", err)
	}
	first := session.Run(context.Background())
	for _, result := range first {
		if !result.Completed() {
			t.Fatalf("step %q did not complete on the first run: %+v", result.Step.WorkID, result.Outcome)
		}
	}
	historyBefore, err := session.loop.ExecutionHistory(context.Background(), "w.write")
	if err != nil {
		t.Fatalf("execution history: %v", err)
	}
	if err := session.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	resumed, err := OpenSession(context.Background(), root, plan, ownership, toolsOn(t, root), Runner{})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	second := resumed.Run(context.Background())
	for _, result := range second {
		if !result.Completed() {
			t.Fatalf("step %q did not report completed after resume: %+v", result.Step.WorkID, result.Outcome)
		}
	}
	historyAfter, err := resumed.loop.ExecutionHistory(context.Background(), "w.write")
	if err != nil {
		t.Fatalf("execution history after resume: %v", err)
	}
	if err := resumed.Close(); err != nil {
		t.Fatalf("close resumed: %v", err)
	}
	if len(historyAfter) != len(historyBefore) {
		t.Fatalf("a resumed run re-executed a succeeded mutation: %d executions before, %d after",
			len(historyBefore), len(historyAfter))
	}
	content, err := os.ReadFile(filepath.Join(root, "output.txt"))
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(content) != "after" {
		t.Fatalf("the workspace content changed across the resume: %q", string(content))
	}
}

func TestRunnerStopsBeforeTheNextStepWhenTheContextEnds(t *testing.T) {
	root := t.TempDir()
	plan := trialPlan()
	ctx, cancel := context.WithCancel(context.Background())
	session, err := OpenSession(ctx, root, plan, trialOwnership(humanEvidence(t)), toolsOn(t, root), Runner{})
	if err != nil {
		t.Fatalf("OpenSession: %v", err)
	}
	defer func() { _ = session.Close() }()
	// Cancel before anything runs: no step may claim success, and the mutation must not land.
	cancel()
	results := session.Run(ctx)
	for _, result := range results {
		if result.Completed() {
			t.Fatalf("step %q completed after cancellation: %+v", result.Step.WorkID, result.Outcome)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "output.txt")); !os.IsNotExist(err) {
		t.Fatal("a cancelled run must not have written the file")
	}
}

func TestRunnerRejectsAPlanBeforeOpeningAnything(t *testing.T) {
	if _, err := OpenSession(context.Background(), t.TempDir(), Plan{}, nil, toolsOn(t, t.TempDir()), Runner{}); err == nil {
		t.Fatal("an invalid plan must be refused before the loop opens")
	}
}
