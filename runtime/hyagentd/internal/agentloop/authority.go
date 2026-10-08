package agentloop

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Authority references (#88 B2 / B4).
//
// Several loop gates need a *resolvable* authority rather than a caller's word: releasing an uncertainty
// fence and declaring an authorized no-op completion both require an authority the loop can verify. This is
// deliberately not an identity or permission system: the loop resolves a reference to an existing artifact
// (a workspace file, or a Human evidence id under .agents/requirements/evidence/) and records its digest.
// An unresolvable reference authorizes nothing.

// ResolvedAuthority is a verified authority reference.
type ResolvedAuthority struct {
	Ref    string `json:"ref"`
	Kind   string `json:"kind"` // WORKSPACE_ARTIFACT | HUMAN_EVIDENCE
	Path   string `json:"path"`
	Digest string `json:"digest"`
}

// HumanEvidenceDir is where accepted Human evidence lives, relative to the workspace root (AGENTS.md).
const HumanEvidenceDir = ".agents/requirements/evidence"

// ResolveAuthority verifies one authority reference. It fails closed: a missing file, a directory, or an
// unresolvable Human evidence id is an error, never a silent pass.
func (l *Loop) ResolveAuthority(ctx context.Context, ref string) (ResolvedAuthority, error) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return ResolvedAuthority{}, fmt.Errorf("%w: an authority reference is required", ErrInvalidRequest)
	}
	if err := ctx.Err(); err != nil {
		return ResolvedAuthority{}, err
	}
	candidates := authorityCandidates(l.workspaceRoot, trimmed)
	for _, candidate := range candidates {
		info, err := os.Stat(candidate.path)
		if err != nil || info.IsDir() {
			continue
		}
		data, err := os.ReadFile(candidate.path)
		if err != nil {
			return ResolvedAuthority{}, fmt.Errorf("%w: authority %s is not readable: %v",
				ErrInvalidRequest, candidate.path, err)
		}
		sum := sha256.Sum256(data)
		return ResolvedAuthority{Ref: trimmed, Kind: candidate.kind, Path: candidate.path,
			Digest: hex.EncodeToString(sum[:])}, nil
	}
	return ResolvedAuthority{}, fmt.Errorf(
		"%w: authority %q does not resolve to an existing artifact in this workspace", ErrInvalidRequest, trimmed)
}

type authorityCandidate struct {
	path string
	kind string
}

// authorityCandidates lists the places a reference may resolve to, in a deterministic order.
func authorityCandidates(root, ref string) []authorityCandidate {
	var out []authorityCandidate
	addFile := func(path, kind string) {
		out = append(out, authorityCandidate{path: filepath.Clean(path), kind: kind})
	}
	normalized := filepath.FromSlash(ref)
	if filepath.IsAbs(normalized) {
		addFile(normalized, "WORKSPACE_ARTIFACT")
	} else {
		addFile(filepath.Join(root, normalized), "WORKSPACE_ARTIFACT")
	}
	// a Human evidence id (HRE-...) resolves under the canonical evidence directory
	if strings.HasPrefix(ref, "HRE-") {
		id := ref
		if !strings.HasSuffix(id, ".md") {
			id += ".md"
		}
		addFile(filepath.Join(root, HumanEvidenceDir, id), "HUMAN_EVIDENCE")
		return out
	}
	if strings.Contains(ref, "/") || strings.Contains(ref, "\\") {
		if strings.HasPrefix(normalized, HumanEvidenceDir) {
			out[len(out)-1].kind = "HUMAN_EVIDENCE"
		}
	}
	return out
}

// authorityReferenceOK reports whether a reference resolves. It is the fail-closed predicate used by the
// recovery and no-op paths.
func (l *Loop) authorityReferenceOK(ctx context.Context, ref string) bool {
	_, err := l.ResolveAuthority(ctx, ref)
	return err == nil
}
