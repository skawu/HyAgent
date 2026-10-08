package realization

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	// fault is a deterministic fault-injection point used by the atomicity tests. Production code never
	// sets it (nil means "no failure").
	fault func(stage string) error
}

// Open attaches the registry to an existing workspace using the accepted #87 factstore.
func Open(ctx context.Context, workspaceRoot string) (*Registry, error) {
	return OpenWithScope(ctx, workspaceRoot, DefaultRealizationScope)
}

func OpenWithScope(ctx context.Context, workspaceRoot, scope string) (*Registry, error) {
	store, err := factstore.Open(ctx, workspaceRoot)
	if err != nil {
		return nil, err
	}
	return &Registry{store: store, scope: scope}, nil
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

// writeFactIDs are unique per write: the same logical object is legitimately re-written (a validation is
// re-run, an acceptance is re-evaluated after an invalidation), and facts stay append-only, so identity
// must not be reused.
func uniqueFactID(prefix string) string {
	return fmt.Sprintf("%s:%d", prefix, time.Now().UnixNano())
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
