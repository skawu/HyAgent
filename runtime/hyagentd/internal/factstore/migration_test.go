package factstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func prepareSchemaVersion(t *testing.T, ctx context.Context, db *sql.DB, version int) {
	t.Helper()
	if _, err := db.ExecContext(ctx, migrationV1); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(1,?)`, nowText()); err != nil {
		t.Fatal(err)
	}
	if version >= 2 {
		if _, err := db.ExecContext(ctx, migrationV2); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(2,?)`, nowText()); err != nil {
			t.Fatal(err)
		}
	}
	if version >= 3 {
		if _, err := db.ExecContext(ctx, migrationV3); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(3,?)`, nowText()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestForwardMigrationV1ToV4PreservesFacts(t *testing.T) {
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
	prepareSchemaVersion(t, ctx, db, 1)
	payload := []byte(`{"text":"v1 fact survives"}`)
	if _, err := db.ExecContext(ctx, `INSERT INTO facts(
		id,fact_type,subject,recorded_at,payload_json,payload_digest,provenance_json
	) VALUES(?,?,?,?,?,?,?)`,
		"v1-fact", "requirement_evidence", "v1 evidence", nowText(), payload, digestBytes(payload), []byte(`{"source":"migration-test"}`)); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	s, err := Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	version, err := s.SchemaVersion(ctx)
	if err != nil || version != 4 {
		t.Fatalf("schema after migration=%d err=%v", version, err)
	}
	got, err := s.GetFact(ctx, "v1-fact")
	if err != nil {
		t.Fatalf("v1 fact lost during migration: %v", err)
	}
	var decoded map[string]string
	if err := json.Unmarshal(got.Payload, &decoded); err != nil || decoded["text"] != "v1 fact survives" {
		t.Fatalf("v1 payload after migration=%s err=%v", got.Payload, err)
	}
	var table string
	if err := s.db.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type='table' AND name='current_facts'`).Scan(&table); err != nil || table != "current_facts" {
		t.Fatalf("current_facts migration missing: table=%q err=%v", table, err)
	}
	for _, name := range []string{
		"responsibility_known_requires_accepted_basis",
		"responsibility_known_requires_complete_basis",
		"fact_relation_requires_provenance",
		"relation_fact_requires_provenance",
	} {
		var trigger string
		if err := s.db.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type='trigger' AND name=?`, name).Scan(&trigger); err != nil || trigger != name {
			t.Fatalf("trigger %s missing: got=%q err=%v", name, trigger, err)
		}
	}
}

func TestForwardMigrationV2RejectsUnqualifiedKnownResponsibility(t *testing.T) {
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
	prepareSchemaVersion(t, ctx, db, 2)
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,recorded_at
	) VALUES(?,?,?,?,?,?,?,?)`,
		"legacy-provider", "ownership", 1, "KNOWN", "hyagent",
		[]byte(`{"source":"llm-guess","basis_kind":"candidate"}`), "", nowText()); err != nil {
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
		t.Fatal("v3 migration accepted unqualified legacy KNOWN responsibility")
	}

	raw, err := sql.Open("sqlite", filepath.Join(stateDir, "hyagent.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	var version int
	if err := raw.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM schema_migrations`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 2 {
		t.Fatalf("failed v3 migration must roll back atomically, schema=%d", version)
	}
}

func TestForwardMigrationV3RejectsStructuredKnownWithoutRule(t *testing.T) {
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
	prepareSchemaVersion(t, ctx, db, 3)
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,recorded_at
	) VALUES(?,?,?,?,?,?,?,?)`,
		"legacy-structured", "lifecycle_owner", 1, "KNOWN", "hyagent",
		[]byte(`{"source":"runtime-observation","basis_kind":"structured_fact"}`), "", nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_current(component_id,dimension,current_version) VALUES(?,?,?)`,
		"legacy-structured", "lifecycle_owner", 1); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	if s, err := Open(ctx, root); err == nil {
		s.Close()
		t.Fatal("v4 migration accepted structured KNOWN responsibility without derivation rule")
	}

	raw, err := sql.Open("sqlite", filepath.Join(stateDir, "hyagent.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	var version int
	if err := raw.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM schema_migrations`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != 3 {
		t.Fatalf("failed v4 migration must roll back atomically, schema=%d", version)
	}
}
