package factstore

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestFactRelationRequiresProvenance(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	for _, f := range []Fact{
		{ID: "a", Type: "evidence", Subject: "a", Payload: json.RawMessage(`{}`), Provenance: prov("human")},
		{ID: "b", Type: "requirement", Subject: "b", Payload: json.RawMessage(`{}`), Provenance: prov("human")},
	} {
		if err := s.PutFact(ctx, f); err != nil {
			t.Fatal(err)
		}
	}

	if err := s.AddFactRelation(ctx, FactRelation{ID: "r1", FromFactID: "b", Type: "supported_by", ToFactID: "a"}); !errors.Is(err, ErrMissingProvenance) {
		t.Fatalf("expected missing provenance rejection, got %v", err)
	}

	if _, err := s.db.ExecContext(ctx, `INSERT INTO fact_relations(id,from_fact_id,relation_type,to_fact_id,provenance_json,recorded_at) VALUES(?,?,?,?,?,?)`,
		"r2", "b", "supported_by", "a", []byte(`[]`), nowText()); err == nil {
		t.Fatal("storage trigger allowed fact relation without provenance")
	}
}

func TestRelationFactRequiresProvenanceAtStorageLayer(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if err := s.PutRelationFact(ctx, RelationFact{ID: "rf1", ComponentID: "provider", Type: "available", Value: json.RawMessage(`{"available":true}`)}); !errors.Is(err, ErrMissingProvenance) {
		t.Fatalf("expected missing provenance rejection, got %v", err)
	}

	if _, err := s.db.ExecContext(ctx, `INSERT INTO relation_facts(id,component_id,relation_type,target_id,value_json,provenance_json,recorded_at) VALUES(?,?,?,?,?,?,?)`,
		"rf2", "provider", "available", "", []byte(`{"available":true}`), []byte(`{}`), nowText()); err == nil {
		t.Fatal("storage trigger allowed relation fact without provenance")
	}
}
