package factstore

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestSnapshotCannotProjectConflictAsCurrentResponsibility(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	snap := Snapshot{
		SchemaVersion: schemaVersion,
		ResponsibilityFacts: []ResponsibilityFact{
			{
				ComponentID: "provider",
				Dimension:   ResponsibilityOwnership,
				Version:     1,
				State:       ResponsibilityKnown,
				Value:       "enterprise",
				Provenance:  json.RawMessage(`{"source":"accepted-architecture","basis_kind":"accepted_fact"}`),
			},
			{
				ComponentID:       "provider",
				Dimension:         ResponsibilityOwnership,
				Version:           2,
				State:             ResponsibilityConflict,
				Value:             "hyagent",
				Provenance:        json.RawMessage(`{"source":"llm-guess","basis_kind":"candidate"}`),
				SupersedesVersion: int64Ptr(1),
			},
		},
		ResponsibilityCurrent: []ResponsibilityCurrentRef{{
			ComponentID: "provider",
			Dimension:   ResponsibilityOwnership,
			Version:     2,
		}},
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(snap); err != nil {
		t.Fatal(err)
	}
	if err := s.ImportSnapshot(ctx, &buf); err == nil {
		t.Fatal("snapshot projected CONFLICT into current responsibility")
	}
	history, err := s.ResponsibilityHistory(ctx, "provider", ResponsibilityOwnership)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 0 {
		t.Fatalf("failed snapshot import was not atomic: %+v", history)
	}
}

func TestSnapshotRejectsFactWithoutProvenance(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	payload := json.RawMessage(`{"value":1}`)
	snap := Snapshot{
		SchemaVersion: schemaVersion,
		Facts: []Fact{{
			ID:            "fact-without-prov",
			Type:          "test",
			Subject:       "traceability",
			Payload:       payload,
			PayloadDigest: digestBytes(payload),
		}},
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(snap); err != nil {
		t.Fatal(err)
	}
	if err := s.ImportSnapshot(ctx, &buf); err == nil {
		t.Fatal("snapshot imported fact without provenance")
	}
	if n, err := s.CountFacts(ctx); err != nil || n != 0 {
		t.Fatalf("failed import leaked facts: count=%d err=%v", n, err)
	}
}

func int64Ptr(v int64) *int64 { return &v }
