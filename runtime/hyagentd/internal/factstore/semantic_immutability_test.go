package factstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
)

func TestCurrentTruthProjectionRejectsMismatchAndAllowsEvolution(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	bad := Fact{
		ID: "raw-1", Type: "requirement_evidence", Subject: "raw", Scope: "product",
		Payload: json.RawMessage(`{"text":"raw"}`), Provenance: prov("human"),
	}
	if err := s.ResolveCurrentFact(ctx, "current_requirement", "REQ-1", "product", bad, nil); !errors.Is(err, ErrCurrentProjectionMismatch) {
		t.Fatalf("expected projection mismatch, got %v", err)
	}
	if _, err := s.GetFact(ctx, bad.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("mismatched current fact leaked into history: %v", err)
	}

	first := Fact{
		ID: "req-1-v1", Type: "current_requirement", Subject: "v1", Scope: "product",
		Payload: json.RawMessage(`{"version":1}`), Provenance: prov("accepted-architecture"),
	}
	if err := s.ResolveCurrentFact(ctx, "current_requirement", "REQ-1", "product", first, nil); err != nil {
		t.Fatal(err)
	}
	second := Fact{
		ID: "req-1-v2", Type: "current_requirement", Subject: "v2", Scope: "product",
		Payload: json.RawMessage(`{"version":2}`), Provenance: prov("human-decision"),
	}
	if err := s.ResolveCurrentFact(ctx, "current_requirement", "REQ-1", "product", second, nil); err != nil {
		t.Fatalf("valid current truth evolution rejected: %v", err)
	}
	got, err := s.CurrentFact(ctx, "current_requirement", "REQ-1", "product")
	if err != nil || got.ID != second.ID {
		t.Fatalf("current truth=%+v err=%v", got, err)
	}
	if _, err := s.GetFact(ctx, first.ID); err != nil {
		t.Fatalf("previous current fact history lost: %v", err)
	}
}

func TestStorageRejectsInvalidCurrentProjectionAndPointerMutation(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	f := Fact{ID: "evidence-1", Type: "requirement_evidence", Subject: "evidence", Scope: "product", Payload: json.RawMessage(`{}`), Provenance: prov("human")}
	if err := s.PutFact(ctx, f); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO current_facts(kind,subject_key,scope,fact_id,updated_at) VALUES(?,?,?,?,?)`,
		"current_requirement", "REQ-X", "product", f.ID, nowText()); err == nil {
		t.Fatal("storage accepted current pointer to mismatched fact type")
	}

	current := Fact{ID: "req-x", Type: "current_requirement", Subject: "current", Scope: "product", Payload: json.RawMessage(`{}`), Provenance: prov("human-decision")}
	if err := s.ResolveCurrentFact(ctx, "current_requirement", "REQ-X", "product", current, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE current_facts SET subject_key='REQ-Y' WHERE kind='current_requirement' AND subject_key='REQ-X' AND scope='product'`); err == nil {
		t.Fatal("storage allowed current pointer identity mutation")
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM current_facts WHERE kind='current_requirement' AND subject_key='REQ-X' AND scope='product'`); err == nil {
		t.Fatal("storage allowed current pointer deletion")
	}
}

func TestHistoricalSemanticTablesAreAppendOnly(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	for _, f := range []Fact{
		{ID: "fact-a", Type: "evidence", Subject: "a", Payload: json.RawMessage(`{}`), Provenance: prov("human")},
		{ID: "fact-b", Type: "requirement", Subject: "b", Payload: json.RawMessage(`{}`), Provenance: prov("human")},
	} {
		if err := s.PutFact(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.AddFactRelation(ctx, FactRelation{ID: "fr-1", FromFactID: "fact-b", Type: "supported_by", ToFactID: "fact-a", Provenance: prov("owner-analysis")}); err != nil {
		t.Fatal(err)
	}
	if err := s.PutRelationFact(ctx, RelationFact{ID: "rf-1", ComponentID: "provider", Type: "available", Value: json.RawMessage(`{"available":true}`), Provenance: prov("probe")}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetResponsibility(ctx, ResponsibilityFact{ComponentID: "provider", Dimension: ResponsibilityResourceOwner, State: ResponsibilityUnknown, Provenance: prov("unresolved")}); err != nil {
		t.Fatal(err)
	}

	for name, statement := range map[string]string{
		"fact update":              `UPDATE facts SET subject='changed' WHERE id='fact-a'`,
		"fact delete":              `DELETE FROM facts WHERE id='fact-a'`,
		"fact relation update":     `UPDATE fact_relations SET relation_type='changed' WHERE id='fr-1'`,
		"fact relation delete":     `DELETE FROM fact_relations WHERE id='fr-1'`,
		"relation fact update":     `UPDATE relation_facts SET relation_type='changed' WHERE id='rf-1'`,
		"relation fact delete":     `DELETE FROM relation_facts WHERE id='rf-1'`,
		"responsibility update":    `UPDATE responsibility_facts SET value='changed' WHERE component_id='provider'`,
		"responsibility delete":    `DELETE FROM responsibility_facts WHERE component_id='provider'`,
		"current responsibility del": `DELETE FROM responsibility_current WHERE component_id='provider'`,
	} {
		if _, err := s.db.ExecContext(ctx, statement); err == nil {
			t.Fatalf("storage allowed %s", name)
		}
	}
}

func TestSnapshotCannotProjectEvidenceAsCurrentRequirement(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	payload := json.RawMessage(`{"text":"raw"}`)
	snap := Snapshot{
		SchemaVersion: schemaVersion,
		Facts: []Fact{{
			ID: "raw-snapshot", Type: "requirement_evidence", Subject: "raw", Scope: "product",
			Payload: payload, PayloadDigest: digestBytes(payload), Provenance: prov("human"),
		}},
		CurrentFacts: []CurrentFactRef{{Kind: "current_requirement", SubjectKey: "REQ-S", Scope: "product", FactID: "raw-snapshot"}},
	}
	data, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ImportSnapshot(ctx, bytesNewReader(data)); err == nil {
		t.Fatal("snapshot import accepted mismatched current projection")
	}
	count, err := s.CountFacts(ctx)
	if err != nil || count != 0 {
		t.Fatalf("failed snapshot import leaked partial facts: count=%d err=%v", count, err)
	}
}

// bytesNewReader keeps the test body focused without adding another package-wide helper.
func bytesNewReader(data []byte) *bytes.Reader { return bytes.NewReader(data) }
