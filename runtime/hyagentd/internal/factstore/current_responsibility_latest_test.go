package factstore

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestAcceptedDecisionSupersessionDoesNotRequireDerivationRule(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	first, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "provider",
		Dimension:   ResponsibilityOwnership,
		State:       ResponsibilityKnown,
		Value:       "enterprise",
		Provenance:  prov("accepted-architecture"),
	})
	if err != nil {
		t.Fatal(err)
	}

	v := first.Version
	changed, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID:       "provider",
		Dimension:         ResponsibilityOwnership,
		State:             ResponsibilityKnown,
		Value:             "hyagent",
		Provenance:        prov("human-decision"),
		SupersedesVersion: &v,
	})
	if err != nil {
		t.Fatalf("accepted decision supersession wrongly required derivation rule: %v", err)
	}
	if changed.Version != 2 || changed.Value != "hyagent" || changed.DerivationRuleID != "" {
		t.Fatalf("unexpected accepted supersession: %+v", changed)
	}
}

func TestStorageRejectsStaleCurrentResponsibility(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	first, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID: "provider",
		Dimension:   ResponsibilityOwnership,
		State:       ResponsibilityKnown,
		Value:       "enterprise",
		Provenance:  prov("accepted-architecture"),
	})
	if err != nil {
		t.Fatal(err)
	}
	v := first.Version
	second, err := s.SetResponsibility(ctx, ResponsibilityFact{
		ComponentID:       "provider",
		Dimension:         ResponsibilityOwnership,
		State:             ResponsibilityKnown,
		Value:             "hyagent",
		Provenance:        prov("human-decision"),
		SupersedesVersion: &v,
	})
	if err != nil {
		t.Fatal(err)
	}
	if second.Version != 2 {
		t.Fatalf("second version=%d", second.Version)
	}

	if _, err := s.db.ExecContext(ctx, `UPDATE responsibility_current SET current_version=? WHERE component_id=? AND dimension=?`,
		first.Version, "provider", string(ResponsibilityOwnership)); err == nil {
		t.Fatal("storage allowed current responsibility rollback to stale accepted version")
	}
	current, err := s.CurrentResponsibility(ctx, "provider", ResponsibilityOwnership)
	if err != nil || current.Version != second.Version {
		t.Fatalf("current responsibility changed after rejected rollback: %+v err=%v", current, err)
	}
}

func TestSnapshotRejectsStaleCurrentResponsibilityAtomically(t *testing.T) {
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
				Provenance:        json.RawMessage(`{"source":"human-decision","basis_kind":"accepted_decision"}`),
				SupersedesVersion: int64Ptr(1),
			},
		},
		ResponsibilityCurrent: []ResponsibilityCurrentRef{{
			ComponentID: "provider", Dimension: ResponsibilityOwnership, Version: 1,
		}},
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(snap); err != nil {
		t.Fatal(err)
	}
	if err := s.ImportSnapshot(ctx, &buf); err == nil {
		t.Fatal("snapshot rolled current responsibility back to stale accepted version")
	}
	history, err := s.ResponsibilityHistory(ctx, "provider", ResponsibilityOwnership)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 0 {
		t.Fatalf("failed stale-current snapshot import leaked history: %+v", history)
	}
}

func TestForwardMigrationV8ToV9RejectsStaleCurrentResponsibility(t *testing.T) {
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
	prepareSchemaVersion(t, ctx, db, 8)

	accepted := []byte(`{"source":"accepted-architecture","basis_kind":"accepted_fact"}`)
	decision := []byte(`{"source":"human-decision","basis_kind":"accepted_decision"}`)
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,recorded_at
	) VALUES(?,?,?,?,?,?,?,?)`, "legacy-provider", "ownership", 1, "KNOWN", "enterprise", accepted, "", nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
	) VALUES(?,?,?,?,?,?,?,?,?)`, "legacy-provider", "ownership", 2, "KNOWN", "hyagent", decision, "", 1, nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_current(component_id,dimension,current_version) VALUES(?,?,?)`,
		"legacy-provider", "ownership", 1); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	if s, err := Open(ctx, root); err == nil {
		s.Close()
		t.Fatal("v9 migration accepted stale current responsibility")
	}
	assertSchemaVersion(t, ctx, stateDir, 8)
}
