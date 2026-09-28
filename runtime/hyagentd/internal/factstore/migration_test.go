package factstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestForwardMigrationV1ToV2PreservesFacts(t *testing.T) {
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
	if _, err := db.ExecContext(ctx, migrationV1); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(1,?)`, nowText()); err != nil {
		db.Close()
		t.Fatal(err)
	}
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
	if err != nil || version != 2 {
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
}
