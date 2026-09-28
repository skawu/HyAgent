package factstore

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestCoreSemanticFactKindsRoundTrip(t *testing.T) {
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
}
