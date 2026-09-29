package factstore

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
)

// This file proves one bounded claim only:
//
//	V3 semantic families are persistable by the V11 factstore base.
//
// It builds a small semantic graph out of the existing public store API
// (PutFact / ResolveCurrentFact / CurrentFact / AddFactRelation /
// ExportSnapshot / ImportSnapshot / GetFact), evolves the Goal Contract current
// truth from revision 1 to revision 2 without rewriting revision 1, then exports
// a snapshot and verifies every persisted property after importing it into a
// fresh store.
//
// It does NOT claim that Goal Guard, Action Admission, Drift Detection,
// Requirement Realization, Resource Attribution or any Provider runtime is
// implemented. No runtime behaviour beyond persistence is exercised or required.

const (
	contractSubjectKey = "GC-PERSISTENCE-BOUNDARY"
	contractScope      = "product"
	requirementKey     = "REQ-PERSISTENCE-CONTRACT"
)

// v3SemanticFamily is a required semantic family: one fact identity plus the
// semantic type it must be persisted and restored as.
type v3SemanticFamily struct {
	ID      string
	Type    string
	Subject string
}

func v3SemanticFamilies() []v3SemanticFamily {
	return []v3SemanticFamily{
		{ID: "fact-goal-sandbox", Type: "goal", Subject: "bounded persistence goal"},
		{ID: "fact-goal-contract-rev1", Type: "goal_contract", Subject: "persistence boundary contract rev1"},
		{ID: "fact-goal-contract-rev2", Type: "goal_contract", Subject: "persistence boundary contract rev2"},
		{ID: "fact-admission-decision-1", Type: "admission_decision", Subject: "admit bounded persistence work"},
		{ID: "fact-blocking-state-1", Type: "blocking_state", Subject: "blocked on unproven persistence"},
		{ID: "fact-drift-assessment-1", Type: "drift_assessment", Subject: "drift away from contract revision 2"},
		{ID: "fact-current-requirement-1", Type: "current_requirement", Subject: "current requirement survives round trip"},
		{ID: "fact-requirement-evidence-1", Type: "requirement_evidence", Subject: "human requirement evidence"},
		{ID: "fact-validation-evidence-1", Type: "validation_evidence", Subject: "validation evidence for rev2"},
		{ID: "fact-acceptance-1", Type: "acceptance", Subject: "acceptance of rev2 contract"},
		{ID: "fact-managed-resource-1", Type: "managed_resource", Subject: "bounded managed resource"},
		{ID: "fact-provider-binding-1", Type: "provider_binding", Subject: "provider binding for managed resource"},
		{ID: "fact-feedback-impact-1", Type: "feedback_impact", Subject: "feedback impact recorded against rev2"},
	}
}

// v3SeedFacts returns the facts that are persisted with PutFact. Goal Contract
// revisions and the current requirement are deliberately excluded: those become
// current truth through ResolveCurrentFact instead.
func v3SeedFacts() []Fact {
	return []Fact{
		{ID: "fact-goal-sandbox", Type: "goal", Subject: "bounded persistence goal", Scope: contractScope,
			Payload: json.RawMessage(`{"state":"active","boundary":"persistence-only"}`), Provenance: prov("human-decision")},
		{ID: "fact-admission-decision-1", Type: "admission_decision", Subject: "admit bounded persistence work", Scope: contractScope,
			Payload: json.RawMessage(`{"outcome":"admitted","basis":"bounded-scope"}`), Provenance: prov("accepted-architecture")},
		{ID: "fact-blocking-state-1", Type: "blocking_state", Subject: "blocked on unproven persistence", Scope: contractScope,
			Payload: json.RawMessage(`{"state":"cleared","reason":"proof-available"}`), Provenance: prov("accepted-architecture")},
		{ID: "fact-drift-assessment-1", Type: "drift_assessment", Subject: "drift away from contract revision 2", Scope: contractScope,
			Payload: json.RawMessage(`{"drift":"none","assessed_revision":2}`), Provenance: prov("accepted-architecture")},
		{ID: "fact-requirement-evidence-1", Type: "requirement_evidence", Subject: "human requirement evidence", Scope: contractScope,
			Payload: json.RawMessage(`{"text":"prove persistence, not runtime"}`), Provenance: prov("human")},
		{ID: "fact-validation-evidence-1", Type: "validation_evidence", Subject: "validation evidence for rev2", Scope: contractScope,
			Payload: json.RawMessage(`{"proof":"local go test","revision":2}`), Provenance: prov("human")},
		{ID: "fact-acceptance-1", Type: "acceptance", Subject: "acceptance of rev2 contract", Scope: contractScope,
			Payload: json.RawMessage(`{"accepted":true,"revision":2}`), Provenance: prov("human-decision")},
		{ID: "fact-managed-resource-1", Type: "managed_resource", Subject: "bounded managed resource", Scope: contractScope,
			Payload: json.RawMessage(`{"resource":"workspace","bounded":true}`), Provenance: prov("accepted-architecture")},
		{ID: "fact-provider-binding-1", Type: "provider_binding", Subject: "provider binding for managed resource", Scope: contractScope,
			Payload: json.RawMessage(`{"provider":"local","binding":"workspace"}`), Provenance: prov("accepted-architecture")},
		{ID: "fact-feedback-impact-1", Type: "feedback_impact", Subject: "feedback impact recorded against rev2", Scope: contractScope,
			Payload: json.RawMessage(`{"impact":"none","revision":2}`), Provenance: prov("human")},
	}
}

// v3ContractRevision builds a Goal Contract revision fact. Both revisions share
// the same kind/scope so the current truth pointer selects between them, while
// their identities and payloads stay distinct and immutable.
func v3ContractRevision(id string, revision int, statement string) Fact {
	return Fact{
		ID:               id,
		Type:             "goal_contract",
		Subject:          "persistence boundary contract rev" + strconv.Itoa(revision),
		Scope:            contractScope,
		Payload:          json.RawMessage(fmt.Sprintf(`{"revision":%d,"statement":%q}`, revision, statement)),
		Provenance:       prov("human-decision"),
		AuthorityContext: "accepted-product-authority",
	}
}

// v3Relation pairs a relation with a readable expectation for diagnostics.
type v3Relation struct {
	FactRelation
	note string
}

func v3Relations() []v3Relation {
	return []v3Relation{
		{FactRelation: FactRelation{ID: "rel-goal-contract1", FromFactID: "fact-goal-sandbox",
			Type: "governed_by", ToFactID: "fact-goal-contract-rev1", Provenance: prov("accepted-architecture")},
			note: "goal is governed by contract revision 1"},
		{FactRelation: FactRelation{ID: "rel-goal-contract2", FromFactID: "fact-goal-sandbox",
			Type: "governed_by", ToFactID: "fact-goal-contract-rev2", Provenance: prov("accepted-architecture")},
			note: "goal is governed by contract revision 2"},
		{FactRelation: FactRelation{ID: "rel-admission-goal", FromFactID: "fact-admission-decision-1",
			Type: "decided_for", ToFactID: "fact-goal-sandbox", Provenance: prov("accepted-architecture")},
			note: "admission decision applies to the goal"},
		{FactRelation: FactRelation{ID: "rel-blocking-goal", FromFactID: "fact-blocking-state-1",
			Type: "blocks", ToFactID: "fact-goal-sandbox", Provenance: prov("accepted-architecture")},
			note: "blocking state refers to the goal"},
		{FactRelation: FactRelation{ID: "rel-drift-goal", FromFactID: "fact-drift-assessment-1",
			Type: "assesses", ToFactID: "fact-goal-sandbox", Provenance: prov("accepted-architecture")},
			note: "drift assessment refers to the goal"},
		{FactRelation: FactRelation{ID: "rel-drift-feedback", FromFactID: "fact-drift-assessment-1",
			Type: "derived_from", ToFactID: "fact-feedback-impact-1", Provenance: prov("accepted-architecture")},
			note: "drift assessment derives from feedback impact"},
		{FactRelation: FactRelation{ID: "rel-validation-contract2", FromFactID: "fact-validation-evidence-1",
			Type: "validates", ToFactID: "fact-goal-contract-rev2", Provenance: prov("human")},
			note: "validation evidence validates revision 2"},
		{FactRelation: FactRelation{ID: "rel-acceptance-validation", FromFactID: "fact-acceptance-1",
			Type: "supported_by", ToFactID: "fact-validation-evidence-1", Provenance: prov("human-decision")},
			note: "acceptance is supported by validation evidence"},
		{FactRelation: FactRelation{ID: "rel-resource-goal", FromFactID: "fact-managed-resource-1",
			Type: "bounded_by", ToFactID: "fact-goal-sandbox", Provenance: prov("accepted-architecture")},
			note: "managed resource is bounded by the goal"},
		{FactRelation: FactRelation{ID: "rel-provider-resource", FromFactID: "fact-provider-binding-1",
			Type: "binds", ToFactID: "fact-managed-resource-1", Provenance: prov("accepted-architecture")},
			note: "provider binding refers to the managed resource"},
		{FactRelation: FactRelation{ID: "rel-feedback-contract2", FromFactID: "fact-feedback-impact-1",
			Type: "impacts", ToFactID: "fact-goal-contract-rev2", Provenance: prov("human")},
			note: "feedback impact refers to revision 2"},
	}
}

// relationSnapshotRow is the restored shape of a persisted FactRelation.
type relationSnapshotRow struct {
	ID         string
	FromFactID string
	Type       string
	ToFactID   string
	Provenance []byte
}

func readRelations(t *testing.T, ctx context.Context, s *Store) map[string]relationSnapshotRow {
	t.Helper()
	rows, err := s.db.QueryContext(ctx,
		`SELECT id,from_fact_id,relation_type,to_fact_id,provenance_json FROM fact_relations`)
	if err != nil {
		t.Fatalf("read relations: %v", err)
	}
	defer rows.Close()
	out := map[string]relationSnapshotRow{}
	for rows.Next() {
		var r relationSnapshotRow
		if err := rows.Scan(&r.ID, &r.FromFactID, &r.Type, &r.ToFactID, &r.Provenance); err != nil {
			t.Fatalf("scan relation: %v", err)
		}
		out[r.ID] = r
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate relations: %v", err)
	}
	return out
}

func readFactMap(t *testing.T, ctx context.Context, s *Store, ids []string) map[string]Fact {
	t.Helper()
	out := make(map[string]Fact, len(ids))
	for _, id := range ids {
		f, err := s.GetFact(ctx, id)
		if err != nil {
			t.Fatalf("get fact %s: %v", id, err)
		}
		out[id] = f
	}
	return out
}

func assertProvenancePresent(t *testing.T, label string, raw json.RawMessage) {
	t.Helper()
	if len(bytes.TrimSpace(raw)) == 0 {
		t.Fatalf("%s: provenance is empty", label)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("%s: provenance is not a JSON object: %v (%s)", label, err, raw)
	}
	if len(decoded) == 0 {
		t.Fatalf("%s: provenance object is empty", label)
	}
	if source, ok := decoded["source"].(string); !ok || source == "" {
		t.Fatalf("%s: provenance has no non-empty source: %s", label, raw)
	}
}

// TestV3SemanticPersistenceContract is the V3 base persistence proof for #87.
func TestV3SemanticPersistenceContract(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("open source store: %v", err)
	}
	defer s.Close()

	if version, err := s.SchemaVersion(ctx); err != nil || version != schemaVersion {
		t.Fatalf("source schema version=%d err=%v want=%d", version, err, schemaVersion)
	}

	// ---- Phase 1: persist the bounded semantic graph through the existing API.

	families := v3SemanticFamilies()
	for _, seed := range v3SeedFacts() {
		if err := s.PutFact(ctx, seed); err != nil {
			t.Fatalf("PutFact %s (%s): %v", seed.ID, seed.Type, err)
		}
	}
	// Goal Contract revision 1 becomes the first current truth.
	rev1 := v3ContractRevision("fact-goal-contract-rev1", 1, "v3 families persist through the v11 base")
	if err := s.ResolveCurrentFact(ctx, "goal_contract", contractSubjectKey, contractScope, rev1, []FactRelation{{
		ID: "rel-contract1-evidence", FromFactID: rev1.ID, Type: "supported_by",
		ToFactID: "fact-requirement-evidence-1", Provenance: prov("human-decision"),
	}}); err != nil {
		t.Fatalf("ResolveCurrentFact revision 1: %v", err)
	}

	// The current requirement is another current-truth family and is resolved the
	// same way, so the contract does not depend on a single special-cased kind.
	if err := s.ResolveCurrentFact(ctx, "current_requirement", requirementKey, contractScope, Fact{
		ID:               "fact-current-requirement-1",
		Type:             "current_requirement",
		Subject:          "current requirement survives round trip",
		Scope:            contractScope,
		Payload:          json.RawMessage(`{"statement":"prove persistence only"}`),
		Provenance:       prov("human-decision"),
		AuthorityContext: "accepted-product-authority",
	}, []FactRelation{{
		ID: "rel-requirement-evidence", FromFactID: "fact-current-requirement-1", Type: "supported_by",
		ToFactID: "fact-requirement-evidence-1", Provenance: prov("human-decision"),
	}}); err != nil {
		t.Fatalf("ResolveCurrentFact current requirement: %v", err)
	}

	t.Run("revision 1 is the first current truth", func(t *testing.T) {
		got, err := s.CurrentFact(ctx, "goal_contract", contractSubjectKey, contractScope)
		if err != nil {
			t.Fatalf("CurrentFact after revision 1: %v", err)
		}
		if got.ID != rev1.ID {
			t.Fatalf("current contract=%s want=%s", got.ID, rev1.ID)
		}
	})

	// Goal Contract revision 2 becomes the new current truth. Revision 1 must stay
	// in history: the pointer moves, the fact is never rewritten.
	rev2 := v3ContractRevision("fact-goal-contract-rev2", 2, "v3 families persist and restore through the v11 base")
	if err := s.ResolveCurrentFact(ctx, "goal_contract", contractSubjectKey, contractScope, rev2, []FactRelation{
		{ID: "rel-contract2-evidence", FromFactID: rev2.ID, Type: "supported_by",
			ToFactID: "fact-requirement-evidence-1", Provenance: prov("human-decision")},
		{ID: "rel-contract2-supersedes", FromFactID: rev2.ID, Type: "supersedes",
			ToFactID: rev1.ID, Provenance: prov("human-decision")},
	}); err != nil {
		t.Fatalf("ResolveCurrentFact revision 2: %v", err)
	}

	for _, rel := range v3Relations() {
		if err := s.AddFactRelation(ctx, rel.FactRelation); err != nil {
			t.Fatalf("AddFactRelation %s (%s): %v", rel.ID, rel.note, err)
		}
	}

	// ---- Phase 2: capture the source state that must survive the round trip.

	ids := make([]string, 0, len(families))
	for _, fam := range families {
		ids = append(ids, fam.ID)
	}
	before := readFactMap(t, ctx, s, ids)
	beforeRelations := readRelations(t, ctx, s)

	// v3Relations() plus the four relations resolved together with the current
	// truth transitions (contract rev1, current requirement, contract rev2 x2).
	if want := len(v3Relations()) + 4; len(beforeRelations) != want {
		t.Fatalf("source relation count=%d want=%d", len(beforeRelations), want)
	}

	t.Run("revision 2 is current and revision 1 remains readable", func(t *testing.T) {
		current, err := s.CurrentFact(ctx, "goal_contract", contractSubjectKey, contractScope)
		if err != nil {
			t.Fatalf("CurrentFact: %v", err)
		}
		if current.ID != rev2.ID {
			t.Fatalf("current contract=%s want=%s", current.ID, rev2.ID)
		}
		if current.PayloadDigest != before[rev2.ID].PayloadDigest {
			t.Fatalf("current contract digest=%s want=%s", current.PayloadDigest, before[rev2.ID].PayloadDigest)
		}

		hist, err := s.GetFact(ctx, rev1.ID)
		if err != nil {
			t.Fatalf("revision 1 not retrievable after revision 2 became current: %v", err)
		}
		if hist.ID != rev1.ID || hist.PayloadDigest == current.PayloadDigest {
			t.Fatalf("revision 1 was overwritten: id=%s digest=%s current_digest=%s",
				hist.ID, hist.PayloadDigest, current.PayloadDigest)
		}
		if !jsonEquivalent(hist.Payload, before[rev1.ID].Payload) {
			t.Fatalf("revision 1 payload changed: got=%s want=%s", hist.Payload, before[rev1.ID].Payload)
		}
	})

	// Every required family must be persisted with a valid provenance.
	for _, fam := range families {
		f := before[fam.ID]
		if f.Type != fam.Type {
			t.Fatalf("fact %s type=%s want=%s", fam.ID, f.Type, fam.Type)
		}
		if f.PayloadDigest != digestBytes(f.Payload) {
			t.Fatalf("fact %s persisted digest does not match its payload", fam.ID)
		}
		assertProvenancePresent(t, fam.ID+" provenance", f.Provenance)
	}
	for id, rel := range beforeRelations {
		assertProvenancePresent(t, "relation "+id+" provenance", rel.Provenance)
	}

	// ---- Phase 3: export and restore into a fresh store.

	var buf bytes.Buffer
	if err := s.ExportSnapshot(ctx, &buf); err != nil {
		t.Fatalf("ExportSnapshot: %v", err)
	}
	restored, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("open restored store: %v", err)
	}
	defer restored.Close()
	if err := restored.ImportSnapshot(ctx, bytes.NewReader(buf.Bytes())); err != nil {
		t.Fatalf("ImportSnapshot: %v", err)
	}

	// ---- Phase 4: verify the restored state item by item.

	t.Run("restore preserves identity, type, payload, digest and provenance", func(t *testing.T) {
		for _, id := range ids {
			want := before[id]
			got, err := restored.GetFact(ctx, id)
			if err != nil {
				t.Fatalf("restored GetFact %s: %v", id, err)
			}
			if got.ID != want.ID {
				t.Fatalf("restored identity=%s want=%s", got.ID, want.ID)
			}
			if got.Type != want.Type {
				t.Fatalf("restored %s type=%s want=%s", id, got.Type, want.Type)
			}
			if got.Subject != want.Subject {
				t.Fatalf("restored %s subject=%q want=%q", id, got.Subject, want.Subject)
			}
			if got.Scope != want.Scope {
				t.Fatalf("restored %s scope=%s want=%s", id, got.Scope, want.Scope)
			}
			if !jsonEquivalent(got.Payload, want.Payload) {
				t.Fatalf("restored %s payload=%s want=%s", id, got.Payload, want.Payload)
			}
			if got.PayloadDigest != want.PayloadDigest {
				t.Fatalf("restored %s payload digest=%s want=%s", id, got.PayloadDigest, want.PayloadDigest)
			}
			if got.PayloadDigest != digestBytes(got.Payload) {
				t.Fatalf("restored %s digest does not match restored payload", id)
			}
			if !jsonEquivalent(got.Provenance, want.Provenance) {
				t.Fatalf("restored %s provenance=%s want=%s", id, got.Provenance, want.Provenance)
			}
			assertProvenancePresent(t, "restored "+id+" provenance", got.Provenance)
		}
	})

	t.Run("restore preserves relations", func(t *testing.T) {
		after := readRelations(t, ctx, restored)
		if len(after) != len(beforeRelations) {
			t.Fatalf("restored relation count=%d want=%d", len(after), len(beforeRelations))
		}
		for id, want := range beforeRelations {
			got, ok := after[id]
			if !ok {
				t.Fatalf("relation %s missing after restore", id)
			}
			if got.FromFactID != want.FromFactID || got.Type != want.Type || got.ToFactID != want.ToFactID {
				t.Fatalf("relation %s restored=%s/%s/%s want=%s/%s/%s", id,
					got.FromFactID, got.Type, got.ToFactID, want.FromFactID, want.Type, want.ToFactID)
			}
			if !jsonEquivalent(got.Provenance, want.Provenance) {
				t.Fatalf("relation %s provenance=%s want=%s", id, got.Provenance, want.Provenance)
			}
		}
	})

	t.Run("restore preserves current truth pointer and revision history", func(t *testing.T) {
		current, err := restored.CurrentFact(ctx, "goal_contract", contractSubjectKey, contractScope)
		if err != nil {
			t.Fatalf("restored CurrentFact: %v", err)
		}
		if current.ID != rev2.ID {
			t.Fatalf("restored current contract=%s want=%s", current.ID, rev2.ID)
		}
		if current.PayloadDigest != before[rev2.ID].PayloadDigest {
			t.Fatalf("restored current digest=%s want=%s", current.PayloadDigest, before[rev2.ID].PayloadDigest)
		}

		hist, err := restored.GetFact(ctx, rev1.ID)
		if err != nil {
			t.Fatalf("restored revision 1 history missing: %v", err)
		}
		if !jsonEquivalent(hist.Payload, before[rev1.ID].Payload) {
			t.Fatalf("restored revision 1 payload=%s want=%s", hist.Payload, before[rev1.ID].Payload)
		}
		if hist.PayloadDigest != before[rev1.ID].PayloadDigest {
			t.Fatalf("restored revision 1 digest=%s want=%s", hist.PayloadDigest, before[rev1.ID].PayloadDigest)
		}

		req, err := restored.CurrentFact(ctx, "current_requirement", requirementKey, contractScope)
		if err != nil {
			t.Fatalf("restored current requirement: %v", err)
		}
		if req.ID != "fact-current-requirement-1" {
			t.Fatalf("restored current requirement=%s want=fact-current-requirement-1", req.ID)
		}
	})

	t.Run("restored store reports the same required semantic families", func(t *testing.T) {
		for _, fam := range families {
			got, err := restored.GetFact(ctx, fam.ID)
			if err != nil {
				t.Fatalf("restored family %s (%s) missing: %v", fam.ID, fam.Type, err)
			}
			if got.Type != fam.Type {
				t.Fatalf("restored family %s type=%s want=%s", fam.ID, got.Type, fam.Type)
			}
		}
	})
}
