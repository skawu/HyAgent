package responsibility

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
)

// Managed Resource identity and Relation Facts (Detailed Design V2 §5.1/§13).
//
// A Resource carries descriptive, observed attributes only. Its lifecycle/runtime/packaging boundaries and
// its management classification are derived from responsibility facts (RB-I4), so writing a resource — or
// recording a relation to it — can never create responsibility.

// RegisterResource records one revision of a Managed Resource identity.
func (r *Registry) RegisterResource(ctx context.Context, res Resource) (Resource, error) {
	if err := ValidateResourceIdentity(res.ResourceID); err != nil {
		return Resource{}, err
	}
	if res.Kind == "" {
		return Resource{}, fmt.Errorf("%w: resource kind is required", ErrInvalidRequest)
	}
	var result Resource
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		previous, prevErr := r.currentResource(ctx, tx, res.ResourceID)
		revision := int64(1)
		if prevErr == nil {
			revision = previous.Revision + 1
		}
		if res.Revision != 0 && res.Revision != revision {
			return fmt.Errorf("%w: requested r%d, next is r%d", ErrInvalidRequest, res.Revision, revision)
		}
		res.Revision = revision
		res.Superseded = false
		res.RecordedAt = time.Now().UTC()
		prov, err := provenance(KindResource, map[string]any{"resource_id": res.ResourceID, "kind": res.Kind,
			"locator": res.Locator, "revision": res.Revision})
		if err != nil {
			return err
		}
		factID := uniqueFactID("resp:resource:" + res.ResourceID)
		var relations []factstore.FactRelation
		if prevErr == nil && previous.FactID != "" {
			relations = append(relations, factstore.FactRelation{
				ID: uniqueFactID("resp:rel:resource-supersedes:" + res.ResourceID), FromFactID: factID,
				Type: RelationClaimSupersedes, ToFactID: previous.FactID, Provenance: prov,
				RecordedAt: time.Now().UTC(),
			})
		}
		if err := tx.ResolveCurrentFact(ctx, KindResource, res.ResourceID, r.scope, factstore.Fact{
			ID: factID, Type: KindResource, Subject: res.ResourceID, Scope: r.scope,
			Provenance: prov, Payload: mustJSON(res), RecordedAt: time.Now().UTC()}, relations); err != nil {
			return err
		}
		if err := r.failAt("resource.register"); err != nil {
			return err
		}
		res.FactID = factID
		result = res
		return nil
	})
	if err != nil {
		return Resource{}, err
	}
	return result, nil
}

// CurrentResource resolves the current projection of one resource identity.
func (r *Registry) CurrentResource(ctx context.Context, resourceID string) (Resource, error) {
	return r.currentResource(ctx, r.store, resourceID)
}

func (r *Registry) currentResource(ctx context.Context, rd factReader, resourceID string) (Resource, error) {
	if resourceID == "" {
		return Resource{}, fmt.Errorf("%w: resource id is required", ErrInvalidRequest)
	}
	fact, err := rd.CurrentFact(ctx, KindResource, resourceID, r.scope)
	if err != nil {
		return Resource{}, fmt.Errorf("%w: resource %s", ErrUnknownResource, resourceID)
	}
	var res Resource
	if err := json.Unmarshal(fact.Payload, &res); err != nil {
		return Resource{}, err
	}
	if res.ResourceID == "" {
		return Resource{}, fmt.Errorf("%w: fact %s is not a resource", ErrInvalidRequest, fact.ID)
	}
	res.FactID = fact.ID
	return res, nil
}

// RecordRelation records a relationship fact (uses/calls/depends_on/connects_to/executes/hosts/observes/
// reads/writes). It requires the resource to exist but grants exactly nothing about responsibility: the
// relation is durable evidence of a connection, not of ownership (RB-I1).
func (r *Registry) RecordRelation(ctx context.Context, rel Relation) (Relation, error) {
	if rel.RelationID == "" || rel.From == "" || rel.ResourceID == "" {
		return Relation{}, fmt.Errorf("%w: relation id, subject and resource id are required", ErrInvalidRequest)
	}
	if !knownRelationKind(rel.Kind) {
		return Relation{}, fmt.Errorf("%w: unknown relation kind %q", ErrInvalidRequest, rel.Kind)
	}
	var result Relation
	err := r.store.WithTx(ctx, func(tx *factstore.Tx) error {
		res, err := r.currentResource(ctx, tx, rel.ResourceID)
		if err != nil {
			return err
		}
		rel.Superseded = false
		rel.RecordedAt = time.Now().UTC()
		prov, err := provenance(KindRelation, map[string]any{"relation_id": rel.RelationID,
			"relation_kind": string(rel.Kind), "from": rel.From, "resource_id": rel.ResourceID,
			"note": "relationship only: this fact never implies ownership or responsibility"})
		if err != nil {
			return err
		}
		factID := uniqueFactID("resp:relation:" + rel.RelationID)
		if err := tx.ResolveCurrentFact(ctx, KindRelation, rel.RelationID, r.scope, factstore.Fact{
			ID: factID, Type: KindRelation, Subject: rel.RelationID, Scope: r.scope,
			Provenance: prov, Payload: mustJSON(rel), RecordedAt: time.Now().UTC()}, nil); err != nil {
			return err
		}
		// reverse edge (resource -> relation) so a resource's relations are reachable by walking from the
		// resource fact, which is how the attribution query collects them
		if err := tx.AddFactRelation(ctx, factstore.FactRelation{
			ID: uniqueFactID("resp:rel:resource-relation:" + rel.RelationID), FromFactID: res.FactID,
			Type: RelationRelationToResource, ToFactID: factID, Provenance: prov,
			RecordedAt: time.Now().UTC()}); err != nil {
			return err
		}
		if err := r.failAt("relation.record"); err != nil {
			return err
		}
		rel.FactID = factID
		result = rel
		return nil
	})
	if err != nil {
		return Relation{}, err
	}
	return result, nil
}

// CurrentRelation resolves the current projection of one relation identity.
func (r *Registry) CurrentRelation(ctx context.Context, relationID string) (Relation, error) {
	return r.currentRelation(ctx, r.store, relationID)
}

func (r *Registry) currentRelation(ctx context.Context, rd factReader, relationID string) (Relation, error) {
	fact, err := rd.CurrentFact(ctx, KindRelation, relationID, r.scope)
	if err != nil {
		return Relation{}, fmt.Errorf("%w: relation %s", ErrNotFound, relationID)
	}
	var rel Relation
	if err := json.Unmarshal(fact.Payload, &rel); err != nil {
		return Relation{}, err
	}
	rel.FactID = fact.ID
	return rel, nil
}

// relationsForResource collects every current relation recorded against one resource, by walking the
// durable relation edges from the resource fact.
func (r *Registry) relationsForResource(ctx context.Context, rd factReader, res Resource) ([]Relation, error) {
	facts, err := r.walkFactsFromID(ctx, rd, res.FactID, 3)
	if err != nil {
		return nil, err
	}
	var out []Relation
	for _, fact := range facts {
		if fact.Type != KindRelation {
			continue
		}
		var rel Relation
		if err := json.Unmarshal(fact.Payload, &rel); err != nil {
			continue
		}
		rel.FactID = fact.ID
		// only the current projection of a relation counts. The read must go through the caller's reader: a
		// read through the store pool while a write transaction is open would use a second connection and
		// deadlock against the transaction that is asking for this projection.
		if current, err := r.currentRelation(ctx, rd, rel.RelationID); err == nil {
			rel = current
		}
		if rel.Superseded {
			continue
		}
		out = append(out, rel)
	}
	return out, nil
}

// walkFactsFromID follows durable relations breadth-first from one fact, cycle-safe and depth-bounded.
// includeSupersedes=false keeps a supersession chain out of the forward walk.
func (r *Registry) walkFactsFromID(ctx context.Context, rd factReader, startFactID string, maxDepth int) ([]factstore.Fact, error) {
	if startFactID == "" {
		return nil, nil
	}
	visited := map[string]bool{startFactID: true}
	frontier := []string{startFactID}
	var out []factstore.Fact
	for depth := 0; depth < maxDepth && len(frontier) > 0; depth++ {
		var next []string
		for _, id := range frontier {
			relations, err := rd.RelationsFrom(ctx, id)
			if err != nil {
				return nil, err
			}
			for _, rel := range relations {
				if visited[rel.ToFactID] {
					continue
				}
				visited[rel.ToFactID] = true
				if fact, err := rd.GetFact(ctx, rel.ToFactID); err == nil {
					out = append(out, fact)
					next = append(next, rel.ToFactID)
				}
			}
		}
		frontier = next
	}
	return out, nil
}

func mustJSON(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(`{}`)
	}
	return raw
}
