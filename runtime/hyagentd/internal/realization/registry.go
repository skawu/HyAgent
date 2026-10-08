package realization

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Errors are all fail-closed with respect to durable state: a call returning one of these has produced no
// committed state change. Every realization mutation validates and writes inside one factstore
// transaction and returns values read back inside that transaction, so there is no commit-then-report-error
// path.
var (
	ErrInvalidRequest             = errors.New("realization: invalid request")
	ErrNoRequirement              = errors.New("realization: no current requirement")
	ErrStaleRevision              = errors.New("realization: not the current requirement revision")
	ErrNotFound                   = errors.New("realization: object not found")
	ErrUnknownMechanism           = errors.New("realization: mechanism is not attached to this requirement revision")
	ErrUnknownEvidenceRequirement = errors.New("realization: evidence requirement is not bound to this requirement revision")
	ErrEvidenceInvalid            = errors.New("realization: produced evidence is not valid for this requirement revision")
	ErrEvidenceMissing            = errors.New("realization: required produced evidence is missing")
	ErrEvidenceStale              = errors.New("realization: produced evidence is stale")
	ErrEvidenceForeign            = errors.New("realization: produced evidence has foreign provenance")
	ErrValidationNotRun           = errors.New("realization: validation has not run")
	ErrAuthorityRequired          = errors.New("realization: the required acceptance authority is missing")
	ErrAuthorityMismatch          = errors.New("realization: the authority reference does not authorize this acceptance")
	ErrTransportRefused           = errors.New("realization: the validation transport binding is not authorized")
	ErrAlreadySuperseded          = errors.New("realization: object is already superseded")
	// ErrProvenanceInvalid is the provenance failure of produced evidence (distinct from the other
	// evidence failures so a caller can tell "no evidence" from "untrustworthy evidence").
	ErrProvenanceInvalid = errors.New("realization: " + EvidenceProvenance)

	// Acceptance authority authenticity (P1 rework). An acceptance may only consume authority that a
	// controlled verifier produced and that is still current.
	ErrNoVerifier           = errors.New("realization: no configured verifier can decide this authority type")
	ErrAuthorityUnverified  = errors.New("realization: authority evidence is not verified")
	ErrAuthorityStale       = errors.New("realization: authority evidence is stale or superseded")
	ErrAuthorityChanged     = errors.New("realization: the authority artifact no longer matches what was verified")
	ErrHumanEvidenceChanged = errors.New("realization: the Human evidence source changed since it was verified")
)

// factReader is the read surface (satisfied by the store and by an open transaction). Relations are part
// of the read surface because the canonical chain is expressed as durable edges.
type factReader interface {
	GetFact(ctx context.Context, id string) (factstore.Fact, error)
	CurrentFact(ctx context.Context, kind, subjectKey, scope string) (factstore.Fact, error)
	RelationsFrom(ctx context.Context, factID string) ([]factstore.FactRelation, error)
}

// factWriter is the write surface.
type factWriter interface {
	factReader
	PutFact(ctx context.Context, f factstore.Fact) error
	ResolveCurrentFact(ctx context.Context, kind, subjectKey, scope string, f factstore.Fact,
		relations []factstore.FactRelation) error
	AddFactRelation(ctx context.Context, r factstore.FactRelation) error
}

// Registry is the Requirement Realization reader/writer for one workspace scope. It shares the accepted
// #87 factstore with the rest of the runtime; it never opens a second persistence path.
type Registry struct {
	store *factstore.Store
	scope string
	// verifiers is the controlled authority-verification boundary. Authority evidence can only be created
	// through these; nothing else in the package can produce a VERIFIED record.
	verifiers []AuthorityVerifier
	// fault is a deterministic fault-injection point used by the atomicity tests. Production code never
	// sets it (nil means "no failure").
	fault func(stage string) error
}

// Options configures a registry. Verifiers are supplied by the runtime composition; when none are given
// only the built-in local verifiers are used (a local git observation boundary), and anything they cannot
// decide fails closed.
type Options struct {
	Scope     string
	Verifiers []AuthorityVerifier
}

// Open attaches the registry to an existing workspace using the accepted #87 factstore.
func Open(ctx context.Context, workspaceRoot string) (*Registry, error) {
	return OpenWithOptions(ctx, workspaceRoot, Options{})
}

func OpenWithScope(ctx context.Context, workspaceRoot, scope string) (*Registry, error) {
	return OpenWithOptions(ctx, workspaceRoot, Options{Scope: scope})
}

func OpenWithOptions(ctx context.Context, workspaceRoot string, opts Options) (*Registry, error) {
	store, err := factstore.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, err
	}
	scope := opts.Scope
	if scope == "" {
		scope = DefaultRealizationScope
	}
	r := &Registry{store: store, scope: scope}
	if len(opts.Verifiers) > 0 {
		// the caller composes the verification boundary; a claim no verifier supports fails closed
		r.verifiers = append([]AuthorityVerifier{}, opts.Verifiers...)
		return r, nil
	}
	// Default boundary: observe the local git repository. It verifies merged-PR / Owner-review claims by
	// reading the commit the claim names; a claim it cannot observe is rejected, never assumed.
	r.verifiers = []AuthorityVerifier{GitCommitVerifier{Root: workspaceRoot}}
	return r, nil
}

// SetVerifiers replaces the verifier boundary (used by tests and by a runtime that composes its own
// boundary). The built-in local observation remains available through NewGitCommitVerifier.
func (r *Registry) SetVerifiers(verifiers ...AuthorityVerifier) {
	r.verifiers = append([]AuthorityVerifier{}, verifiers...)
}

func (r *Registry) verifierFor(t ReferenceType) (AuthorityVerifier, bool) {
	for _, v := range r.verifiers {
		if v != nil && v.Supports(t) {
			return v, true
		}
	}
	return nil, false
}

func (r *Registry) Close() error   { return r.store.Close() }
func (r *Registry) DBPath() string { return r.store.DBPath() }
func (r *Registry) Scope() string  { return r.scope }

// SchemaVersion reports the reused factstore schema version (read-only diagnostic).
func (r *Registry) SchemaVersion(ctx context.Context) (int, error) { return r.store.SchemaVersion(ctx) }

func (r *Registry) failAt(stage string) error {
	if r.fault == nil {
		return nil
	}
	return r.fault(stage)
}

// provenance builds the mandatory fact provenance (factstore fails closed on missing/malformed
// provenance), so every realization object explains where it came from.
func provenance(kind string, extra map[string]any) (json.RawMessage, error) {
	payload := map[string]any{
		"contract":    ProvenanceContractID,
		"kind":        kind,
		"source":      "requirement-realization-v1",
		"authority":   "docs/implementation/p0a-requirement-realization-contract-v1.md",
		"recorded_at": time.Now().UTC().Format(time.RFC3339Nano),
	}
	for k, v := range extra {
		payload[k] = v
	}
	return json.Marshal(payload)
}

// revisionFactID is the deterministic identity of one requirement revision fact: the revision chain is
// append-only and each revision is written exactly once.
func revisionFactID(requirementID string, revision int64) string {
	return fmt.Sprintf("req:%s:rev:%d", requirementID, revision)
}

// uniqueFactID produces an identity that is unique per write. Facts are append-only, and the same
// logical object is legitimately re-written (a validation re-runs, an acceptance is re-evaluated after an
// invalidation), so identity must never be reused. A clock value alone is not enough: two writes inside
// one clock tick would collide and the second would fail on the primary key, so a process-local counter
// is part of the identity.
var factIDCounter atomic.Uint64

func uniqueFactID(prefix string) string {
	return fmt.Sprintf("%s:%d:%d", prefix, time.Now().UTC().UnixNano(), factIDCounter.Add(1))
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
