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
	if version >= 4 {
		if _, err := db.ExecContext(ctx, migrationV4); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(4,?)`, nowText()); err != nil {
			t.Fatal(err)
		}
	}
	if version >= 5 {
		if _, err := db.ExecContext(ctx, migrationV5); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(5,?)`, nowText()); err != nil {
			t.Fatal(err)
		}
	}
	if version >= 6 {
		if _, err := db.ExecContext(ctx, migrationV6); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(6,?)`, nowText()); err != nil {
			t.Fatal(err)
		}
	}
}

func openLegacyDB(t *testing.T, ctx context.Context, root string, version int) (*sql.DB, string) {
	t.Helper()
	stateDir := filepath.Join(root, ".agents", "state")
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(stateDir, "hyagent.db"))
	if err != nil {
		t.Fatal(err)
	}
	prepareSchemaVersion(t, ctx, db, version)
	return db, stateDir
}

func TestForwardMigrationV1ToV7PreservesFacts(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, _ := openLegacyDB(t, ctx, root, 1)
	payload := []byte(`{"text":"v1 fact survives"}`)
	if _, err := db.ExecContext(ctx, `INSERT INTO facts(
		id,fact_type,subject,recorded_at,payload_json,payload_digest,provenance_json
	) VALUES(?,?,?,?,?,?,?)`,
		"v1-fact", "requirement_evidence", "v1 evidence", nowText(), payload,
		digestBytes(payload), []byte(`{"source":"migration-test"}`)); err != nil {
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
	if err != nil || version != 7 {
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

	for _, name := range []string{
		"responsibility_known_requires_accepted_basis",
		"responsibility_known_requires_complete_basis",
		"fact_relation_requires_provenance",
		"relation_fact_requires_provenance",
		"fact_requires_provenance",
		"responsibility_fact_requires_provenance",
		"responsibility_current_rejects_conflict_insert",
		"responsibility_current_rejects_conflict_update",
		"current_fact_projection_required",
		"current_fact_projection_update_required",
		"facts_append_only_update",
		"facts_append_only_delete",
		"responsibility_facts_append_only_update",
		"responsibility_facts_append_only_delete",
	} {
		var trigger string
		if err := s.db.QueryRowContext(ctx,
			`SELECT name FROM sqlite_master WHERE type='trigger' AND name=?`, name).Scan(&trigger); err != nil || trigger != name {
			t.Fatalf("trigger %s missing: got=%q err=%v", name, trigger, err)
		}
	}
}

func TestForwardMigrationV2RejectsUnqualifiedKnownResponsibility(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, stateDir := openLegacyDB(t, ctx, root, 2)
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,recorded_at
	) VALUES(?,?,?,?,?,?,?,?)`,
		"legacy-provider", "ownership", 1, "KNOWN", "hyagent",
		[]byte(`{"source":"llm-guess","basis_kind":"candidate"}`), "", nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO responsibility_current(component_id,dimension,current_version) VALUES(?,?,?)`,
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
	assertSchemaVersion(t, ctx, stateDir, 2)
}

func TestForwardMigrationV3RejectsStructuredKnownWithoutRule(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, stateDir := openLegacyDB(t, ctx, root, 3)
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,recorded_at
	) VALUES(?,?,?,?,?,?,?,?)`,
		"legacy-structured", "lifecycle_owner", 1, "KNOWN", "hyagent",
		[]byte(`{"source":"runtime-observation","basis_kind":"structured_fact"}`), "", nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO responsibility_current(component_id,dimension,current_version) VALUES(?,?,?)`,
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
	assertSchemaVersion(t, ctx, stateDir, 3)
}

func TestForwardMigrationV4RejectsFactWithoutProvenance(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, stateDir := openLegacyDB(t, ctx, root, 4)
	payload := []byte(`{}`)
	if _, err := db.ExecContext(ctx, `INSERT INTO facts(
		id,fact_type,subject,recorded_at,payload_json,payload_digest,provenance_json
	) VALUES(?,?,?,?,?,?,?)`,
		"legacy-no-prov", "test", "legacy", nowText(), payload, digestBytes(payload), []byte(`[]`)); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(ctx, root); err == nil {
		s.Close()
		t.Fatal("v5 migration accepted legacy fact without provenance")
	}
	assertSchemaVersion(t, ctx, stateDir, 4)
}

func TestForwardMigrationV4RejectsConflictAsCurrentResponsibility(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, stateDir := openLegacyDB(t, ctx, root, 4)
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,recorded_at
	) VALUES(?,?,?,?,?,?,?,?)`,
		"provider", "ownership", 1, "KNOWN", "enterprise",
		[]byte(`{"source":"accepted-architecture","basis_kind":"accepted_fact"}`), "", nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
	) VALUES(?,?,?,?,?,?,?,?,?)`,
		"provider", "ownership", 2, "CONFLICT", "hyagent",
		[]byte(`{"source":"llm-guess","basis_kind":"candidate"}`), "", 1, nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO responsibility_current(component_id,dimension,current_version) VALUES(?,?,?)`,
		"provider", "ownership", 2); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(ctx, root); err == nil {
		s.Close()
		t.Fatal("v5 migration accepted CONFLICT as current responsibility")
	}
	assertSchemaVersion(t, ctx, stateDir, 4)
}

func TestForwardMigrationV5RejectsWhitespaceEmptyProvenance(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, stateDir := openLegacyDB(t, ctx, root, 5)
	payload := []byte(`{}`)
	if _, err := db.ExecContext(ctx, `INSERT INTO facts(
		id,fact_type,subject,recorded_at,payload_json,payload_digest,provenance_json
	) VALUES(?,?,?,?,?,?,?)`,
		"legacy-space-prov", "test", "legacy", nowText(), payload, digestBytes(payload), []byte(`{ }`)); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(ctx, root); err == nil {
		s.Close()
		t.Fatal("v6 migration accepted structurally empty provenance")
	}
	assertSchemaVersion(t, ctx, stateDir, 5)
}

func TestForwardMigrationV6RejectsMismatchedCurrentProjection(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, stateDir := openLegacyDB(t, ctx, root, 6)
	payload := []byte(`{"text":"raw evidence"}`)
	if _, err := db.ExecContext(ctx, `INSERT INTO facts(
		id,fact_type,subject,scope,recorded_at,payload_json,payload_digest,provenance_json
	) VALUES(?,?,?,?,?,?,?,?)`,
		"raw-1", "requirement_evidence", "raw", "product", nowText(), payload, digestBytes(payload), []byte(`{"source":"legacy"}`)); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO current_facts(kind,subject_key,scope,fact_id,updated_at) VALUES(?,?,?,?,?)`,
		"current_requirement", "REQ-1", "product", "raw-1", nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if s, err := Open(ctx, root); err == nil {
		s.Close()
		t.Fatal("v7 migration accepted mismatched current truth projection")
	}
	assertSchemaVersion(t, ctx, stateDir, 6)
}

func assertSchemaVersion(t *testing.T, ctx context.Context, stateDir string, want int) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(stateDir, "hyagent.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var got int
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM schema_migrations`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("schema version=%d want=%d", got, want)
	}
}
