package responsibility

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Errors are fail-closed with respect to durable state: every mutation validates and writes inside one
// factstore transaction and returns values read back inside that same transaction, so a call that returns
// one of these has produced no committed state change.
var (
	ErrInvalidRequest       = errors.New("responsibility: invalid request")
	ErrNotFound             = errors.New("responsibility: object not found")
	ErrResourceForeign      = errors.New("responsibility: resource id is not a stable resource identity")
	ErrUnknownResource      = errors.New("responsibility: unknown resource")
	ErrUnknownDimension     = errors.New("responsibility: unknown responsibility dimension")
	ErrUnknownParty         = errors.New("responsibility: unknown responsible party")
	ErrEvidenceRequired     = errors.New("responsibility: a responsibility claim requires accepted evidence")
	ErrEvidenceInadmissible = errors.New("responsibility: the evidence is not admissible as responsibility evidence")
	ErrEvidenceForeign      = errors.New("responsibility: evidence has foreign provenance")
	ErrEvidenceStale        = errors.New("responsibility: evidence is superseded or not current")
	ErrRelationNotEvidence  = errors.New("responsibility: a relation fact is not responsibility evidence")
	ErrDimensionNotCovered  = errors.New("responsibility: the evidence does not cover this dimension")
	ErrConstraintViolation  = errors.New("responsibility: the claim violates accepted authority")
	ErrConflict             = errors.New("responsibility: conflicting current claims; resolution requires accepted supersession")
	ErrAlreadySuperseded    = errors.New("responsibility: object is already superseded")
	ErrProjectionRefused    = errors.New("responsibility: the projection may not proceed in this state")
)

// factReader is the read surface, satisfied by the store and by an open transaction.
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

// Registry is the Responsibility / Resource Attribution reader/writer. It reuses the accepted #87
// Factstore: no second persistence layer, no schema change.
type Registry struct {
	store *factstore.Store
	scope string
	// fault is a deterministic fault-injection point used by the atomicity tests; production code never
	// sets it.
	fault func(stage string) error
}

func Open(ctx context.Context, workspaceRoot string) (*Registry, error) {
	return OpenWithScope(ctx, workspaceRoot, DefaultResponsibilityScope)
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

func provenance(kind string, extra map[string]any) (json.RawMessage, error) {
	payload := map[string]any{
		"contract":    ProvenanceContractID,
		"kind":        kind,
		"source":      "responsibility-resource-attribution-v1",
		"authority":   "docs/implementation/" + ProvenanceContractID + ".md",
		"recorded_at": time.Now().UTC().Format(time.RFC3339Nano),
	}
	for k, v := range extra {
		payload[k] = v
	}
	return json.Marshal(payload)
}

// factIDCounter keeps identities unique even when several writes land inside one clock tick.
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

func containsDimension(list []Dimension, want Dimension) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// ValidateResourceIdentity refuses a locator masquerading as an identity. Two resources on the same host
// must stay distinguishable, so an id that is a URL, a host:port pair or a filesystem path is rejected
// (packet §6; RB-I4: "位置不能替代责任").
func ValidateResourceIdentity(resourceID string) error {
	id := strings.TrimSpace(resourceID)
	if id == "" {
		return fmt.Errorf("%w: resource id is required", ErrInvalidRequest)
	}
	if strings.Contains(id, "://") {
		return fmt.Errorf("%w: %q is a locator, not a resource identity", ErrResourceForeign, resourceID)
	}
	if strings.HasPrefix(id, "/") || strings.HasPrefix(id, "\\") ||
		(len(id) > 2 && id[1] == ':' && (id[2] == '\\' || id[2] == '/')) {
		return fmt.Errorf("%w: %q is a path, not a resource identity", ErrResourceForeign, resourceID)
	}
	// host:port shape, including localhost / IP literals
	if host, port, ok := strings.Cut(id, ":"); ok && host != "" && port != "" && isNumeric(port) {
		return fmt.Errorf("%w: %q is a host:port locator, not a resource identity", ErrResourceForeign, resourceID)
	}
	if id == "localhost" || id == "127.0.0.1" || id == "::1" {
		return fmt.Errorf("%w: %q is a deployment location, not a resource identity", ErrResourceForeign, resourceID)
	}
	return nil
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
