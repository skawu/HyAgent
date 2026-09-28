package factstore

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
)

func TestResolveCurrentFactIsAtomic(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if err := s.PutFact(ctx, Fact{
		ID: "evidence-1", Type: "requirement_evidence", Subject: "raw human evidence",
		Payload: json.RawMessage(`{"text":"keep history"}`), Provenance: prov("human"),
	}); err != nil {
		t.Fatal(err)
	}

	current := Fact{
		ID: "requirement-1", Type: "current_requirement", Subject: "history must be preserved",
		Scope: "product", Payload: json.RawMessage(`{"statement":"history must be preserved"}`),
		Provenance: prov("owner-resolution"), AuthorityContext: "accepted-product-authority",
	}
	if err := s.ResolveCurrentFact(ctx, "current_requirement", "REQ-HISTORY", "product", current, []FactRelation{{
		ID: "rel-1", FromFactID: current.ID, Type: "supported_by", ToFactID: "evidence-1", Provenance: prov("resolution"),
	}}); err != nil {
		t.Fatal(err)
	}
	got, err := s.CurrentFact(ctx, "current_requirement", "REQ-HISTORY", "product")
	if err != nil || got.ID != current.ID {
		t.Fatalf("current=%+v err=%v", got, err)
	}

	// The next resolution contains a relation to missing Evidence. The new fact,
	// relation and current pointer must all roll back together.
	bad := Fact{
		ID: "requirement-2", Type: "current_requirement", Subject: "bad candidate",
		Scope: "product", Payload: json.RawMessage(`{"statement":"bad"}`), Provenance: prov("owner-resolution"),
	}
	err = s.ResolveCurrentFact(ctx, "current_requirement", "REQ-HISTORY", "product", bad, []FactRelation{{
		ID: "rel-bad", FromFactID: bad.ID, Type: "supported_by", ToFactID: "missing-evidence", Provenance: prov("resolution"),
	}})
	if err == nil {
		t.Fatal("expected invalid relation to fail atomic resolution")
	}
	if _, err := s.GetFact(ctx, bad.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("rolled back candidate became visible: %v", err)
	}
	got, err = s.CurrentFact(ctx, "current_requirement", "REQ-HISTORY", "product")
	if err != nil || got.ID != current.ID {
		t.Fatalf("current pointer changed after rollback: %+v err=%v", got, err)
	}
}

func TestSnapshotRestoresCurrentTruthPointer(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if err := s.PutFact(ctx, Fact{
		ID: "evidence-current-1", Type: "requirement_evidence", Subject: "current truth evidence",
		Payload: json.RawMessage(`{"text":"current truth must survive export"}`), Provenance: prov("human"),
	}); err != nil {
		t.Fatal(err)
	}
	current := Fact{
		ID: "requirement-current-1", Type: "current_requirement", Subject: "current truth survives export",
		Scope: "product", Payload: json.RawMessage(`{"statement":"survive export/import"}`),
		Provenance: prov("owner-resolution"),
	}
	if err := s.ResolveCurrentFact(ctx, "current_requirement", "REQ-CURRENT", "product", current, []FactRelation{{
		ID: "rel-current-1", FromFactID: current.ID, Type: "supported_by", ToFactID: "evidence-current-1", Provenance: prov("resolution"),
	}}); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := s.ExportSnapshot(ctx, &buf); err != nil {
		t.Fatal(err)
	}

	restored, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if err := restored.ImportSnapshot(ctx, bytes.NewReader(buf.Bytes())); err != nil {
		t.Fatal(err)
	}
	got, err := restored.CurrentFact(ctx, "current_requirement", "REQ-CURRENT", "product")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != current.ID || got.Subject != current.Subject {
		t.Fatalf("restored current truth=%+v want id=%s subject=%s", got, current.ID, current.Subject)
	}
}
