package trialrun

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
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

// TestConcurrentAdmissionIsNotAGuarantee records what was actually measured under concurrency, and it
// found something more important than a lock: a nil error from RunWork is NOT a completion signal.
//
// Both concurrent admissions returned a nil error while the declared mutation never landed. The only
// trustworthy signal is the RunOutcome itself (WorkState / StopReason), which is what the runner and the
// CLI read. Combined with the earlier measurement of SQLITE_BUSY once an in-transaction tool outlasted the
// store's 5 s busy timeout, concurrent admission is a timing-dependent, error-silent path — which is why
// the runner serialises and never relies on it.
func TestConcurrentAdmissionIsNotAGuarantee(t *testing.T) {
	root := t.TempDir()
	plan := trialPlan()
	session, err := OpenSession(context.Background(), root, plan, trialOwnership(humanEvidence(t)), toolsOn(t, root), Runner{})
	if err != nil {
		t.Fatalf("OpenSession: %v", err)
	}
	defer func() { _ = session.Close() }()

	start := make(chan struct{})
	type observed struct {
		outcome agentloop.RunOutcome
		err     error
	}
	observedResults := make(chan observed, 2)
	for _, step := range plan.Steps {
		go func(workID string) {
			<-start
			outcome, runErr := session.loop.RunWork(context.Background(), workID, agentloop.Budget{})
			observedResults <- observed{outcome: outcome, err: runErr}
		}(step.WorkID)
	}
	close(start)
	results := []observed{<-observedResults, <-observedResults}
	for _, result := range results {
		t.Logf("concurrent admission: work=%s state=%s stop=%s err=%v",
			result.outcome.WorkID, result.outcome.WorkState, result.outcome.StopReason, result.err)
	}

	// The durable state must stay consistent: no work may record two executions.
	for _, workID := range []string{"w.write", "w.read"} {
		history, err := session.loop.ExecutionHistory(context.Background(), workID)
		if err != nil {
			t.Fatalf("execution history for %s: %v", workID, err)
		}
		if len(history) > 1 {
			t.Fatalf("work %s recorded %d executions under concurrency: the loop must not double-execute",
				workID, len(history))
		}
	}
	content, readErr := os.ReadFile(filepath.Join(root, "output.txt"))
	if readErr == nil && string(content) != "after" {
		t.Fatalf("the concurrent attempt left unexpected content: %q", string(content))
	}
	// The finding this test exists to pin: a nil error must never be read as completion.
	claimedSuccess := 0
	for _, result := range results {
		if result.err == nil && result.outcome.StopReason == agentloop.StopCompleted {
			claimedSuccess++
		}
	}
	if claimedSuccess == 2 && readErr != nil {
		t.Fatal("both admissions claimed completion while the mutation is missing: under concurrency the " +
			"error return is not a completion signal, and only the outcome is")
	}
}

// TestConcurrentRunsOnOneSessionAreSerialised proves the runner cannot be tricked into the situation
// above: two Run calls on one session execute one after the other, so both complete and the mutation
// happens exactly once.
func TestConcurrentRunsOnOneSessionAreSerialised(t *testing.T) {
	root := t.TempDir()
	plan := trialPlan()
	session, err := OpenSession(context.Background(), root, plan, trialOwnership(humanEvidence(t)), toolsOn(t, root), Runner{})
	if err != nil {
		t.Fatalf("OpenSession: %v", err)
	}
	defer func() { _ = session.Close() }()

	done := make(chan []StepResult, 2)
	for i := 0; i < 2; i++ {
		go func() { done <- session.Run(context.Background()) }()
	}
	for i := 0; i < 2; i++ {
		results := <-done
		for _, result := range results {
			if !result.Completed() {
				t.Fatalf("a serialised run must still complete every step: %+v", result.Outcome)
			}
		}
	}
	history, err := session.loop.ExecutionHistory(context.Background(), "w.write")
	if err != nil {
		t.Fatalf("execution history: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("two concurrent runs must not execute the mutation twice: %d executions", len(history))
	}
}
