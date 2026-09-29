package factstore

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestCoreSemanticFactKindsAndRelationsRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	facts := []Fact{
		{ID: "workspace-1", Type: "workspace", Subject: "workspace", Payload: json.RawMessage(`{"name":"demo"}`), Provenance: prov("bootstrap")},
		{ID: "product-1", Type: "product", Subject: "product", Payload: json.RawMessage(`{"name":"HyAgent"}`), Provenance: prov("accepted-product")},
		{ID: "evidence-1", Type: "requirement_evidence", Subject: "human evidence", Payload: json.RawMessage(`{"text":"deliver outcome"}`), Provenance: prov("human")},
		{ID: "requirement-1", Type: "current_requirement", Subject: "current requirement", Payload: json.RawMessage(`{"statement":"deliver outcome"}`), Provenance: prov("owner-analysis")},
		{ID: "goal-1", Type: "goal", Subject: "goal", Payload: json.RawMessage(`{"state":"active"}`), Provenance: prov("goal-authority")},
		{ID: "outcome-1", Type: "product_outcome", Subject: "outcome", Payload: json.RawMessage(`{"state":"pending"}`), Provenance: prov("goal-plan")},
		{ID: "execution-1", Type: "execution", Subject: "execution", Payload: json.RawMessage(`{"state":"running"}`), Provenance: prov("runtime")},
		{ID: "result-1", Type: "result", Subject: "result", Payload: json.RawMessage(`{"status":"reported"}`), Provenance: prov("executor")},
		{ID: "validation-1", Type: "evidence", Subject: "validation evidence", Payload: json.RawMessage(`{"proof":"test"}`), Provenance: prov("validator")},
	}
	for _, f := range facts {
		if err := s.PutFact(ctx, f); err != nil {
			t.Fatalf("put %s: %v", f.Type, err)
		}
	}

	relations := []FactRelation{
		{ID: "rel-workspace-product", FromFactID: "workspace-1", Type: "contains", ToFactID: "product-1", Provenance: prov("product-model")},
		{ID: "rel-requirement-evidence", FromFactID: "requirement-1", Type: "supported_by", ToFactID: "evidence-1", Provenance: prov("owner-analysis")},
		{ID: "rel-product-requirement", FromFactID: "product-1", Type: "has_requirement", ToFactID: "requirement-1", Provenance: prov("product-model")},
		{ID: "rel-product-goal", FromFactID: "product-1", Type: "has_goal", ToFactID: "goal-1", Provenance: prov("goal-authority")},
		{ID: "rel-goal-outcome", FromFactID: "goal-1", Type: "targets", ToFactID: "outcome-1", Provenance: prov("goal-plan")},
		{ID: "rel-execution-goal", FromFactID: "execution-1", Type: "executes_for", ToFactID: "goal-1", Provenance: prov("runtime")},
		{ID: "rel-result-execution", FromFactID: "result-1", Type: "produced_by", ToFactID: "execution-1", Provenance: prov("executor")},
		{ID: "rel-validation-result", FromFactID: "validation-1", Type: "validates", ToFactID: "result-1", Provenance: prov("validator")},
	}
	for _, r := range relations {
		if err := s.AddFactRelation(ctx, r); err != nil {
			t.Fatalf("add relation %s: %v", r.ID, err)
		}
	}

	var snapshot bytes.Buffer
	if err := s.ExportSnapshot(ctx, &snapshot); err != nil {
		t.Fatal(err)
	}
	restored, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if err := restored.ImportSnapshot(ctx, bytes.NewReader(snapshot.Bytes())); err != nil {
		t.Fatal(err)
	}
	for _, want := range facts {
		got, err := restored.GetFact(ctx, want.ID)
		if err != nil {
			t.Fatalf("restore %s: %v", want.ID, err)
		}
		if got.Type != want.Type || got.Subject != want.Subject || got.PayloadDigest == "" {
			t.Fatalf("restore %s got=%+v", want.ID, got)
		}
	}
	var relationCount int
	if err := restored.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM fact_relations`).Scan(&relationCount); err != nil {
		t.Fatal(err)
	}
	if relationCount != len(relations) {
		t.Fatalf("restored relation count=%d want=%d", relationCount, len(relations))
	}
}
