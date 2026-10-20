// Package adsscratch implements Gate D1 of #126: a bounded, attributable place for the temporary
// artifacts an Agent execution produces, and the rules that keep them from silently landing wherever the
// process happened to run.
//
// The design this implements is docs/implementation/ads-ai-scratch-governance-design-v1.md. Three of its
// rules matter most here and are enforced in code, not in prose:
//
//  1. A scratch directory must be BOUND before anything is written. Writing outside a binding is refused,
//     so "the agent dropped a probe into the workspace root" becomes impossible rather than discouraged.
//  2. Ownership is registered per artifact. A file that exists in a bound directory but was never
//     registered is UNKNOWN_OWNER, and UNKNOWN_OWNER is never deleted.
//  3. Cleanup is per item and bounded. There is no wildcard, no directory-level recursive delete, and a
//     retained or in-use artifact is not cleaned. Postflight reports the most conservative status and
//     never reports CLEAN for a directory that still holds unexplained files.
//
// This package is the local enforcement surface. It does not replace Git, it does not clean a user's
// machine, and it does not decide that an artifact is durable evidence — that stays with the execution
// Result/Evidence contract.
package adsscratch

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ScratchDirName is the conventional scratch root inside a workspace. It is a candidate layout from the
// accepted design, not a second canonical fact root: `.agents/` stays the durable fact root.
const ScratchDirName = ".ads/scratch"

// ManifestName is the per-execution manifest. It is a local inventory, never the audit truth.
const ManifestName = "scratch-manifest.json"

// Artifact states (design §3). They are deliberately narrower than the design's full list: the states
// this package can actually determine are the ones it reports.
type State string

const (
	StateAllocated         State = "ALLOCATED"
	StateActive            State = "ACTIVE"
	StateCleanupEligible   State = "CLEANUP_ELIGIBLE"
	StateRetained          State = "RETAINED"
	StateReusableCandidate State = "REUSABLE_CANDIDATE"
	StateInUse             State = "IN_USE"
	StateUnknownOwner      State = "UNKNOWN_OWNER"
	StateCleaned           State = "CLEANED"
)

// Postflight statuses (design §3). A single summary takes the most conservative value.
type Status string

const (
	StatusClean              Status = "CLEAN"
	StatusRetainedWithReason Status = "RETAINED_WITH_REASON"
	StatusReusableCandidate  Status = "REUSABLE_CANDIDATE"
	StatusInUse              Status = "IN_USE"
	StatusUnknownOwner       Status = "UNKNOWN_OWNER"
	StatusCleanupFailed      Status = "CLEANUP_FAILED"
)

// ErrOutsideBinding is returned for any path that does not resolve inside the bound execution directory.
var ErrOutsideBinding = errors.New("adsscratch: path is outside the bound execution directory")

// ErrUnknownArtifact is returned when an artifact id was never registered in this binding.
var ErrUnknownArtifact = errors.New("adsscratch: artifact is not registered in this binding")

// ErrRefuseCleanup is returned when a cleanup would touch an artifact that is not provably owned and
// eligible. It is the fail-closed answer; callers must report it, not retry around it.
var ErrRefuseCleanup = errors.New("adsscratch: cleanup refused")

// Binding is one execution's scratch directory together with its ownership declarations.
type Binding struct {
	ExecutionID   string    `json:"execution_id"`
	WorkspaceRoot string    `json:"workspace_root"`
	ScratchRoot   string    `json:"scratch_root"`
	ExecutionDir  string    `json:"execution_dir"`
	Owner         string    `json:"owner"`
	CreatedAt     time.Time `json:"created_at"`
}

// Artifact is one registered temporary file.
type Artifact struct {
	ArtifactID       string    `json:"artifact_id"`
	RelPath          string    `json:"rel_path"`
	Purpose          string    `json:"purpose"`
	Owner            string    `json:"owner"`
	State            State     `json:"state"`
	Reason           string    `json:"reason,omitempty"`
	ReleaseCondition string    `json:"release_condition,omitempty"`
	Digest           string    `json:"digest,omitempty"`
	Size             int64     `json:"size"`
	RegisteredAt     time.Time `json:"registered_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Manifest is the local inventory of one bound execution directory.
type Manifest struct {
	Binding   Binding    `json:"binding"`
	Artifacts []Artifact `json:"artifacts"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// Report is one postflight result.
type Report struct {
	ExecutionID string `json:"execution_id"`
	Status      Status `json:"status"`
	Owned       int    `json:"owned_count"`
	Retained    int    `json:"retained_count"`
	Unknown     int    `json:"unknown_count"`
	Cleaned     int    `json:"cleaned_count"`
	InUse       int    `json:"in_use_count"`
	// Unexplained lists relative paths present in the directory that were never registered.
	Unexplained []string `json:"unexplained,omitempty"`
	// Missing lists registered artifacts that are no longer on disk and were not cleaned.
	Missing  []string `json:"missing,omitempty"`
	Failures []string `json:"failures,omitempty"`
}

// Bind resolves (and creates) the scratch directory for one execution id under one workspace root.
//
// The execution id is a safety segment: it must be a single path element that cannot escape the scratch
// root. An id that is empty, absolute, contains a separator, or normalises to something outside the root
// is refused, so an execution cannot choose where its scratch lives.
func Bind(executionID, workspaceRoot string) (Binding, error) {
	segment, err := safeSegment(executionID)
	if err != nil {
		return Binding{}, err
	}
	root := strings.TrimSpace(workspaceRoot)
	if root == "" {
		return Binding{}, errors.New("adsscratch: a workspace root is required")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return Binding{}, fmt.Errorf("adsscratch: resolving the workspace root: %w", err)
	}
	scratchRoot := filepath.Join(absRoot, filepath.FromSlash(ScratchDirName))
	executionDir := filepath.Join(scratchRoot, segment)
	if !within(scratchRoot, executionDir) {
		return Binding{}, fmt.Errorf("%w: %q", ErrOutsideBinding, executionID)
	}
	if err := os.MkdirAll(executionDir, 0o700); err != nil {
		return Binding{}, fmt.Errorf("adsscratch: creating the execution directory: %w", err)
	}
	// The created directory must itself resolve inside the scratch root: a symlink planted at that path
	// must not silently widen the boundary.
	resolved, err := filepath.EvalSymlinks(executionDir)
	if err != nil {
		return Binding{}, fmt.Errorf("adsscratch: resolving the execution directory: %w", err)
	}
	if !within(scratchRoot, resolved) {
		return Binding{}, fmt.Errorf("%w: the execution directory resolves outside the scratch root", ErrOutsideBinding)
	}
	return Binding{
		ExecutionID:   segment,
		WorkspaceRoot: absRoot,
		ScratchRoot:   scratchRoot,
		ExecutionDir:  resolved,
		Owner:         "",
		CreatedAt:     time.Now().UTC(),
	}, nil
}

// Path maps a relative path inside the bound execution directory to an absolute path. Anything that would
// leave the directory is refused before the filesystem is touched. A rooted path (a leading separator, a
// drive letter, or a Windows device path) is refused too: it is not a relative path inside the binding,
// and on Windows a rooted-but-driveless path resolves against the current drive rather than the binding.
func (b Binding) Path(rel string) (string, error) {
	if strings.TrimSpace(rel) == "" {
		return "", errors.New("adsscratch: a relative path is required")
	}
	slashed := filepath.ToSlash(rel)
	if strings.HasPrefix(slashed, "/") || strings.HasPrefix(slashed, `\`) || filepath.VolumeName(rel) != "" {
		return "", fmt.Errorf("%w: %q is not a relative path", ErrOutsideBinding, rel)
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %q", ErrOutsideBinding, rel)
	}
	target := filepath.Join(b.ExecutionDir, clean)
	if !within(b.ExecutionDir, target) {
		return "", fmt.Errorf("%w: %q", ErrOutsideBinding, rel)
	}
	return target, nil
}

// Register records one artifact as owned by this execution. The file must already exist inside the
// binding: registration attributes something real, it does not create it.
func (b Binding) Register(rel, purpose, owner string) (Artifact, error) {
	path, err := b.Path(rel)
	if err != nil {
		return Artifact{}, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return Artifact{}, fmt.Errorf("adsscratch: registering %q: %w", rel, err)
	}
	if !info.Mode().IsRegular() {
		return Artifact{}, fmt.Errorf("adsscratch: %q is not a regular file", rel)
	}
	digest, err := fileDigest(path)
	if err != nil {
		return Artifact{}, err
	}
	now := time.Now().UTC()
	artifact := Artifact{
		ArtifactID:   artifactID(b.ExecutionID, rel),
		RelPath:      filepath.ToSlash(rel),
		Purpose:      strings.TrimSpace(purpose),
		Owner:        strings.TrimSpace(owner),
		State:        StateActive,
		Digest:       digest,
		Size:         info.Size(),
		RegisteredAt: now,
		UpdatedAt:    now,
	}
	if artifact.Purpose == "" {
		return Artifact{}, errors.New("adsscratch: an artifact must declare its purpose")
	}
	if artifact.Owner == "" {
		return Artifact{}, errors.New("adsscratch: an artifact must declare its owner")
	}
	return artifact, b.save(func(m *Manifest) {
		for i := range m.Artifacts {
			if m.Artifacts[i].ArtifactID == artifact.ArtifactID {
				artifact.RegisteredAt = m.Artifacts[i].RegisteredAt
				m.Artifacts[i] = artifact
				return
			}
		}
		m.Artifacts = append(m.Artifacts, artifact)
	})
}

// Retain marks one registered artifact as retained, with the reason and the release condition the
// accepted design requires. A retention without both is refused, because "kept because it seemed useful"
// is exactly what turns a scratch directory into an unexplained pile.
func (b Binding) Retain(artifactID, reason, releaseCondition string) error {
	reason = strings.TrimSpace(reason)
	releaseCondition = strings.TrimSpace(releaseCondition)
	if reason == "" || releaseCondition == "" {
		return errors.New("adsscratch: a retention needs both a reason and a release condition")
	}
	return b.mutate(artifactID, func(a *Artifact) {
		a.State = StateRetained
		a.Reason = reason
		a.ReleaseCondition = releaseCondition
		a.UpdatedAt = time.Now().UTC()
	})
}

// MarkInUse records that an artifact is still referenced, which blocks cleanup until the reference ends.
func (b Binding) MarkInUse(artifactID, reason string) error {
	if strings.TrimSpace(reason) == "" {
		return errors.New("adsscratch: an in-use marker needs a reason")
	}
	return b.mutate(artifactID, func(a *Artifact) {
		a.State = StateInUse
		a.Reason = strings.TrimSpace(reason)
		a.UpdatedAt = time.Now().UTC()
	})
}

// MarkReusableCandidate records that an artifact is a candidate for promotion, which is an evaluation
// request and never an automatic promotion.
func (b Binding) MarkReusableCandidate(artifactID, reason string) error {
	if strings.TrimSpace(reason) == "" {
		return errors.New("adsscratch: a reuse candidate needs a reason")
	}
	return b.mutate(artifactID, func(a *Artifact) {
		a.State = StateReusableCandidate
		a.Reason = strings.TrimSpace(reason)
		a.UpdatedAt = time.Now().UTC()
	})
}

// Clean removes exactly the named artifacts, and only those that are registered, owned and not retained,
// in use or already cleaned. Anything else is refused with ErrRefuseCleanup, and a failure is reported as
// CLEANUP_FAILED rather than swallowed.
func (b Binding) Clean(artifactIDs ...string) (Report, error) {
	manifest, err := b.Manifest()
	if err != nil {
		return Report{}, err
	}
	byID := map[string]Artifact{}
	for _, artifact := range manifest.Artifacts {
		byID[artifact.ArtifactID] = artifact
	}
	report := Report{ExecutionID: b.ExecutionID}
	var refused []string
	for _, id := range artifactIDs {
		artifact, ok := byID[id]
		if !ok {
			refused = append(refused, fmt.Sprintf("%s: %v", id, ErrUnknownArtifact))
			continue
		}
		switch artifact.State {
		case StateCleaned:
			continue
		case StateRetained, StateInUse, StateUnknownOwner:
			refused = append(refused, fmt.Sprintf("%s: state %s", id, artifact.State))
			continue
		}
		path, err := b.Path(artifact.RelPath)
		if err != nil {
			refused = append(refused, fmt.Sprintf("%s: %v", id, err))
			continue
		}
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			report.Failures = append(report.Failures, fmt.Sprintf("%s: %v", id, err))
			continue
		}
		report.Cleaned++
		if err := b.mutate(id, func(a *Artifact) {
			a.State = StateCleaned
			a.UpdatedAt = time.Now().UTC()
		}); err != nil {
			report.Failures = append(report.Failures, fmt.Sprintf("%s: %v", id, err))
		}
	}
	if len(report.Failures) > 0 {
		report.Status = StatusCleanupFailed
		return report, fmt.Errorf("%w: %s", ErrRefuseCleanup, strings.Join(report.Failures, "; "))
	}
	if len(refused) > 0 {
		report.Status = StatusCleanupFailed
		return report, fmt.Errorf("%w: %s", ErrRefuseCleanup, strings.Join(refused, "; "))
	}
	postflight, err := b.Postflight()
	if err != nil {
		return report, err
	}
	postflight.Cleaned = report.Cleaned
	return postflight, nil
}

// Postflight classifies the bound directory against its manifest. The summary is the most conservative
// status present, and a directory holding unexplained files is never CLEAN.
//
// The comparison is over regular files, not top-level entries: a registered artifact in a subdirectory
// does not make that subdirectory explained, and a file nobody registered is unexplained wherever it sits.
// A registered artifact that is no longer on disk is reported as missing, which also blocks CLEAN, because
// a manifest claiming an artifact that is not there is exactly the kind of drift this gate exists to catch.
func (b Binding) Postflight() (Report, error) {
	manifest, err := b.Manifest()
	if err != nil {
		return Report{}, err
	}
	report := Report{ExecutionID: b.ExecutionID}
	registered := map[string]Artifact{}
	for _, artifact := range manifest.Artifacts {
		registered[filepath.ToSlash(artifact.RelPath)] = artifact
		switch artifact.State {
		case StateRetained:
			report.Retained++
		case StateInUse:
			report.InUse++
		case StateCleaned:
			report.Cleaned++
		case StateReusableCandidate, StateActive, StateCleanupEligible, StateAllocated:
			report.Owned++
		default:
			report.Unknown++
		}
	}
	present := map[string]bool{}
	explainedDirs := map[string]bool{}
	if err := filepath.WalkDir(b.ExecutionDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(b.ExecutionDir, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		if rel == "." || rel == ManifestName {
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		present[rel] = true
		if _, ok := registered[rel]; ok {
			explainedDirs[filepath.Dir(rel)] = true
			return nil
		}
		report.Unexplained = append(report.Unexplained, rel)
		return nil
	}); err != nil {
		return Report{}, fmt.Errorf("adsscratch: walking the execution directory: %w", err)
	}
	// A directory that holds no registered file is unexplained even when it is empty: it is still a
	// directory the execution created and never accounted for.
	if err := filepath.WalkDir(b.ExecutionDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		rel, relErr := filepath.Rel(b.ExecutionDir, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		if rel == "." || explainedDirs[rel] {
			return nil
		}
		if explainedDirs[filepath.Dir(rel)] && explainedDirs[rel] {
			return nil
		}
		report.Unexplained = append(report.Unexplained, rel+"/")
		return nil
	}); err != nil {
		return Report{}, fmt.Errorf("adsscratch: walking the execution directories: %w", err)
	}
	for rel := range registered {
		if !present[rel] && registered[rel].State != StateCleaned {
			report.Missing = append(report.Missing, rel)
		}
	}
	sort.Strings(report.Unexplained)
	sort.Strings(report.Missing)
	report.Unknown += len(report.Unexplained) + len(report.Missing)
	report.Status = classify(report)
	return report, nil
}

func classify(report Report) Status {
	switch {
	case len(report.Failures) > 0:
		return StatusCleanupFailed
	case report.Unknown > 0:
		return StatusUnknownOwner
	case report.InUse > 0:
		return StatusInUse
	case report.Retained > 0:
		return StatusRetainedWithReason
	case report.Owned > 0:
		return StatusReusableCandidate
	default:
		return StatusClean
	}
}

// Orphan is a scratch directory with no readable manifest. It is reported, never cleaned.
type Orphan struct {
	ExecutionDir string `json:"execution_dir"`
	Reason       string `json:"reason"`
}

// RecoverOrphanedScratch scans a scratch root read-only and classifies directories it cannot attribute.
// It never deletes, never moves and never inspects beyond listing names: an unattributable directory is
// exactly the case where acting would be the mistake.
func RecoverOrphanedScratch(scratchRoot string) ([]Orphan, error) {
	entries, err := os.ReadDir(scratchRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("adsscratch: reading the scratch root: %w", err)
	}
	var orphans []Orphan
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		manifestPath := filepath.Join(scratchRoot, entry.Name(), ManifestName)
		if _, err := os.Stat(manifestPath); err != nil {
			orphans = append(orphans, Orphan{
				ExecutionDir: filepath.Join(scratchRoot, entry.Name()),
				Reason:       "no manifest: ownership cannot be established",
			})
		}
	}
	sort.Slice(orphans, func(i, j int) bool { return orphans[i].ExecutionDir < orphans[j].ExecutionDir })
	return orphans, nil
}

// Manifest reads the local inventory of this binding. A missing manifest is an empty inventory, not an
// error: a freshly bound directory has nothing registered yet.
func (b Binding) Manifest() (Manifest, error) {
	path := filepath.Join(b.ExecutionDir, ManifestName)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Manifest{Binding: b}, nil
		}
		return Manifest{}, fmt.Errorf("adsscratch: reading the manifest: %w", err)
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("adsscratch: parsing the manifest: %w", err)
	}
	manifest.Binding = b
	return manifest, nil
}

func (b Binding) save(apply func(*Manifest)) error {
	manifest, err := b.Manifest()
	if err != nil {
		return err
	}
	apply(&manifest)
	manifest.UpdatedAt = time.Now().UTC()
	encoded, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("adsscratch: encoding the manifest: %w", err)
	}
	path := filepath.Join(b.ExecutionDir, ManifestName)
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		return fmt.Errorf("adsscratch: writing the manifest: %w", err)
	}
	return nil
}

func (b Binding) mutate(artifactID string, apply func(*Artifact)) error {
	found := false
	err := b.save(func(m *Manifest) {
		for i := range m.Artifacts {
			if m.Artifacts[i].ArtifactID == artifactID {
				apply(&m.Artifacts[i])
				found = true
				return
			}
		}
	})
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("%w: %s", ErrUnknownArtifact, artifactID)
	}
	return nil
}

func artifactID(executionID, rel string) string {
	sum := sha256.Sum256([]byte(executionID + "\x00" + filepath.ToSlash(rel)))
	return "art." + hex.EncodeToString(sum[:8])
}

func fileDigest(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("adsscratch: digesting %s: %w", path, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// safeSegment reduces an execution id to a single path element that cannot escape its parent.
func safeSegment(executionID string) (string, error) {
	trimmed := strings.TrimSpace(executionID)
	if trimmed == "" {
		return "", errors.New("adsscratch: an execution id is required")
	}
	if strings.ContainsAny(trimmed, "/\\") || trimmed == "." || trimmed == ".." {
		return "", fmt.Errorf("adsscratch: %q is not a single safe path element", executionID)
	}
	if filepath.Base(trimmed) != trimmed || filepath.Clean(trimmed) != trimmed {
		return "", fmt.Errorf("adsscratch: %q is not a single safe path element", executionID)
	}
	return trimmed, nil
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}
