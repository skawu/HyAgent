package factstore

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestStructuredFactCannotBecomeKnownResponsibilityWithoutRule(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	_, err = s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "local-provider",
		Dimension:   ResponsibilityOwnership,
		State:       ResponsibilityKnown,
		Value:       "hyagent",
		Provenance:  prov("runtime-observation"),
	})
	if err == nil {
		t.Fatal("structured observation silently became KNOWN responsibility without derivation rule")
	}

	resolved, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID:      "managed-tool",
		Dimension:        ResponsibilityLifecycleOwner,
		State:            ResponsibilityKnown,
		Value:            "hyagent",
		Provenance:       prov("runtime-observation"),
		DerivationRuleID: "configured-managed-by-hyagent",
	})
	if err != nil {
		t.Fatalf("qualified structured responsibility rejected: %v", err)
	}
	if resolved.Value != "hyagent" {
		t.Fatalf("resolved=%+v", resolved)
	}
}

func TestSnapshotImportRejectsUnqualifiedResponsibilityBasis(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	snap := Snapshot{
		SchemaVersion: schemaVersion,
		ResponsibilityFacts: []ResponsibilityFact{{
			ComponentID: "candidate-provider",
			Dimension:   ResponsibilityOwnership,
			Version:     1,
			State:       ResponsibilityKnown,
			Value:       "hyagent",
			Provenance:  json.RawMessage(`{"source":"llm-guess","basis_kind":"candidate"}`),
		}},
		ResponsibilityCurrent: []ResponsibilityCurrentRef{{
			ComponentID: "candidate-provider",
			Dimension:   ResponsibilityOwnership,
			Version:     1,
		}},
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(snap); err != nil {
		t.Fatal(err)
	}
	if err := s.ImportSnapshot(ctx, &buf); err == nil {
		t.Fatal("snapshot import bypassed responsibility basis invariant")
	}
	history, err := s.ResponsibilityHistory(ctx, "candidate-provider", ResponsibilityOwnership)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 0 {
		t.Fatalf("invalid imported responsibility leaked into store: %+v", history)
	}
}
