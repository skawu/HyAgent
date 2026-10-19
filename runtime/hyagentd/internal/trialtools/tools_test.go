package trialtools

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
)

func newSet(t *testing.T, allow ...string) *Set {
	t.Helper()
	set, err := New(Options{Root: t.TempDir(), Allowlist: allow})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return set
}

func toolOf(t *testing.T, set *Set, id string) agentloop.Tool {
	t.Helper()
	for _, tool := range set.Tools() {
		if tool.Spec().ToolID == id {
			return tool
		}
	}
	t.Fatalf("tool %s is not declared", id)
	return nil
}

func mustWrite(t *testing.T, root, name, content string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func TestNewRequiresAUsableWorkspaceRoot(t *testing.T) {
	if _, err := New(Options{}); err == nil {
		t.Fatal("an empty root must be refused")
	}
	if _, err := New(Options{Root: filepath.Join(t.TempDir(), "missing")}); err == nil {
		t.Fatal("a non-existent root must be refused")
	}
}

func TestRegistryRejectsTheDeclaredSpecsOnlyWhenAmbiguous(t *testing.T) {
	set := newSet(t)
	registry, err := agentloop.NewToolRegistry(set.Tools()...)
	if err != nil {
		t.Fatalf("declared trial tools must register: %v", err)
	}
	for _, id := range []string{ToolReadFile, ToolWriteFile, ToolRunCommand} {
		if !registry.Declares(id) {
			t.Fatalf("tool %s was not registered", id)
		}
	}
}

func TestReadFileInsideTheWorkspace(t *testing.T) {
	set := newSet(t)
	path := mustWrite(t, set.root, "notes.txt", "hello trial")
	outcome := toolOf(t, set, ToolReadFile).Invoke(context.Background(), agentloop.ToolRequest{
		Args: map[string]string{"path": "notes.txt"},
	})
	if outcome.Resolution != agentloop.ResolutionResolved || !outcome.Started {
		t.Fatalf("read did not resolve and start: %+v", outcome)
	}
	if outcome.ExitStatus != 0 || !outcome.AssertionSatisfied {
		t.Fatalf("read did not satisfy its assertion: %+v", outcome)
	}
	if outcome.SideEffect != agentloop.SideEffectNotStarted {
		t.Fatalf("a read must attest no side effect: %+v", outcome)
	}
	if outcome.Stdout != "hello trial" {
		t.Fatalf("unexpected content: %q", outcome.Stdout)
	}
	if outcome.Err != nil {
		t.Fatalf("unexpected error: %v", outcome.Err)
	}
	_ = path
}

func TestReadFileRefusesEscapesBeforeAnythingStarts(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(filepath.Dir(root), "outside-secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
		t.Fatalf("prepare outside file: %v", err)
	}
	defer func() { _ = os.Remove(outside) }()

	set, err := New(Options{Root: root})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	cases := map[string]string{
		"relative escape": "../outside-secret.txt",
		"absolute escape": outside,
		"empty path":      "",
	}
	for name, requested := range cases {
		outcome := toolOf(t, set, ToolReadFile).Invoke(context.Background(), agentloop.ToolRequest{
			Args: map[string]string{"path": requested},
		})
		if outcome.Started || outcome.SideEffect != agentloop.SideEffectNotStarted {
			t.Fatalf("%s: a refused path must attest that nothing started: %+v", name, outcome)
		}
		if outcome.Resolution != agentloop.ResolutionNotAttempted {
			t.Fatalf("%s: a refusal must not claim a resolution: %+v", name, outcome)
		}
		if outcome.Err == nil {
			t.Fatalf("%s: a refusal must carry the reason", name)
		}
	}
}

func TestWriteFileInsideTheWorkspaceIsVerified(t *testing.T) {
	set := newSet(t)
	outcome := toolOf(t, set, ToolWriteFile).Invoke(context.Background(), agentloop.ToolRequest{
		Args: map[string]string{"path": "result.txt", "content": "written by the trial tool"},
	})
	if outcome.ExitStatus != 0 || !outcome.AssertionSatisfied {
		t.Fatalf("write did not satisfy its assertion: %+v", outcome)
	}
	if outcome.SideEffect != agentloop.SideEffectApplied {
		t.Fatalf("a verified write must attest APPLIED: %+v", outcome)
	}
	content, err := os.ReadFile(filepath.Join(set.root, "result.txt"))
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(content) != "written by the trial tool" {
		t.Fatalf("unexpected content: %q", string(content))
	}
}

func TestWriteFileRefusesToCreateMissingDirectories(t *testing.T) {
	set := newSet(t)
	outcome := toolOf(t, set, ToolWriteFile).Invoke(context.Background(), agentloop.ToolRequest{
		Args: map[string]string{"path": "sub/result.txt", "content": "x"},
	})
	if outcome.Started || outcome.Err == nil {
		t.Fatalf("writing into a missing directory must be refused before start: %+v", outcome)
	}
	if _, err := os.Stat(filepath.Join(set.root, "sub")); !os.IsNotExist(err) {
		t.Fatal("a refused write must not create directories")
	}
}

func TestWriteFileRefusesEscapesAndOversizedContent(t *testing.T) {
	root := t.TempDir()
	set, err := New(Options{Root: root, MaxWriteBytes: 8})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	escape := toolOf(t, set, ToolWriteFile).Invoke(context.Background(), agentloop.ToolRequest{
		Args: map[string]string{"path": "../escape.txt", "content": "x"},
	})
	if escape.Started || escape.SideEffect != agentloop.SideEffectNotStarted || escape.Err == nil {
		t.Fatalf("an escaping write must be refused before start: %+v", escape)
	}
	oversized := toolOf(t, set, ToolWriteFile).Invoke(context.Background(), agentloop.ToolRequest{
		Args: map[string]string{"path": "big.txt", "content": "0123456789"},
	})
	if oversized.Started || oversized.Err == nil {
		t.Fatalf("oversized content must be refused before start: %+v", oversized)
	}
	if _, err := os.Stat(filepath.Join(root, "big.txt")); !os.IsNotExist(err) {
		t.Fatal("a refused write must not create a file")
	}
}

func TestRunCommandRunsAnAllowListedExecutable(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	// The allow-list accepts a resolved path as well as a PATH name; the runner resolves either.
	set := newSet(t, self)
	outcome := toolOf(t, set, ToolRunCommand).Invoke(context.Background(), agentloop.ToolRequest{
		Args: map[string]string{
			"executable": self,
			"args":       "-test.run TestNothingMatchesThisName",
			"assert":     "exit status zero",
		},
	})
	if outcome.Resolution != agentloop.ResolutionResolved || !outcome.Started {
		t.Fatalf("command did not resolve and start: %+v", outcome)
	}
	if outcome.ExitStatus != 0 || !outcome.AssertionSatisfied {
		t.Fatalf("command did not satisfy its assertion: %+v", outcome)
	}
	if outcome.SideEffect != agentloop.SideEffectApplied {
		t.Fatalf("a passing command must attest APPLIED: %+v", outcome)
	}
}

func TestRunCommandRefusesANonAllowListedExecutableWithoutResolvingIt(t *testing.T) {
	set := newSet(t) // empty allow-list denies everything
	outcome := toolOf(t, set, ToolRunCommand).Invoke(context.Background(), agentloop.ToolRequest{
		Args: map[string]string{"executable": "go", "args": "version"},
	})
	if outcome.Started || outcome.SideEffect != agentloop.SideEffectNotStarted {
		t.Fatalf("a policy refusal must attest that nothing started: %+v", outcome)
	}
	if outcome.Resolution != agentloop.ResolutionNotAttempted {
		t.Fatalf("a policy refusal is not TOOL_NOT_FOUND and must not claim a resolution: %+v", outcome)
	}
	if outcome.Err == nil {
		t.Fatal("a refusal must carry the reason")
	}
}

func TestRunCommandDistinguishesAMissingBinaryFromARefusal(t *testing.T) {
	set := newSet(t, "definitely-not-a-real-binary-9137")
	outcome := toolOf(t, set, ToolRunCommand).Invoke(context.Background(), agentloop.ToolRequest{
		Args: map[string]string{"executable": "definitely-not-a-real-binary-9137"},
	})
	if outcome.Resolution != agentloop.ResolutionNotFound {
		t.Fatalf("an absent binary must be TOOL_NOT_FOUND, got %+v", outcome)
	}
	if outcome.Started {
		t.Fatal("an absent binary must not be reported as started")
	}
}

func TestRunCommandRefusesAWorkingDirectoryOutsideTheWorkspace(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	set := newSet(t, self)
	outside := t.TempDir()
	outcome := toolOf(t, set, ToolRunCommand).Invoke(context.Background(), agentloop.ToolRequest{
		Args: map[string]string{
			"executable": self,
			"args":       "-test.run TestNothingMatchesThisName",
			"dir":        outside,
		},
	})
	if outcome.Started || outcome.Err == nil {
		t.Fatalf("an outside working directory must be refused: %+v", outcome)
	}
}

func TestExcerptBoundsAToolPayload(t *testing.T) {
	if got := len(excerpt(strings.Repeat("y", boundedExcerptBytes*2))); got > boundedExcerptBytes+64 {
		t.Fatalf("excerpt must stay bounded, got %d bytes", got)
	}
	if !strings.Contains(excerpt(strings.Repeat("y", boundedExcerptBytes*2)), "[truncated]") {
		t.Fatal("a truncated excerpt must say so")
	}
	if got := excerpt("short"); got != "short" {
		t.Fatalf("a short payload must pass through unchanged, got %q", got)
	}
}

func TestRunCommandOutputStaysBoundedOnARealRun(t *testing.T) {
	if _, err := exec.LookPath("cmd"); err != nil {
		t.Skip("cmd is unavailable on this host")
	}
	set := newSet(t, "cmd")
	outcome := toolOf(t, set, ToolRunCommand).Invoke(context.Background(), agentloop.ToolRequest{
		Args: map[string]string{
			"executable": "cmd",
			"args":       "/c echo bounded",
			"assert":     "exit status zero",
		},
	})
	if len(outcome.Stdout) > boundedExcerptBytes {
		t.Fatalf("stdout must stay bounded, got %d bytes", len(outcome.Stdout))
	}
	if !strings.Contains(outcome.Stdout, "bounded") {
		t.Fatalf("unexpected stdout: %q", outcome.Stdout)
	}
}
