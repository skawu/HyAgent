package realization

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Mechanisms (packet §5): what guarantees a requirement revision. A mechanism is bound to one
// requirement revision; when the implementation changes, the old mechanism is superseded explicitly, so
// an old acceptance can never silently prove the new implementation.

// AttachMechanism binds one mechanism to the current revision of a requirement.
func (r *Registry) AttachMechanism(ctx context.Context, m Mechanism) (Mechanism, error) {
	if m.MechanismID == "" || m.ImplementationRef == "" || m.RequirementID == "" {
		return Mechanism{}, fmt.Errorf("%w: mechanism id, implementation reference and requirement id are required", ErrInvalidRequest)
	}
	if !knownMechanismType(m.Type) {
		return Mechanism{}, fmt.Errorf("%w: unknown mechanism type %q", ErrInvalidRequest, m.Type)
	}
	var result Mechanism
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		rev, err := r.currentRequirement(ctx, tx, m.RequirementID)
		if err != nil {
			return err
		}
		if m.RequirementRevision == 0 {
			m.RequirementRevision = rev.Revision
		}
		if m.RequirementRevision != rev.Revision {
			return fmt.Errorf("%w: mechanism binds r%d, current is r%d", ErrStaleRevision,
				m.RequirementRevision, rev.Revision)
		}
		m.Superseded = false
		m.SupersededBy = ""
		m.RecordedAt = time.Now().UTC()
		payload, err := json.Marshal(m)
		if err != nil {
			return err
		}
		prov, err := provenance(KindMechanism, map[string]any{"mechanism_id": m.MechanismID,
			"mechanism_type": string(m.Type), "requirement_id": m.RequirementID,
			"requirement_revision": m.RequirementRevision,
			"implementation_ref":   m.ImplementationRef})
		if err != nil {
			return err
		}
		factID := uniqueFactID("req:mechanism:" + m.MechanismID)
		relations := []factstore.FactRelation{{
			ID: uniqueFactID("req:rel:realized_by:" + m.MechanismID), FromFactID: rev.FactID,
			Type: RelationRealizedBy, ToFactID: factID, Provenance: prov, RecordedAt: time.Now().UTC(),
		}}
		if err := tx.ResolveCurrentFact(ctx, KindMechanism, m.MechanismID, r.scope, factstore.Fact{
			ID: factID, Type: KindMechanism, Subject: m.MechanismID, Scope: r.scope,
			Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
		}, relations); err != nil {
			return err
		}
		if err := r.failAt("mechanism.attach"); err != nil {
			return err
		}
		m.FactID = factID
		result = m
		return nil
	})
	if err != nil {
		return Mechanism{}, err
	}
	return result, nil
}

// CurrentMechanism resolves the current projection of one mechanism identity.
func (r *Registry) CurrentMechanism(ctx context.Context, mechanismID string) (Mechanism, error) {
	return r.currentMechanism(ctx, r.store, mechanismID)
}

func (r *Registry) currentMechanism(ctx context.Context, rd factReader, mechanismID string) (Mechanism, error) {
	fact, err := rd.CurrentFact(ctx, KindMechanism, mechanismID, r.scope)
	if err != nil {
		return Mechanism{}, fmt.Errorf("%w: mechanism %s", ErrNotFound, mechanismID)
	}
	return decodeMechanismFact(fact)
}

func decodeMechanismFact(fact factstore.Fact) (Mechanism, error) {
	if fact.Type != KindMechanism {
		return Mechanism{}, fmt.Errorf("%w: fact %s has kind %s", ErrEvidenceForeign, fact.ID, fact.Type)
	}
	var m Mechanism
	if err := json.Unmarshal(fact.Payload, &m); err != nil {
		return Mechanism{}, err
	}
	if m.MechanismID == "" || !knownMechanismType(m.Type) {
		return Mechanism{}, fmt.Errorf("%w: fact %s is not a mechanism", ErrInvalidRequest, fact.ID)
	}
	m.FactID = fact.ID
	return m, nil
}

// SupersedeMechanism marks a mechanism as superseded by a successor and, in the same transaction,
// re-evaluates every acceptance that rested on it: an acceptance of the old implementation must not keep
// presenting itself as a valid current realization (packet §10 "Mechanism superseded").
func (r *Registry) SupersedeMechanism(ctx context.Context, mechanismID, successorID, reason string) (Mechanism, error) {
	if mechanismID == "" || successorID == "" {
		return Mechanism{}, fmt.Errorf("%w: mechanism id and successor id are required", ErrInvalidRequest)
	}
	var result Mechanism
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		current, err := r.currentMechanism(ctx, tx, mechanismID)
		if err != nil {
			return err
		}
		if current.Superseded {
			return fmt.Errorf("%w: mechanism %s", ErrAlreadySuperseded, mechanismID)
		}
		successor, err := r.currentMechanism(ctx, tx, successorID)
		if err != nil {
			return err
		}
		if successor.RequirementID != current.RequirementID {
			return fmt.Errorf("%w: successor %s belongs to requirement %s", ErrUnknownMechanism, successorID,
				successor.RequirementID)
		}
		current.Superseded = true
		current.SupersededBy = successorID
		payload, err := json.Marshal(current)
		if err != nil {
			return err
		}
		prov, err := provenance(KindMechanism, map[string]any{"mechanism_id": current.MechanismID,
			"mechanism_type": string(current.Type), "requirement_id": current.RequirementID,
			"requirement_revision": current.RequirementRevision, "superseded_by": successorID,
			"reason": reason})
		if err != nil {
			return err
		}
		factID := uniqueFactID("req:mechanism:" + mechanismID + ":superseded")
		// the edge starts at the new projection so the chain and the invalidation walk stay traversable
		relations := []factstore.FactRelation{
			{
				ID: uniqueFactID("req:rel:mechanism-supersedes:" + mechanismID), FromFactID: factID,
				Type: RelationSupersedes, ToFactID: current.FactID, Provenance: prov, RecordedAt: time.Now().UTC(),
			},
			{
				ID: uniqueFactID("req:rel:mechanism-successor:" + mechanismID), FromFactID: successor.FactID,
				Type: RelationSupersedes, ToFactID: current.FactID, Provenance: prov, RecordedAt: time.Now().UTC(),
			},
		}
		if err := tx.ResolveCurrentFact(ctx, KindMechanism, mechanismID, r.scope, factstore.Fact{
			ID: factID, Type: KindMechanism, Subject: mechanismID, Scope: r.scope,
			Provenance: prov, Payload: payload, RecordedAt: time.Now().UTC(),
		}, relations); err != nil {
			return err
		}
		if err := r.failAt("mechanism.supersede"); err != nil {
			return err
		}
		if err := r.invalidateAcceptancesForMechanism(ctx, tx, mechanismID,
			"mechanism superseded by "+successorID+": "+reason); err != nil {
			return err
		}
		current.FactID = factID
		result = current
		return nil
	})
	if err != nil {
		return Mechanism{}, err
	}
	return result, nil
}

// ChainMechanisms returns the mechanisms bound to one requirement revision, traversed through the
// durable realized_by relations.
func (r *Registry) ChainMechanisms(ctx context.Context, requirementID string, revision int64) ([]Mechanism, error) {
	rev, err := r.RequirementAt(ctx, requirementID, revision)
	if err != nil {
		return nil, err
	}
	relations, err := r.store.RelationsFrom(ctx, rev.FactID)
	if err != nil {
		return nil, err
	}
	var out []Mechanism
	for _, rel := range relations {
		if rel.Type != RelationRealizedBy {
			continue
		}
		fact, err := r.store.GetFact(ctx, rel.ToFactID)
		if err != nil {
			continue
		}
		m, err := decodeMechanismFact(fact)
		if err != nil {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}
