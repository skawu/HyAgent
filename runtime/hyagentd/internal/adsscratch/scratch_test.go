package adsscratch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func bind(t *testing.T, executionID string) Binding {
	t.Helper()
	binding, err := Bind(executionID, t.TempDir())
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	return binding
}

func writeInside(t *testing.T, binding Binding, rel, content string) string {
	t.Helper()
	path, err := binding.Path(rel)
	if err != nil {
		t.Fatalf("Path(%q): %v", rel, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func TestBindRefusesAnExecutionIDThatCouldEscape(t *testing.T) {
	for _, id := range []string{"", "..", ".", "a/b", `a\b`, "../escape", "/abs"} {
		if _, err := Bind(id, t.TempDir()); err == nil {
			t.Fatalf("execution id %q must be refused", id)
		}
	}
}

func TestPathRefusesAnythingOutsideTheBinding(t *testing.T) {
	binding := bind(t, "exec-1")
	for _, rel := range []string{"..", "../outside.txt", "/etc/passwd", "a/../../b", ""} {
		if _, err := binding.Path(rel); err == nil {
			t.Fatalf("path %q must be refused", rel)
		}
	}
	if _, err := binding.Path("logs/probe.txt"); err != nil {
		t.Fatalf("a confined path must be allowed: %v", err)
	}
}

// ADS-SC-01: writing without a binding must be impossible, not merely discouraged.
func TestWritingRequiresABoundPath(t *testing.T) {
	binding := bind(t, "exec-1")
	root := filepath.Dir(binding.ExecutionDir)
	rogue := filepath.Join(root, "rogue.txt")
	if _, err := binding.Path("../rogue.txt"); err == nil {
		t.Fatal("a path outside the binding must be refused")
	}
	if _, err := os.Stat(rogue); !os.IsNotExist(err) {
		t.Fatal("the refused path must not have created anything")
	}
}

func TestRegisterAttributesAnExistingFile(t *testing.T) {
	binding := bind(t, "exec-1")
	writeInside(t, binding, "logs/probe.txt", "probe output")
	artifact, err := binding.Register("logs/probe.txt", "diagnostic probe", "executor:local")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if artifact.State != StateActive || artifact.Digest == "" {
		t.Fatalf("the artifact must be active and digested: %+v", artifact)
	}
	if _, err := binding.Register("logs/probe.txt", "", "executor:local"); err == nil {
		t.Fatal("an artifact without a purpose must be refused")
	}
	if _, err := binding.Register("logs/missing.txt", "purpose", "executor:local"); err == nil {
		t.Fatal("registering a file that does not exist must be refused")
	}
}

func TestPostflightNeverReportsCleanWhileUnexplainedFilesRemain(t *testing.T) {
	binding := bind(t, "exec-1")
	writeInside(t, binding, "logs/probe.txt", "probe output")
	if _, err := binding.Register("logs/probe.txt", "diagnostic probe", "executor:local"); err != nil {
		t.Fatalf("Register: %v", err)
	}
	writeInside(t, binding, "logs/unregistered.txt", "nobody claimed this")
	report, err := binding.Postflight()
	if err != nil {
		t.Fatalf("Postflight: %v", err)
	}
	if report.Status != StatusUnknownOwner {
		t.Fatalf("an unexplained file must make the status UNKNOWN_OWNER, got %s", report.Status)
	}
	if len(report.Unexplained) != 1 || !strings.Contains(report.Unexplained[0], "unregistered.txt") {
		t.Fatalf("the unexplained path must be named: %+v", report.Unexplained)
	}
}

// ADS-SC-06: a retention with a reason is legitimate, but it is never CLEAN.
func TestRetentionIsReportedAndNeverClean(t *testing.T) {
	binding := bind(t, "exec-1")
	writeInside(t, binding, "evidence.txt", "keep me")
	artifact, err := binding.Register("evidence.txt", "audit trail", "executor:local")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := binding.Retain(artifact.ArtifactID, "", "when the goal closes"); err == nil {
		t.Fatal("a retention without a reason must be refused")
	}
	if err := binding.Retain(artifact.ArtifactID, "audit trail for the run", ""); err == nil {
		t.Fatal("a retention without a release condition must be refused")
	}
	if err := binding.Retain(artifact.ArtifactID, "audit trail for the run", "when the goal closes"); err != nil {
		t.Fatalf("Retain: %v", err)
	}
	report, err := binding.Postflight()
	if err != nil {
		t.Fatalf("Postflight: %v", err)
	}
	if report.Status != StatusRetainedWithReason {
		t.Fatalf("a retained artifact must report RETAINED_WITH_REASON, got %s", report.Status)
	}
	if _, err := binding.Clean(artifact.ArtifactID); err == nil {
		t.Fatal("a retained artifact must not be cleaned")
	}
}

func TestCleanRemovesOnlyNamedOwnedArtifacts(t *testing.T) {
	binding := bind(t, "exec-1")
	writeInside(t, binding, "a.txt", "a")
	writeInside(t, binding, "b.txt", "b")
	first, err := binding.Register("a.txt", "probe", "executor:local")
	if err != nil {
		t.Fatalf("Register a: %v", err)
	}
	second, err := binding.Register("b.txt", "probe", "executor:local")
	if err != nil {
		t.Fatalf("Register b: %v", err)
	}
	if err := binding.MarkInUse(second.ArtifactID, "still being read"); err != nil {
		t.Fatalf("MarkInUse: %v", err)
	}
	// Cleaning the in-use artifact must be refused, and the refusal must not remove the other one.
	if _, err := binding.Clean(second.ArtifactID); err == nil {
		t.Fatal("an in-use artifact must not be cleaned")
	}
	report, err := binding.Clean(first.ArtifactID)
	if err != nil {
		t.Fatalf("Clean: %v", err)
	}
	if report.Cleaned != 1 {
		t.Fatalf("exactly one artifact must be cleaned, got %d", report.Cleaned)
	}
	if _, err := os.Stat(filepath.Join(binding.ExecutionDir, "a.txt")); !os.IsNotExist(err) {
		t.Fatal("the cleaned artifact must be gone")
	}
	if _, err := os.Stat(filepath.Join(binding.ExecutionDir, "b.txt")); err != nil {
		t.Fatal("the in-use artifact must still exist")
	}
	if _, err := binding.Clean(first.ArtifactID); err != nil {
		t.Fatalf("cleaning an already cleaned artifact must be a no-op, got %v", err)
	}
	if _, err := binding.Clean("art.does-not-exist"); err == nil {
		t.Fatal("an unregistered artifact id must be refused")
	}
}

func TestCleanOfEverythingReportsClean(t *testing.T) {
	binding := bind(t, "exec-1")
	writeInside(t, binding, "a.txt", "a")
	artifact, err := binding.Register("a.txt", "probe", "executor:local")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	report, err := binding.Clean(artifact.ArtifactID)
	if err != nil {
		t.Fatalf("Clean: %v", err)
	}
	if report.Status != StatusClean {
		t.Fatalf("a fully explained and emptied directory must report CLEAN, got %s", report.Status)
	}
}

// ADS-SC-07/ADS-SC-10: an orphan directory is classified and left alone.
func TestRecoverOrphanedScratchClassifiesWithoutDeleting(t *testing.T) {
	workspace := t.TempDir()
	binding, err := Bind("exec-orphan", workspace)
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	// A directory with no manifest: remove the manifest to simulate an interrupted execution.
	if err := os.Remove(filepath.Join(binding.ExecutionDir, ManifestName)); err != nil && !os.IsNotExist(err) {
		t.Fatalf("remove manifest: %v", err)
	}
	writeInside(t, binding, "leftover.txt", "nobody knows")
	orphans, err := RecoverOrphanedScratch(binding.ScratchRoot)
	if err != nil {
		t.Fatalf("RecoverOrphanedScratch: %v", err)
	}
	if len(orphans) != 1 {
		t.Fatalf("expected one orphan, got %d: %+v", len(orphans), orphans)
	}
	if _, err := os.Stat(filepath.Join(binding.ExecutionDir, "leftover.txt")); err != nil {
		t.Fatal("an orphan must not be deleted by the scan")
	}
	none, err := RecoverOrphanedScratch(filepath.Join(workspace, "does-not-exist"))
	if err != nil || len(none) != 0 {
		t.Fatalf("a missing scratch root must report nothing, got %v %v", none, err)
	}
}

func TestManifestRoundTripKeepsArtifacts(t *testing.T) {
	binding := bind(t, "exec-1")
	writeInside(t, binding, "a.txt", "a")
	artifact, err := binding.Register("a.txt", "probe", "executor:local")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	manifest, err := binding.Manifest()
	if err != nil {
		t.Fatalf("Manifest: %v", err)
	}
	if len(manifest.Artifacts) != 1 || manifest.Artifacts[0].ArtifactID != artifact.ArtifactID {
		t.Fatalf("the manifest must keep the registered artifact: %+v", manifest.Artifacts)
	}
	if manifest.Binding.ExecutionDir != binding.ExecutionDir {
		t.Fatalf("the manifest binding must point at the bound directory")
	}
}
