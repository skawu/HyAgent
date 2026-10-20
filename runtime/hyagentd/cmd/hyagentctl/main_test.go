package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/trialrun"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/trialtools"
)

const (
	testGoalID   = "goal.run-scratch"
	testClass    = "work.trial"
	testEvid     = "ev.trial"
	testResource = "res.workspace"
	testEvidence = "HRE-20261019-001-human-p0a-08-perf-budget-and-local-owner-actions.md"
)

func testContract() goalguard.GoalContract {
	return goalguard.GoalContract{
		Why:              "exercise run --scratch end to end",
		StateChange:      "a confirmed plan is executed",
		ExpectedOutcome:  "one real goal runs to completion",
		Scope:            []string{testClass},
		RequiredEvidence: []string{testEvid},
	}
}

func testPlan() trialrun.Plan {
	return trialrun.Plan{GoalID: testGoalID, Contract: testContract(), Steps: []trialrun.Step{
		{
			WorkID: "w.write", Title: "write the trial result", ToolID: trialtools.ToolWriteFile,
			ActionID: "act.write", ActionClass: testClass, MutatesWorkspace: true,
			TargetResourceID: testResource, ProducesEvidence: testEvid,
			Args: map[string]string{"path": "output.txt", "content": "after"},
		},
		{
			WorkID: "w.read", Title: "read the trial result back", ToolID: trialtools.ToolReadFile,
			ActionID: "act.read", ActionClass: testClass,
			TargetResourceID: testResource, ProducesEvidence: testEvid,
			Args: map[string]string{"path": "output.txt"},
		},
	}}
}

func testOwnership(t *testing.T, ws string) string {
	t.Helper()
	locator := filepath.Join(ws, testEvidence)
	if err := os.WriteFile(locator, []byte("# Human decision evidence\n"), 0o600); err != nil {
		t.Fatalf("write evidence locator: %v", err)
	}
	ownership := trialrun.Ownership{
		ResourceID:       testResource,
		ResourceKind:     "workspace",
		DisplayName:      "trial workspace",
		EvidenceID:       "ev.ownership.workspace",
		HumanEvidenceID:  "HRE-20261019-001",
		HumanEvidenceRef: locator,
		Basis:            "the Human owns the data and the authority of this workspace",
		Party:            responsibility.PartyUser,
		PartyRef:         "human:local-owner",
	}
	return mustWriteJSON(t, ws, "ownership.json", ownership)
}

func mustWriteJSON(t *testing.T, dir, name string, v any) string {
	t.Helper()
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("marshal %s: %v", name, err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	old := os.Stdout
	os.Stdout = w
	runErr := fn()
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	return string(out), runErr
}

func TestRunWithScratchBindsAndReportsPostflight(t *testing.T) {
	ws := t.TempDir()
	planPath := mustWriteJSON(t, ws, "plan.json", testPlan())
	ownPath := testOwnership(t, ws)
	const execID = "exec-run-scratch"

	out, err := captureStdout(t, func() error {
		return cmdRun(context.Background(), []string{
			"--workspace", ws, "--plan", planPath, "--ownership", ownPath, "--scratch", execID,
		})
	})
	if err != nil {
		t.Fatalf("cmdRun returned an error: %v\noutput:\n%s", err, out)
	}

	// The binding directory must exist and hold a manifest plus the registered run record.
	bindingDir := filepath.Join(ws, ".ads", "scratch", execID)
	if info, err := os.Stat(bindingDir); err != nil || !info.IsDir() {
		t.Fatalf("the scratch binding directory was not created: %v", err)
	}
	if _, err := os.Stat(filepath.Join(bindingDir, "scratch-manifest.json")); err != nil {
		t.Fatalf("the manifest was not written: %v", err)
	}
	if _, err := os.Stat(filepath.Join(bindingDir, "run-record.json")); err != nil {
		t.Fatalf("the run record was not written: %v", err)
	}

	// Postflight must report an attributable (owned) execution, the most conservative of which is
	// REUSABLE_CANDIDATE for a present, owned, not-retained artifact.
	if !strings.Contains(out, "scratch "+execID) {
		t.Fatalf("postflight header missing from output:\n%s", out)
	}
	if !strings.Contains(out, "REUSABLE_CANDIDATE") {
		t.Fatalf("postflight should report REUSABLE_CANDIDATE for a registered run record, got:\n%s", out)
	}
	if !strings.Contains(out, "all 2 steps completed") {
		t.Fatalf("the plan steps should still complete as before:\n%s", out)
	}
}

func TestRunWithoutScratchLeavesNoBinding(t *testing.T) {
	ws := t.TempDir()
	planPath := mustWriteJSON(t, ws, "plan.json", testPlan())
	ownPath := testOwnership(t, ws)

	out, err := captureStdout(t, func() error {
		return cmdRun(context.Background(), []string{
			"--workspace", ws, "--plan", planPath, "--ownership", ownPath,
		})
	})
	if err != nil {
		t.Fatalf("cmdRun returned an error: %v\noutput:\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(ws, ".ads")); err == nil {
		t.Fatalf("without --scratch, no .ads scratch root should be created")
	}
	if strings.Contains(out, "scratch ") {
		t.Fatalf("without --scratch, no scratch postflight should be printed:\n%s", out)
	}
	if !strings.Contains(out, "all 2 steps completed") {
		t.Fatalf("the plan steps should complete unchanged:\n%s", out)
	}
}
