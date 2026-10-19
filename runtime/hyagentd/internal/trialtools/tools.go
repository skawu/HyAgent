// Package trialtools provides the first REAL tool set of the MVS-Trial vertical slice.
//
// Everything the loop can invoke today was either a test double or a fixed CommandTool. This package adds
// the three capabilities the first trial goal actually needs — read a workspace file, write a workspace
// file, and run a bounded local command — under explicit boundaries:
//
//   - every path is confined to the configured workspace root; an escape is refused before anything is
//     touched, and the refusal attests that nothing was started;
//   - reads and writes are size-bounded;
//   - only allow-listed executables may run; a missing allow-list entry is a policy refusal, which is
//     deliberately distinguishable from TOOL_NOT_FOUND (resolved but absent binary);
//   - no tool ever reports PASS on its own: resolution, start, exit status and a named semantic
//     assertion must all hold, per AGENTS.md "Validation command result truthfulness".
//
// These tools declare their capability and their responsibility questions; they never decide
// authorization. Admission stays with Goal Guard, and resource ownership stays with #93.
package trialtools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

const (
	// ToolReadFile reads one bounded file inside the workspace.
	ToolReadFile = "trial.fs.read"
	// ToolWriteFile writes one bounded file inside the workspace.
	ToolWriteFile = "trial.fs.write"
	// ToolRunCommand runs one allow-listed executable inside the workspace.
	ToolRunCommand = "trial.cmd.run"

	// boundedExcerptBytes caps the stream excerpt a tool returns. The loop keeps digests plus a bounded
	// excerpt; a tool must not turn one invocation into an unbounded payload.
	boundedExcerptBytes = 8 * 1024

	defaultMaxReadBytes  = 1 << 20
	defaultMaxWriteBytes = 1 << 20
)

// Options configures one trial tool set. The zero value is not usable: Root is required.
type Options struct {
	// Root is the workspace root every path is confined to. It must exist.
	Root string
	// Allowlist lists the executables cmd.run may resolve. An empty list denies every command, which is
	// the fail-closed default.
	Allowlist []string
	// MaxReadBytes / MaxWriteBytes bound one file operation. Zero selects the defaults.
	MaxReadBytes  int
	MaxWriteBytes int
}

// Set is one configured tool set. It is immutable after construction, so concurrent invocations are safe.
type Set struct {
	root          string
	allowlist     map[string]bool
	maxReadBytes  int
	maxWriteBytes int
}

// New validates the options and returns the tool set.
func New(o Options) (*Set, error) {
	if strings.TrimSpace(o.Root) == "" {
		return nil, errors.New("trialtools: workspace root is required")
	}
	abs, err := filepath.Abs(o.Root)
	if err != nil {
		return nil, fmt.Errorf("trialtools: resolving workspace root: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("trialtools: workspace root is not usable: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("trialtools: workspace root %s is not a directory", abs)
	}
	allow := map[string]bool{}
	for _, name := range o.Allowlist {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			continue
		}
		allow[strings.ToLower(trimmed)] = true
	}
	readLimit := o.MaxReadBytes
	if readLimit <= 0 {
		readLimit = defaultMaxReadBytes
	}
	writeLimit := o.MaxWriteBytes
	if writeLimit <= 0 {
		writeLimit = defaultMaxWriteBytes
	}
	return &Set{root: abs, allowlist: allow, maxReadBytes: readLimit, maxWriteBytes: writeLimit}, nil
}

// Tools returns the declared tools in stable order, ready for agentloop.NewToolRegistry.
func (s *Set) Tools() []agentloop.Tool {
	return []agentloop.Tool{readTool{s}, writeTool{s}, runTool{s}}
}

// --- shared helpers -----------------------------------------------------------------------------------

// refused builds an outcome for an action that was never attempted. It is the only way this package
// reports a boundary violation: nothing was resolved, nothing was started, and the error is preserved so
// the loop classifies it instead of guessing.
func refused(assertion, summary string, err error) agentloop.ToolOutcome {
	return agentloop.ToolOutcome{
		Resolution: agentloop.ResolutionNotAttempted,
		Started:    false,
		ExitStatus: -1,
		Transport:  "local",
		Assertion:  assertion,
		SideEffect: agentloop.SideEffectNotStarted,
		Err:        err,
		Summary:    summary,
	}
}

// resolvePath maps a requested path onto an absolute path inside the workspace root. It refuses absolute
// paths outside the root and ".." escapes lexically, then verifies that the deepest existing ancestor does
// not resolve outside the root through a link.
func (s *Set) resolvePath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", errors.New("path is empty")
	}
	clean := filepath.Clean(raw)
	abs := clean
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(s.root, abs)
	}
	if !withinRoot(s.root, abs) {
		return "", fmt.Errorf("path %q escapes the workspace root", raw)
	}
	existing := abs
	for {
		if _, err := os.Lstat(existing); err == nil {
			break
		}
		parent := filepath.Dir(existing)
		if parent == existing {
			break
		}
		if !withinRoot(s.root, parent) {
			return "", fmt.Errorf("path %q escapes the workspace root", raw)
		}
		existing = parent
	}
	if resolved, err := filepath.EvalSymlinks(existing); err == nil && !withinRoot(s.root, resolved) {
		return "", fmt.Errorf("path %q resolves outside the workspace root via a link", raw)
	}
	return abs, nil
}

func withinRoot(root, path string) bool {
	if strings.EqualFold(path, root) {
		return true
	}
	rootPrefix := strings.ToLower(root) + string(filepath.Separator)
	if !strings.HasPrefix(strings.ToLower(path), rootPrefix) {
		return false
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func excerpt(text string) string {
	if len(text) <= boundedExcerptBytes {
		return text
	}
	return text[:boundedExcerptBytes] + "\n...[truncated]"
}

// responsibilityChecks states the responsibility questions the loop must answer before a workspace
// mutation. It never infers ownership: an UNKNOWN answer refuses the action.
func responsibilityChecks() []agentloop.ResponsibilityCheck {
	return []agentloop.ResponsibilityCheck{
		{Dimension: responsibility.DimensionData, RequiredParty: responsibility.PartyUser},
		{Dimension: responsibility.DimensionAuthority, RequiredParty: responsibility.PartyUser},
	}
}

// producedEvidence reports the evidence identities this invocation produced. The identity is named by the
// caller (the confirmed plan), never invented by the tool: a tool attests that it produced the artifact,
// it does not get to decide what the artifact proves.
func producedEvidence(req agentloop.ToolRequest) []string {
	if id := strings.TrimSpace(req.Args["evidence_id"]); id != "" {
		return []string{id}
	}
	return nil
}

// --- fs.read ------------------------------------------------------------------------------------------

type readTool struct{ set *Set }

func (readTool) Spec() agentloop.ToolSpec {
	return agentloop.ToolSpec{
		ToolID:               ToolReadFile,
		Capability:           agentloop.CapabilityReadOnly,
		RequiresResource:     true,
		ResponsibilityChecks: responsibilityChecks(),
		Summary:              "read one bounded file inside the workspace",
	}
}

func (t readTool) Invoke(ctx context.Context, req agentloop.ToolRequest) agentloop.ToolOutcome {
	assertion := "file read inside the workspace"
	path, err := t.set.resolvePath(req.Args["path"])
	if err != nil {
		return refused(assertion, "refused: path outside the workspace", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return refused(assertion, "refused: file could not be stated", err)
	}
	if !info.Mode().IsRegular() {
		return refused(assertion, "refused: target is not a regular file", fmt.Errorf("%s is not a regular file", path))
	}
	if info.Size() > int64(t.set.maxReadBytes) {
		return refused(assertion, "refused: file exceeds the read bound",
			fmt.Errorf("%s is %d bytes, limit %d", path, info.Size(), t.set.maxReadBytes))
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return refused(assertion, "refused: read failed", err)
	}
	select {
	case <-ctx.Done():
		return refused(assertion, "refused: context ended before the read completed", ctx.Err())
	default:
	}
	return agentloop.ToolOutcome{
		Resolution:         agentloop.ResolutionResolved,
		Started:            true,
		ResolvedExecutable: path,
		Transport:          "local",
		ExitStatus:         0,
		Stdout:             string(content),
		Assertion:          assertion,
		// The assertion is semantic, not "the call returned": the bytes read must match the stated size.
		AssertionSatisfied: int64(len(content)) == info.Size(),
		SideEffect:         agentloop.SideEffectNotStarted,
		ProducedEvidence:   producedEvidence(req),
		Summary:            fmt.Sprintf("read %d bytes from %s", len(content), path),
	}
}

// --- fs.write -----------------------------------------------------------------------------------------

type writeTool struct{ set *Set }

func (writeTool) Spec() agentloop.ToolSpec {
	return agentloop.ToolSpec{
		ToolID:               ToolWriteFile,
		Capability:           agentloop.CapabilityMutation,
		MutationKind:         "workspace_file_write",
		RequiresResource:     true,
		ResponsibilityChecks: responsibilityChecks(),
		Summary:              "write one bounded file inside the workspace",
	}
}

func (t writeTool) Invoke(ctx context.Context, req agentloop.ToolRequest) agentloop.ToolOutcome {
	assertion := "bounded bytes written and read back"
	content := req.Args["content"]
	if len(content) > t.set.maxWriteBytes {
		return refused(assertion, "refused: content exceeds the write bound",
			fmt.Errorf("content is %d bytes, limit %d", len(content), t.set.maxWriteBytes))
	}
	path, err := t.set.resolvePath(req.Args["path"])
	if err != nil {
		return refused(assertion, "refused: path outside the workspace", err)
	}
	if err := ctx.Err(); err != nil {
		return refused(assertion, "refused: context ended before any write", err)
	}
	// The parent must already exist. Creating missing directories is a broader mutation than "write one
	// file", so this tool refuses it provably before touching anything.
	parent := filepath.Dir(path)
	parentInfo, statErr := os.Stat(parent)
	if statErr != nil || !parentInfo.IsDir() {
		return refused(assertion, "refused: the parent directory does not exist", statErr)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return agentloop.ToolOutcome{
			Resolution: agentloop.ResolutionResolved,
			Started:    true,
			ExitStatus: -1,
			Transport:  "local",
			Assertion:  assertion,
			// A started write that failed may have changed the file partially: never claim "nothing happened".
			SideEffect: agentloop.SideEffectUnknown,
			Err:        err,
			Summary:    "write failed after start",
		}
	}
	written, err := os.ReadFile(path)
	if err != nil {
		return agentloop.ToolOutcome{
			Resolution: agentloop.ResolutionResolved,
			Started:    true,
			ExitStatus: 0,
			Transport:  "local",
			Assertion:  assertion,
			SideEffect: agentloop.SideEffectUnknown,
			Err:        fmt.Errorf("verification read failed: %w", err),
			Summary:    "write reported success but could not be verified",
		}
	}
	satisfied := string(written) == content
	return agentloop.ToolOutcome{
		Resolution:         agentloop.ResolutionResolved,
		Started:            true,
		ResolvedExecutable: path,
		Transport:          "local",
		ExitStatus:         0,
		Stdout:             fmt.Sprintf("wrote %d bytes to %s", len(written), path),
		Assertion:          assertion,
		AssertionSatisfied: satisfied,
		SideEffect:         agentloop.SideEffectApplied,
		ProducedEvidence:   producedEvidence(req),
		Summary:            fmt.Sprintf("wrote %d bytes to %s", len(written), path),
	}
}

// --- cmd.run ------------------------------------------------------------------------------------------

type runTool struct{ set *Set }

func (runTool) Spec() agentloop.ToolSpec {
	return agentloop.ToolSpec{
		ToolID:               ToolRunCommand,
		Capability:           agentloop.CapabilityMutation,
		MutationKind:         "bounded_workspace_command",
		RequiresResource:     true,
		ResponsibilityChecks: responsibilityChecks(),
		Summary:              "run one allow-listed executable inside the workspace",
	}
}

func (t runTool) Invoke(ctx context.Context, req agentloop.ToolRequest) agentloop.ToolOutcome {
	executable := strings.TrimSpace(req.Args["executable"])
	assertion := strings.TrimSpace(req.Args["assert"])
	if assertion == "" {
		assertion = "exit status zero"
	}
	if executable == "" {
		return refused(assertion, "refused: no executable was requested", errors.New("executable is empty"))
	}
	if !t.set.allowlist[strings.ToLower(executable)] {
		// A policy refusal, deliberately not TOOL_NOT_FOUND: nothing was resolved, so no claim is made
		// about whether the binary exists.
		return refused(assertion, "refused: executable is not allow-listed",
			fmt.Errorf("%s is not in the allow-list", executable))
	}
	dir := strings.TrimSpace(req.Args["dir"])
	workingDir := t.set.root
	if dir != "" {
		resolved, err := t.set.resolvePath(dir)
		if err != nil {
			return refused(assertion, "refused: working directory outside the workspace", err)
		}
		workingDir = resolved
	}
	args := splitArgs(req.Args["args"])
	result := agentloop.OSProcessRunner{}.Run(ctx, executable, args, workingDir)
	if result.Resolution == agentloop.ResolutionNotFound {
		// resolved-but-absent binary: TOOL_NOT_FOUND, never COMMAND_FAILED and never PASS.
		return agentloop.ToolOutcome{
			Resolution: result.Resolution,
			Started:    false,
			ExitStatus: -1,
			Transport:  "local",
			Assertion:  assertion,
			SideEffect: agentloop.SideEffectNotStarted,
			Err:        result.Err,
			Summary:    "could not resolve " + executable,
		}
	}
	if !result.Started {
		return agentloop.ToolOutcome{
			Resolution: result.Resolution,
			Started:    false,
			ExitStatus: -1,
			Transport:  "local",
			Assertion:  assertion,
			SideEffect: agentloop.SideEffectNotStarted,
			Err:        result.Err,
			Summary:    "failed to start " + result.Executable,
		}
	}
	satisfied := result.Err == nil && result.ExitStatus == 0
	sideEffect := agentloop.SideEffectUnknown
	if satisfied {
		sideEffect = agentloop.SideEffectApplied
	}
	return agentloop.ToolOutcome{
		Resolution:         result.Resolution,
		Started:            true,
		ResolvedExecutable: result.Executable,
		Transport:          "local",
		ExitStatus:         result.ExitStatus,
		Stdout:             excerpt(result.Stdout),
		Stderr:             excerpt(result.Stderr),
		Assertion:          assertion,
		AssertionSatisfied: satisfied,
		SideEffect:         sideEffect,
		ProducedEvidence:   producedEvidence(req),
		Err:                result.Err,
		Summary:            fmt.Sprintf("ran %s %s (exit %d)", result.Executable, strings.Join(args, " "), result.ExitStatus),
	}
}

// splitArgs splits a space-separated argument list. Arguments containing spaces need a richer protocol
// later; the trial protocol documents this limitation instead of inventing quoting rules that could
// smuggle shell metacharacters.
func splitArgs(raw string) []string {
	return strings.Fields(raw)
}
