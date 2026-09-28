package factstore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestKnownToUnknownRequiresExplicitAcceptedSupersession(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	current, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "provider", Dimension: ResponsibilityOwnership,
		State: ResponsibilityKnown, Value: "enterprise", Provenance: prov("accepted-architecture"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "provider", Dimension: ResponsibilityOwnership,
		State: ResponsibilityUnknown, Provenance: prov("human-decision"),
	}); !errors.Is(err, ErrSupersessionNotExplicit) {
		t.Fatalf("KNOWN->UNKNOWN without explicit supersession was not rejected: %v", err)
	}

	v := current.Version
	if _, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "provider", Dimension: ResponsibilityOwnership,
		State: ResponsibilityUnknown, Provenance: prov("llm-guess"), SupersedesVersion: &v,
	}); !errors.Is(err, ErrUnqualifiedResponsibilityBasis) {
		t.Fatalf("candidate UNKNOWN retraction was not rejected by authority basis: %v", err)
	}
	stillCurrent, err := s.CurrentResponsibility(ctx, "provider", ResponsibilityOwnership)
	if err != nil || stillCurrent.Version != current.Version || stillCurrent.State != ResponsibilityKnown {
		t.Fatalf("rejected retraction changed current truth: %+v err=%v", stillCurrent, err)
	}

	retracted, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "provider", Dimension: ResponsibilityOwnership,
		State: ResponsibilityUnknown, Provenance: prov("human-decision"), SupersedesVersion: &v,
	})
	if err != nil {
		t.Fatalf("accepted UNKNOWN retraction rejected: %v", err)
	}
	if retracted.State != ResponsibilityUnknown || retracted.Version != 2 || retracted.Value != "" {
		t.Fatalf("unexpected retraction result: %+v", retracted)
	}
}

func TestSnapshotRejectsMissingCurrentResponsibility(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	snap := Snapshot{
		SchemaVersion: schemaVersion,
		ResponsibilityFacts: []ResponsibilityFact{{
			ComponentID: "provider", Dimension: ResponsibilityOwnership, Version: 1,
			State: ResponsibilityKnown, Value: "enterprise",
			Provenance: json.RawMessage(`{"source":"accepted-architecture","basis_kind":"accepted_fact"}`),
		}},
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(snap); err != nil {
		t.Fatal(err)
	}
	if err := s.ImportSnapshot(ctx, &buf); err == nil {
		t.Fatal("snapshot with responsibility history but no current projection was accepted")
	}
	history, err := s.ResponsibilityHistory(ctx, "provider", ResponsibilityOwnership)
	if err != nil || len(history) != 0 {
		t.Fatalf("failed snapshot import leaked responsibility history: %+v err=%v", history, err)
	}
}

func TestConflictRetryIgnoresProvenanceObjectKeyOrder(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if _, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "provider", Dimension: ResponsibilityOwnership,
		State: ResponsibilityKnown, Value: "enterprise", Provenance: prov("accepted-architecture"),
	}); err != nil {
		t.Fatal(err)
	}

	first := ResponsibilityFact{
		ComponentID: "provider", Dimension: ResponsibilityOwnership,
		State: ResponsibilityKnown, Value: "hyagent",
		Provenance: json.RawMessage(`{"source":"llm-guess","basis_kind":"candidate","detail":"same"}`),
	}
	second := ResponsibilityFact{
		ComponentID: "provider", Dimension: ResponsibilityOwnership,
		State: ResponsibilityKnown, Value: "hyagent",
		Provenance: json.RawMessage(`{"detail":"same","basis_kind":"candidate","source":"llm-guess"}`),
	}
	if _, err := s.SetResponsibility(ctx, first); !errors.Is(err, ErrSupersessionNotExplicit) {
		t.Fatalf("first candidate result=%v", err)
	}
	if _, err := s.SetResponsibility(ctx, second); !errors.Is(err, ErrSupersessionNotExplicit) {
		t.Fatalf("reordered equivalent candidate result=%v", err)
	}
	history, err := s.ResponsibilityHistory(ctx, "provider", ResponsibilityOwnership)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 {
		t.Fatalf("equivalent provenance ordering manufactured duplicate conflict history: %+v", history)
	}
}

func TestForwardMigrationV9ToV10RejectsUnqualifiedUnknownRetraction(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, stateDir := openLegacyDB(t, ctx, root, 9)
	accepted := []byte(`{"source":"accepted-architecture","basis_kind":"accepted_fact"}`)
	candidate := []byte(`{"source":"llm-guess","basis_kind":"candidate"}`)
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,recorded_at
	) VALUES(?,?,?,?,?,?,?,?)`, "legacy-provider", "ownership", 1, "KNOWN", "enterprise", accepted, "", nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
	) VALUES(?,?,?,?,?,?,?,?,?)`, "legacy-provider", "ownership", 2, "UNKNOWN", "", candidate, "", 1, nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_current(component_id,dimension,current_version) VALUES(?,?,?)`,
		"legacy-provider", "ownership", 2); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	if reopened, err := Open(ctx, root); err == nil {
		reopened.Close()
		t.Fatal("v10 migration accepted unqualified UNKNOWN retraction")
	}
	assertSchemaVersion(t, ctx, stateDir, 9)
}

func TestOpenRejectsResponsibilityHistoryWithoutCurrentProjection(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	s, err := Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	accepted := []byte(`{"source":"accepted-architecture","basis_kind":"accepted_fact"}`)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,recorded_at
	) VALUES(?,?,?,?,?,?,?,?)`, "manual-provider", "ownership", 1, "KNOWN", "enterprise", accepted, "", nowText()); err != nil {
		s.Close()
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if reopened, err := Open(ctx, root); err == nil {
		reopened.Close()
		t.Fatal("store reopened responsibility history without current projection")
	}
}

func TestGetFactRejectsPayloadDigestMismatch(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	f := Fact{ID: "fact-1", Type: "evidence", Subject: "immutable", Payload: json.RawMessage(`{"value":1}`), Provenance: prov("human")}
	if err := s.PutFact(ctx, f); err != nil {
		t.Fatal(err)
	}
	// Simulate lower-level corruption after bypassing the append-only trigger.
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER facts_append_only_update`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE facts SET payload_json=? WHERE id=?`, []byte(`{"value":2}`), f.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetFact(ctx, f.ID); err == nil {
		t.Fatal("GetFact returned corrupted payload without digest failure")
	}
}
