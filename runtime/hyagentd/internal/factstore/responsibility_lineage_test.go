package factstore

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestResponsibilityUnknownCannotCarryResolvedValue(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	_, err = s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "provider",
		Dimension:   ResponsibilityResourceOwner,
		State:       ResponsibilityUnknown,
		Value:       "hyagent",
		Provenance:  prov("unresolved"),
	})
	if !errors.Is(err, ErrInvalidResponsibility) {
		t.Fatalf("valued UNKNOWN responsibility accepted: %v", err)
	}
	if _, err := s.CurrentResponsibility(ctx, "provider", ResponsibilityResourceOwner); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("invalid UNKNOWN became current: %v", err)
	}
}

func TestStorageRejectsInvalidResponsibilityStateValueAndLineage(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	acceptedProv := []byte(`{"source":"accepted-architecture","basis_kind":"accepted_fact"}`)
	candidateProv := []byte(`{"source":"llm-guess","basis_kind":"candidate"}`)

	if _, err := s.db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,recorded_at
	) VALUES(?,?,?,?,?,?,?,?)`, "provider-a", "ownership", 1, "UNKNOWN", "hyagent", candidateProv, "", nowText()); err == nil {
		t.Fatal("storage accepted UNKNOWN responsibility with resolved value")
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,recorded_at
	) VALUES(?,?,?,?,?,?,?,?)`, "provider-b", "ownership", 1, "CONFLICT", "hyagent", candidateProv, "", nowText()); err == nil {
		t.Fatal("storage accepted CONFLICT as first responsibility fact")
	}

	if _, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "provider-c", Dimension: ResponsibilityOwnership,
		State: ResponsibilityKnown, Value: "enterprise", Provenance: prov("accepted-architecture"),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
	) VALUES(?,?,?,?,?,?,?,?,?)`, "provider-c", "ownership", 2, "KNOWN", "hyagent", acceptedProv, "accepted-decision", 99, nowText()); err == nil {
		t.Fatal("storage accepted supersedes_version pointing to non-existent history")
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
	) VALUES(?,?,?,?,?,?,?,?,?)`, "provider-c", "ownership", 3, "KNOWN", "hyagent", acceptedProv, "accepted-decision", 1, nowText()); err == nil {
		t.Fatal("storage accepted responsibility history with version gap")
	}
}

func TestSnapshotRejectsBrokenResponsibilityLineageAtomically(t *testing.T) {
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
				ComponentID: "provider", Dimension: ResponsibilityOwnership, Version: 1,
				State: ResponsibilityKnown, Value: "enterprise",
				Provenance: json.RawMessage(`{"source":"accepted-architecture","basis_kind":"accepted_fact"}`),
			},
			{
				ComponentID: "provider", Dimension: ResponsibilityOwnership, Version: 2,
				State: ResponsibilityKnown, Value: "hyagent",
				Provenance:       json.RawMessage(`{"source":"human-decision","basis_kind":"accepted_decision"}`),
				DerivationRuleID: "accepted-decision", SupersedesVersion: int64Ptr(99),
			},
		},
		ResponsibilityCurrent: []ResponsibilityCurrentRef{{
			ComponentID: "provider", Dimension: ResponsibilityOwnership, Version: 2,
		}},
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(snap); err != nil {
		t.Fatal(err)
	}
	if err := s.ImportSnapshot(ctx, &buf); err == nil {
		t.Fatal("snapshot imported broken responsibility lineage")
	}
	history, err := s.ResponsibilityHistory(ctx, "provider", ResponsibilityOwnership)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 0 {
		t.Fatalf("failed snapshot import leaked responsibility history: %+v", history)
	}
}

func TestForwardMigrationV7ToV8RejectsBrokenResponsibilityLineage(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	stateDir := filepath.Join(root, ".agents", "state")
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(stateDir, "hyagent.db"))
	if err != nil {
		t.Fatal(err)
	}
	prepareSchemaVersion(t, ctx, db, 6)
	if _, err := db.ExecContext(ctx, migrationV7); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(7,?)`, nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	acceptedProv := []byte(`{"source":"accepted-architecture","basis_kind":"accepted_fact"}`)
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,recorded_at
	) VALUES(?,?,?,?,?,?,?,?)`, "legacy-provider", "ownership", 1, "KNOWN", "enterprise", acceptedProv, "", nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
	) VALUES(?,?,?,?,?,?,?,?,?)`, "legacy-provider", "ownership", 2, "KNOWN", "hyagent", acceptedProv, "accepted-decision", 99, nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	if s, err := Open(ctx, root); err == nil {
		s.Close()
		t.Fatal("v8 migration accepted broken legacy responsibility lineage")
	}
	assertSchemaVersion(t, ctx, stateDir, 7)
}
