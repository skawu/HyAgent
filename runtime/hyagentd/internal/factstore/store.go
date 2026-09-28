package factstore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var (
	ErrMissingProvenance       = errors.New("factstore: responsibility provenance is required")
	ErrResponsibilityConflict  = errors.New("factstore: responsibility conflicts with current truth")
	ErrInvalidResponsibility   = errors.New("factstore: invalid responsibility fact")
	ErrSupersessionNotExplicit = errors.New("factstore: changing known responsibility requires explicit supersession")
)

type Store struct {
	db         *sql.DB
	root       string
	objectsDir string
}

func Open(ctx context.Context, workspaceRoot string) (*Store, error) {
	if strings.TrimSpace(workspaceRoot) == "" {
		return nil, errors.New("factstore: workspace root is required")
	}
	stateDir := filepath.Join(workspaceRoot, ".agents", "state")
	objectsDir := filepath.Join(workspaceRoot, ".agents", "objects")
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return nil, fmt.Errorf("create state dir: %w", err)
	}
	if err := os.MkdirAll(objectsDir, 0o755); err != nil {
		return nil, fmt.Errorf("create objects dir: %w", err)
	}

	dbPath := filepath.Join(stateDir, "hyagent.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	for _, pragma := range []string{
		"PRAGMA foreign_keys=ON",
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=FULL",
		"PRAGMA busy_timeout=5000",
	} {
		if _, err := db.ExecContext(ctx, pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("apply %s: %w", pragma, err)
		}
	}

	s := &Store{db: db, root: workspaceRoot, objectsDir: objectsDir}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) DBPath() string {
	return filepath.Join(s.root, ".agents", "state", "hyagent.db")
}

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("bootstrap migrations: %w", err)
	}

	var current int
	if err := s.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&current); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if current > schemaVersion {
		return fmt.Errorf("factstore: database schema %d is newer than supported %d", current, schemaVersion)
	}
	if current < 1 {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, migrationV1); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration v1: %w", err)
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations(version, applied_at) VALUES(?, ?)", 1, nowText()); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration v1: %w", err)
		}
		if err = tx.Commit(); err != nil {
			return fmt.Errorf("commit migration v1: %w", err)
		}
	}
	return nil
}

func (s *Store) SchemaVersion(ctx context.Context) (int, error) {
	var v int
	err := s.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&v)
	return v, err
}

func (s *Store) JournalMode(ctx context.Context) (string, error) {
	var mode string
	err := s.db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode)
	return strings.ToLower(mode), err
}

func (s *Store) PutFact(ctx context.Context, f Fact) error {
	if strings.TrimSpace(f.ID) == "" || strings.TrimSpace(f.Type) == "" || strings.TrimSpace(f.Subject) == "" {
		return errors.New("factstore: fact id/type/subject are required")
	}
	payload, err := normalizeJSON(f.Payload, `{}`)
	if err != nil {
		return fmt.Errorf("payload: %w", err)
	}
	prov, err := normalizeJSON(f.Provenance, `[]`)
	if err != nil {
		return fmt.Errorf("provenance: %w", err)
	}
	if f.RecordedAt.IsZero() {
		f.RecordedAt = time.Now().UTC()
	}
	digest := digestBytes(payload)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO facts(
		id,fact_type,subject,scope,principal,occurred_at,recorded_at,lifecycle_state,
		authority_context,visibility,payload_json,payload_digest,provenance_json
	) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		f.ID, f.Type, f.Subject, f.Scope, f.Principal, timeText(f.OccurredAt), timeText(f.RecordedAt),
		f.LifecycleState, f.AuthorityContext, f.Visibility, []byte(payload), digest, []byte(prov))
	if err != nil {
		return fmt.Errorf("insert fact %s: %w", f.ID, err)
	}
	_, err = tx.ExecContext(ctx,
		"INSERT INTO fact_search(fact_id,fact_type,subject,content) VALUES(?,?,?,?)",
		f.ID, f.Type, f.Subject, string(payload))
	if err != nil {
		return fmt.Errorf("index fact %s: %w", f.ID, err)
	}
	return tx.Commit()
}

func (s *Store) GetFact(ctx context.Context, id string) (Fact, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,fact_type,subject,scope,principal,occurred_at,recorded_at,
		lifecycle_state,authority_context,visibility,payload_json,payload_digest,provenance_json
		FROM facts WHERE id=?`, id)
	var f Fact
	var occurred, recorded string
	var payload, prov []byte
	if err := row.Scan(&f.ID, &f.Type, &f.Subject, &f.Scope, &f.Principal, &occurred, &recorded,
		&f.LifecycleState, &f.AuthorityContext, &f.Visibility, &payload, &f.PayloadDigest, &prov); err != nil {
		return Fact{}, err
	}
	f.OccurredAt = parseTime(occurred)
	f.RecordedAt = parseTime(recorded)
	f.Payload = append(json.RawMessage(nil), payload...)
	f.Provenance = append(json.RawMessage(nil), prov...)
	return f, nil
}

func (s *Store) AddFactRelation(ctx context.Context, r FactRelation) error {
	if r.ID == "" || r.FromFactID == "" || r.Type == "" || r.ToFactID == "" {
		return errors.New("factstore: relation id/from/type/to are required")
	}
	prov, err := normalizeJSON(r.Provenance, `[]`)
	if err != nil {
		return err
	}
	if r.RecordedAt.IsZero() {
		r.RecordedAt = time.Now().UTC()
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO fact_relations(id,from_fact_id,relation_type,to_fact_id,provenance_json,recorded_at)
		VALUES(?,?,?,?,?,?)`, r.ID, r.FromFactID, r.Type, r.ToFactID, []byte(prov), timeText(r.RecordedAt))
	return err
}

func (s *Store) PutRelationFact(ctx context.Context, r RelationFact) error {
	if r.ID == "" || r.ComponentID == "" || r.Type == "" {
		return errors.New("factstore: relation fact id/component/type are required")
	}
	value, err := normalizeJSON(r.Value, `{}`)
	if err != nil {
		return fmt.Errorf("relation value: %w", err)
	}
	prov, err := normalizeRequiredProvenance(r.Provenance)
	if err != nil {
		return err
	}
	if r.RecordedAt.IsZero() {
		r.RecordedAt = time.Now().UTC()
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO relation_facts(id,component_id,relation_type,target_id,value_json,provenance_json,recorded_at)
		VALUES(?,?,?,?,?,?,?)`, r.ID, r.ComponentID, r.Type, r.TargetID, []byte(value), []byte(prov), timeText(r.RecordedAt))
	return err
}

// SetResponsibility writes current responsibility without allowing relation facts
// to influence it. Known->different-known changes require an explicit
// supersedes_version and derivation_rule_id. Otherwise a conflict history row is
// recorded and the current truth is left unchanged.
func (s *Store) SetResponsibility(ctx context.Context, next ResponsibilityFact) (ResponsibilityFact, error) {
	if next.ComponentID == "" || next.Dimension == "" {
		return ResponsibilityFact{}, ErrInvalidResponsibility
	}
	if next.State != ResponsibilityKnown && next.State != ResponsibilityUnknown {
		return ResponsibilityFact{}, ErrInvalidResponsibility
	}
	if next.State == ResponsibilityKnown && strings.TrimSpace(next.Value) == "" {
		return ResponsibilityFact{}, ErrInvalidResponsibility
	}
	prov, err := normalizeRequiredProvenance(next.Provenance)
	if err != nil {
		return ResponsibilityFact{}, err
	}
	if next.RecordedAt.IsZero() {
		next.RecordedAt = time.Now().UTC()
	}
	next.Provenance = json.RawMessage(prov)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ResponsibilityFact{}, err
	}
	defer tx.Rollback()

	current, found, err := currentResponsibilityTx(ctx, tx, next.ComponentID, next.Dimension)
	if err != nil {
		return ResponsibilityFact{}, err
	}
	if !found {
		next.Version = 1
		if err := insertResponsibilityTx(ctx, tx, next); err != nil {
			return ResponsibilityFact{}, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO responsibility_current(component_id,dimension,current_version) VALUES(?,?,?)`,
			next.ComponentID, string(next.Dimension), next.Version); err != nil {
			return ResponsibilityFact{}, err
		}
		return next, tx.Commit()
	}

	if current.State == next.State && current.Value == next.Value {
		return current, tx.Commit()
	}

	// Resolving UNKNOWN into KNOWN is not a conflict, but still requires provenance.
	if current.State == ResponsibilityUnknown && next.State == ResponsibilityKnown {
		next.Version = current.Version + 1
		v := current.Version
		next.SupersedesVersion = &v
		if err := insertResponsibilityTx(ctx, tx, next); err != nil {
			return ResponsibilityFact{}, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE responsibility_current SET current_version=? WHERE component_id=? AND dimension=?`,
			next.Version, next.ComponentID, string(next.Dimension)); err != nil {
			return ResponsibilityFact{}, err
		}
		return next, tx.Commit()
	}

	// A known responsibility can only change through an explicit controlled supersession.
	if current.State == ResponsibilityKnown && next.State == ResponsibilityKnown &&
		next.SupersedesVersion != nil && *next.SupersedesVersion == current.Version && strings.TrimSpace(next.DerivationRuleID) != "" {
		next.Version = current.Version + 1
		if err := insertResponsibilityTx(ctx, tx, next); err != nil {
			return ResponsibilityFact{}, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE responsibility_current SET current_version=? WHERE component_id=? AND dimension=?`,
			next.Version, next.ComponentID, string(next.Dimension)); err != nil {
			return ResponsibilityFact{}, err
		}
		return next, tx.Commit()
	}

	conflict := next
	conflict.Version = current.Version + 1
	conflict.State = ResponsibilityConflict
	if conflict.SupersedesVersion == nil {
		v := current.Version
		conflict.SupersedesVersion = &v
	}
	if err := insertResponsibilityTx(ctx, tx, conflict); err != nil {
		return ResponsibilityFact{}, err
	}
	if err := tx.Commit(); err != nil {
		return ResponsibilityFact{}, err
	}
	if current.State == ResponsibilityKnown && next.State == ResponsibilityKnown {
		return current, ErrSupersessionNotExplicit
	}
	return current, ErrResponsibilityConflict
}

func (s *Store) CurrentResponsibility(ctx context.Context, componentID string, dimension ResponsibilityDimension) (ResponsibilityFact, error) {
	return currentResponsibilityDB(ctx, s.db, componentID, dimension)
}

func (s *Store) ResponsibilityHistory(ctx context.Context, componentID string, dimension ResponsibilityDimension) ([]ResponsibilityFact, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
		FROM responsibility_facts WHERE component_id=? AND dimension=? ORDER BY version`, componentID, string(dimension))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ResponsibilityFact
	for rows.Next() {
		f, err := scanResponsibility(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *Store) SearchFacts(ctx context.Context, query string, limit int) ([]SearchHit, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, `SELECT fact_id,fact_type,subject FROM fact_search WHERE fact_search MATCH ? LIMIT ?`, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []SearchHit
	for rows.Next() {
		var h SearchHit
		if err := rows.Scan(&h.FactID, &h.Type, &h.Subject); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	return hits, rows.Err()
}

func currentResponsibilityDB(ctx context.Context, db *sql.DB, componentID string, dimension ResponsibilityDimension) (ResponsibilityFact, error) {
	row := db.QueryRowContext(ctx, `SELECT rf.component_id,rf.dimension,rf.version,rf.state,rf.value,rf.provenance_json,
		rf.derivation_rule_id,rf.supersedes_version,rf.recorded_at
		FROM responsibility_current rc JOIN responsibility_facts rf
		ON rf.component_id=rc.component_id AND rf.dimension=rc.dimension AND rf.version=rc.current_version
		WHERE rc.component_id=? AND rc.dimension=?`, componentID, string(dimension))
	f, err := scanResponsibility(row)
	return f, err
}

func currentResponsibilityTx(ctx context.Context, tx *sql.Tx, componentID string, dimension ResponsibilityDimension) (ResponsibilityFact, bool, error) {
	row := tx.QueryRowContext(ctx, `SELECT rf.component_id,rf.dimension,rf.version,rf.state,rf.value,rf.provenance_json,
		rf.derivation_rule_id,rf.supersedes_version,rf.recorded_at
		FROM responsibility_current rc JOIN responsibility_facts rf
		ON rf.component_id=rc.component_id AND rf.dimension=rc.dimension AND rf.version=rc.current_version
		WHERE rc.component_id=? AND rc.dimension=?`, componentID, string(dimension))
	f, err := scanResponsibility(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ResponsibilityFact{}, false, nil
	}
	return f, err == nil, err
}

type scanner interface{ Scan(dest ...any) error }

func scanResponsibility(s scanner) (ResponsibilityFact, error) {
	var f ResponsibilityFact
	var dimension, state, recorded string
	var prov []byte
	var supersedes sql.NullInt64
	if err := s.Scan(&f.ComponentID, &dimension, &f.Version, &state, &f.Value, &prov, &f.DerivationRuleID, &supersedes, &recorded); err != nil {
		return ResponsibilityFact{}, err
	}
	f.Dimension = ResponsibilityDimension(dimension)
	f.State = ResponsibilityState(state)
	f.Provenance = append(json.RawMessage(nil), prov...)
	f.RecordedAt = parseTime(recorded)
	if supersedes.Valid {
		v := supersedes.Int64
		f.SupersedesVersion = &v
	}
	return f, nil
}

func insertResponsibilityTx(ctx context.Context, tx *sql.Tx, f ResponsibilityFact) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
	) VALUES(?,?,?,?,?,?,?,?,?)`,
		f.ComponentID, string(f.Dimension), f.Version, string(f.State), f.Value, []byte(f.Provenance), f.DerivationRuleID,
		nullInt64(f.SupersedesVersion), timeText(f.RecordedAt))
	return err
}

func nullInt64(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

func normalizeJSON(raw json.RawMessage, fallback string) ([]byte, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		trimmed = []byte(fallback)
	}
	if !json.Valid(trimmed) {
		return nil, errors.New("invalid JSON")
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, trimmed); err != nil {
		return nil, err
	}
	return compact.Bytes(), nil
}

func normalizeRequiredProvenance(raw json.RawMessage) ([]byte, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte("[]")) || bytes.Equal(trimmed, []byte("{}")) {
		return nil, ErrMissingProvenance
	}
	if !json.Valid(trimmed) {
		return nil, errors.New("factstore: invalid provenance JSON")
	}
	return normalizeJSON(trimmed, `{}`)
}

func digestBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func nowText() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func timeText(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTime(v string) time.Time {
	if v == "" {
		return time.Time{}
	}
	t, _ := time.Parse(time.RFC3339Nano, v)
	return t
}
