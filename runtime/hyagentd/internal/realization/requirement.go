package realization

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Requirement identity and revision (packet §4).
//
// A Requirement is identified by a stable identity, never by its display text: two revisions with the
// same sentence are still two revisions of the same identity, and a different identity with the same
// sentence is still a different requirement. The current projection moves on revision; earlier revisions
// stay readable and are reported as superseded.

// CurrentRequirement resolves the current revision of one requirement identity.
func (r *Registry) CurrentRequirement(ctx context.Context, requirementID string) (RequirementRevision, error) {
	return r.currentRequirement(ctx, r.store, requirementID)
}

func (r *Registry) currentRequirement(ctx context.Context, rd factReader, requirementID string) (RequirementRevision, error) {
	if requirementID == "" {
		return RequirementRevision{}, fmt.Errorf("%w: requirement id is required", ErrInvalidRequest)
	}
	fact, err := rd.CurrentFact(ctx, KindRequirement, requirementID, r.scope)
	if err != nil {
		return RequirementRevision{}, ErrNoRequirement
	}
	rev, err := decodeRequirementFact(fact)
	if err != nil {
		return RequirementRevision{}, err
	}
	return rev, nil
}

// RequirementAt reads one specific revision (0 means current).
func (r *Registry) RequirementAt(ctx context.Context, requirementID string, revision int64) (RequirementRevision, error) {
	if revision <= 0 {
		return r.CurrentRequirement(ctx, requirementID)
	}
	fact, err := r.store.GetFact(ctx, revisionFactID(requirementID, revision))
	if err != nil {
		return RequirementRevision{}, fmt.Errorf("%w: %s r%d", ErrNotFound, requirementID, revision)
	}
	return decodeRequirementFact(fact)
}

// RequirementHistory walks the revision chain from the current revision backwards.
func (r *Registry) RequirementHistory(ctx context.Context, requirementID string) ([]RequirementRevision, error) {
	current, err := r.CurrentRequirement(ctx, requirementID)
	if err != nil {
		return nil, err
	}
	out := []RequirementRevision{current}
	factID := current.PreviousFactID
	for factID != "" {
		fact, err := r.store.GetFact(ctx, factID)
		if err != nil {
			return nil, fmt.Errorf("requirement history: %w", err)
		}
		rev, err := decodeRequirementFact(fact)
		if err != nil {
			return nil, err
		}
		out = append(out, rev)
		factID = rev.PreviousFactID
	}
	return out, nil
}

func decodeRequirementFact(fact factstore.Fact) (RequirementRevision, error) {
	if fact.Type != KindRequirement {
		return RequirementRevision{}, fmt.Errorf("%w: fact %s has kind %s", ErrEvidenceForeign, fact.ID, fact.Type)
	}
	var rev RequirementRevision
	if err := json.Unmarshal(fact.Payload, &rev); err != nil {
		return RequirementRevision{}, err
	}
	if rev.RequirementID == "" || rev.Revision <= 0 {
		return RequirementRevision{}, fmt.Errorf("%w: fact %s is not a requirement revision", ErrInvalidRequest, fact.ID)
	}
	rev.FactID = fact.ID
	return rev, nil
}

// ReviseRequirement appends the next revision of a requirement identity and moves the current
// projection. Revision 0 means "next revision"; any other value must already be the next revision, so a
// stale writer cannot rewrite history.
//
// Atomicity: the revision fact (with its supersedes relation) and the current projection commit
// together. Existing realizations of the previous revision are not carried forward: the new revision
// starts unrealized, and any earlier acceptance stays historical (fail closed, no silent inheritance).
func (r *Registry) ReviseRequirement(ctx context.Context, rev RequirementRevision) (RequirementRevision, error) {
	if rev.RequirementID == "" || rev.Statement == "" {
		return RequirementRevision{}, fmt.Errorf("%w: requirement id and statement are required", ErrInvalidRequest)
	}
	var result RequirementRevision
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		previous, prevErr := r.currentRequirement(ctx, tx, rev.RequirementID)
		next := int64(1)
		if prevErr == nil {
			next = previous.Revision + 1
			if rev.Revision != 0 && rev.Revision != next {
				return fmt.Errorf("%w: requested r%d, next is r%d", ErrStaleRevision, rev.Revision, next)
			}
		} else if rev.Revision != 0 && rev.Revision != 1 {
			return fmt.Errorf("%w: requested r%d for a new requirement", ErrStaleRevision, rev.Revision)
		}
		rev.Revision = next
		rev.RecordedAt = time.Now().UTC()
		if prevErr == nil {
			rev.PreviousFactID = previous.FactID
		}
		payload, err := json.Marshal(rev)
		if err != nil {
			return err
		}
		prov, err := provenance(KindRequirement, map[string]any{"requirement_id": rev.RequirementID,
			"revision": rev.Revision, "source_document": rev.Source.Document})
		if err != nil {
			return err
		}
		var relations []factstore.FactRelation
		if rev.PreviousFactID != "" {
			relations = append(relations, factstore.FactRelation{
				ID:         uniqueFactID(fmt.Sprintf("req:%s:supersedes:%d", rev.RequirementID, rev.Revision)),
				FromFactID: revisionFactID(rev.RequirementID, rev.Revision), Type: RelationSupersedes,
				ToFactID: rev.PreviousFactID, Provenance: prov, RecordedAt: time.Now().UTC(),
			})
		}
		factID := revisionFactID(rev.RequirementID, rev.Revision)
		if err := tx.ResolveCurrentFact(ctx, KindRequirement, rev.RequirementID, r.scope, factstore.Fact{
			ID: factID, Type: KindRequirement, Subject: rev.RequirementID, Scope: r.scope,
			Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
		}, relations); err != nil {
			return err
		}
		if err := r.failAt("requirement.revision"); err != nil {
			return err
		}
		// Fail closed on inheritance: nothing of the previous revision is copied into the new one. The
		// absence of a realization is the state; it is never inherited silently.
		rev.FactID = factID
		result = rev
		after, err := r.currentRequirement(ctx, tx, rev.RequirementID)
		if err != nil {
			return err
		}
		if after.Revision != rev.Revision || after.FactID != factID {
			return fmt.Errorf("%w: requirement projection did not move to r%d", ErrStaleRevision, rev.Revision)
		}
		return nil
	})
	if err != nil {
		return RequirementRevision{}, err
	}
	return result, nil
}
