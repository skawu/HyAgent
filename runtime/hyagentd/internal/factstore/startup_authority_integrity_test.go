package factstore

import (
	"context"
	"testing"
)

func TestOpenRejectsCorruptedAcceptedResponsibilityBasis(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	s, err := Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "provider",
		Dimension:   ResponsibilityOwnership,
		State:       ResponsibilityKnown,
		Value:       "enterprise",
		Provenance:  prov("accepted-architecture"),
	}); err != nil {
		s.Close()
		t.Fatal(err)
	}

	// Simulate lower-level tampering after bypassing append-only protection.
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER responsibility_facts_append_only_update`); err != nil {
		s.Close()
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE responsibility_facts
		SET provenance_json=? WHERE component_id=? AND dimension=? AND version=1`,
		[]byte(`{"source":"llm-guess","basis_kind":"candidate"}`),
		"provider", string(ResponsibilityOwnership)); err != nil {
		s.Close()
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	if reopened, err := Open(ctx, root); err == nil {
		reopened.Close()
		t.Fatal("store reopened responsibility history with corrupted accepted authority basis")
	}
}
