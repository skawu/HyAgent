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
	ErrMissingProvenance              = errors.New("factstore: provenance is required")
	ErrInvalidProvenance              = errors.New("factstore: provenance must be a non-empty JSON object or array")
	ErrResponsibilityConflict         = errors.New("factstore: responsibility conflicts with current truth")
	ErrInvalidResponsibility          = errors.New("factstore: invalid responsibility fact")
	ErrSupersessionNotExplicit        = errors.New("factstore: changing known responsibility requires explicit supersession")
	ErrUnqualifiedResponsibilityBasis = errors.New("factstore: responsibility change requires accepted provenance basis")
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

	db, err := sql.Open("sqlite", filepath.Join(stateDir, "hyagent.db"))
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Phase 0 uses a single writer connection so history version allocation is
	// deterministic inside one runtime process. Wider concurrency requires an
	// explicit transaction strategy rather than an accidental connection race.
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
	if err := s.validateStoreInvariants(ctx); err != nil {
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
	if err := s.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&current); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if current > schemaVersion {
		return fmt.Errorf("factstore: database schema %d is newer than supported %d", current, schemaVersion)
	}

	migrations := []struct {
		version int
		sql     string
	}{
		{version: 1, sql: migrationV1},
		{version: 2, sql: migrationV2},
		{version: 3, sql: migrationV3},
		{version: 4, sql: migrationV4},
		{version: 5, sql: migrationV5},
		{version: 6, sql: migrationV6},
		{version: 7, sql: migrationV7},
		{version: 8, sql: migrationV8},
		{version: 9, sql: migrationV9},
		{version: 10, sql: migrationV10},
		{version: 11, sql: migrationV11},
	}
	for _, m := range migrations {
		if m.version <= current {
			continue
		}
		if err := s.applyMigration(ctx, m.version, m.sql); err != nil {
			return err
		}
		current = m.version
	}
	if current != schemaVersion {
		return fmt.Errorf("factstore: migration registry ended at %d, expected %d", current, schemaVersion)
	}
	return nil
}

func (s *Store) applyMigration(ctx context.Context, version int, migrationSQL string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration v%d: %w", version, err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, migrationSQL); err != nil {
		return fmt.Errorf("migration v%d: %w", version, err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version,applied_at) VALUES(?,?)", version, nowText()); err != nil {
		return fmt.Errorf("record migration v%d: %w", version, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration v%d: %w", version, err)
	}
	return nil
}

func (s *Store) SchemaVersion(ctx context.Context) (int, error) {
	var v int
	err := s.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&v)
	return v, err
}

func (s *Store) JournalMode(ctx context.Context) (string, error) {
	var mode string
	err := s.db.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode)
	return strings.ToLower(mode), err
}

func (s *Store) PutFact(ctx context.Context, f Fact) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := putFactTx(ctx, tx, f); err != nil {
		return err
	}
	return tx.Commit()
}

// putFactTx appends one fact inside the caller's transaction. It is the single implementation shared by
// Store.PutFact (its own transaction) and Tx.PutFact (the caller's transaction).
func putFactTx(ctx context.Context, tx *sql.Tx, f Fact) error {
	if strings.TrimSpace(f.ID) == "" || strings.TrimSpace(f.Type) == "" || strings.TrimSpace(f.Subject) == "" {
		return errors.New("factstore: fact id/type/subject are required")
	}
	payload, err := normalizeJSON(f.Payload, `{}`)
	if err != nil {
		return fmt.Errorf("payload: %w", err)
	}
	prov, err := normalizeRequiredProvenance(f.Provenance)
	if err != nil {
		return fmt.Errorf("provenance: %w", err)
	}
	if f.RecordedAt.IsZero() {
		f.RecordedAt = time.Now().UTC()
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO facts(
		id,fact_type,subject,scope,principal,occurred_at,recorded_at,lifecycle_state,
		authority_context,visibility,payload_json,payload_digest,provenance_json
	) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		f.ID, f.Type, f.Subject, f.Scope, f.Principal, timeText(f.OccurredAt), timeText(f.RecordedAt),
		f.LifecycleState, f.AuthorityContext, f.Visibility, payload, digestBytes(payload), prov); err != nil {
		return fmt.Errorf("insert fact %s: %w", f.ID, err)
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO fact_search(fact_id,fact_type,subject,content) VALUES(?,?,?,?)",
		f.ID, f.Type, f.Subject, string(payload)); err != nil {
		return fmt.Errorf("index fact %s: %w", f.ID, err)
	}
	return nil
}

func (s *Store) GetFact(ctx context.Context, id string) (Fact, error) {
	return getFactRow(ctx, s.db, id)
}

// getFactRow reads one fact through any row querier (the store's pool or an open transaction).
func getFactRow(ctx context.Context, q rowQuerier, id string) (Fact, error) {
	row := q.QueryRowContext(ctx, `SELECT id,fact_type,subject,scope,principal,occurred_at,recorded_at,
		lifecycle_state,authority_context,visibility,payload_json,payload_digest,provenance_json
		FROM facts WHERE id=?`, id)
	var f Fact
	var occurred, recorded string
	var payload, prov []byte
	if err := row.Scan(&f.ID, &f.Type, &f.Subject, &f.Scope, &f.Principal, &occurred, &recorded,
		&f.LifecycleState, &f.AuthorityContext, &f.Visibility, &payload, &f.PayloadDigest, &prov); err != nil {
		return Fact{}, err
	}
	if digestBytes(payload) != f.PayloadDigest {
		return Fact{}, fmt.Errorf("factstore: fact %s payload digest mismatch", f.ID)
	}
	f.OccurredAt = parseTime(occurred)
	f.RecordedAt = parseTime(recorded)
	f.Payload = append(json.RawMessage(nil), payload...)
	f.Provenance = append(json.RawMessage(nil), prov...)
	return f, nil
}

func (s *Store) AddFactRelation(ctx context.Context, r FactRelation) error {
	return addFactRelationExec(ctx, s.db, r)
}

// execer is the write surface shared by *sql.DB and *sql.Tx.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// addFactRelationExec inserts one relation through any execer (the store's pool or an open transaction).
func addFactRelationExec(ctx context.Context, e execer, r FactRelation) error {
	if r.ID == "" || r.FromFactID == "" || r.Type == "" || r.ToFactID == "" {
		return errors.New("factstore: relation id/from/type/to are required")
	}
	prov, err := normalizeRequiredProvenance(r.Provenance)
	if err != nil {
		return err
	}
	if r.RecordedAt.IsZero() {
		r.RecordedAt = time.Now().UTC()
	}
	_, err = e.ExecContext(ctx, `INSERT INTO fact_relations(id,from_fact_id,relation_type,to_fact_id,provenance_json,recorded_at)
		VALUES(?,?,?,?,?,?)`, r.ID, r.FromFactID, r.Type, r.ToFactID, prov, timeText(r.RecordedAt))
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
		VALUES(?,?,?,?,?,?,?)`, r.ID, r.ComponentID, r.Type, r.TargetID, value, prov, timeText(r.RecordedAt))
	return err
}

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
	if next.State == ResponsibilityUnknown && strings.TrimSpace(next.Value) != "" {
		return ResponsibilityFact{}, ErrInvalidResponsibility
	}
	prov, err := normalizeRequiredProvenance(next.Provenance)
	if err != nil {
		return ResponsibilityFact{}, err
	}
	next.Provenance = append(json.RawMessage(nil), prov...)
	if next.RecordedAt.IsZero() {
		next.RecordedAt = time.Now().UTC()
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ResponsibilityFact{}, err
	}
	defer tx.Rollback()

	current, found, err := currentResponsibilityTx(ctx, tx, next.ComponentID, next.Dimension)
	if err != nil {
		return ResponsibilityFact{}, err
	}
	nextVersion, err := nextResponsibilityVersionTx(ctx, tx, next.ComponentID, next.Dimension)
	if err != nil {
		return ResponsibilityFact{}, err
	}

	if !found {
		next.Version = nextVersion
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

	if current.State == ResponsibilityUnknown && next.State == ResponsibilityKnown {
		next.Version = nextVersion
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

	if current.State == ResponsibilityKnown && next.State == ResponsibilityUnknown {
		if next.SupersedesVersion == nil || *next.SupersedesVersion != current.Version {
			return current, ErrSupersessionNotExplicit
		}
		next.Version = nextVersion
		if err := insertResponsibilityTx(ctx, tx, next); err != nil {
			return current, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE responsibility_current SET current_version=? WHERE component_id=? AND dimension=?`,
			next.Version, next.ComponentID, string(next.Dimension)); err != nil {
			return current, err
		}
		return next, tx.Commit()
	}

	if current.State == ResponsibilityKnown && next.State == ResponsibilityKnown &&
		next.SupersedesVersion != nil && *next.SupersedesVersion == current.Version {
		if err := validateAcceptedResponsibilityBasis(next); err == nil {
			next.Version = nextVersion
			if err := insertResponsibilityTx(ctx, tx, next); err != nil {
				return ResponsibilityFact{}, err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE responsibility_current SET current_version=? WHERE component_id=? AND dimension=?`,
				next.Version, next.ComponentID, string(next.Dimension)); err != nil {
				return ResponsibilityFact{}, err
			}
			return next, tx.Commit()
		}
	}

	conflict := next
	conflict.Version = nextVersion
	conflict.State = ResponsibilityConflict
	if conflict.SupersedesVersion == nil {
		v := current.Version
		conflict.SupersedesVersion = &v
	}

	if latest, ok, err := latestResponsibilityTx(ctx, tx, next.ComponentID, next.Dimension); err != nil {
		return ResponsibilityFact{}, err
	} else if ok && sameConflictCandidate(latest, conflict) {
		if err := tx.Commit(); err != nil {
			return ResponsibilityFact{}, err
		}
		if current.State == ResponsibilityKnown && next.State == ResponsibilityKnown {
			return current, ErrSupersessionNotExplicit
		}
		return current, ErrResponsibilityConflict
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
	return scanResponsibility(db.QueryRowContext(ctx, `SELECT rf.component_id,rf.dimension,rf.version,rf.state,rf.value,rf.provenance_json,
		rf.derivation_rule_id,rf.supersedes_version,rf.recorded_at
		FROM responsibility_current rc JOIN responsibility_facts rf
		ON rf.component_id=rc.component_id AND rf.dimension=rc.dimension AND rf.version=rc.current_version
		WHERE rc.component_id=? AND rc.dimension=?`, componentID, string(dimension)))
}

func currentResponsibilityTx(ctx context.Context, tx *sql.Tx, componentID string, dimension ResponsibilityDimension) (ResponsibilityFact, bool, error) {
	f, err := scanResponsibility(tx.QueryRowContext(ctx, `SELECT rf.component_id,rf.dimension,rf.version,rf.state,rf.value,rf.provenance_json,
		rf.derivation_rule_id,rf.supersedes_version,rf.recorded_at
		FROM responsibility_current rc JOIN responsibility_facts rf
		ON rf.component_id=rc.component_id AND rf.dimension=rc.dimension AND rf.version=rc.current_version
		WHERE rc.component_id=? AND rc.dimension=?`, componentID, string(dimension)))
	if errors.Is(err, sql.ErrNoRows) {
		return ResponsibilityFact{}, false, nil
	}
	return f, err == nil, err
}

func latestResponsibilityTx(ctx context.Context, tx *sql.Tx, componentID string, dimension ResponsibilityDimension) (ResponsibilityFact, bool, error) {
	f, err := scanResponsibility(tx.QueryRowContext(ctx, `SELECT component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
		FROM responsibility_facts WHERE component_id=? AND dimension=? ORDER BY version DESC LIMIT 1`, componentID, string(dimension)))
	if errors.Is(err, sql.ErrNoRows) {
		return ResponsibilityFact{}, false, nil
	}
	return f, err == nil, err
}

func nextResponsibilityVersionTx(ctx context.Context, tx *sql.Tx, componentID string, dimension ResponsibilityDimension) (int64, error) {
	var next int64
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0)+1 FROM responsibility_facts WHERE component_id=? AND dimension=?`,
		componentID, string(dimension)).Scan(&next)
	return next, err
}

func sameConflictCandidate(a, b ResponsibilityFact) bool {
	if a.State != ResponsibilityConflict || b.State != ResponsibilityConflict || a.Value != b.Value || a.DerivationRuleID != b.DerivationRuleID {
		return false
	}
	if !jsonEquivalent(a.Provenance, b.Provenance) {
		return false
	}
	if a.SupersedesVersion == nil || b.SupersedesVersion == nil {
		return a.SupersedesVersion == nil && b.SupersedesVersion == nil
	}
	return *a.SupersedesVersion == *b.SupersedesVersion
}

func jsonEquivalent(a, b []byte) bool {
	var av, bv any
	if json.Unmarshal(a, &av) != nil || json.Unmarshal(b, &bv) != nil {
		return false
	}
	ac, err := json.Marshal(av)
	if err != nil {
		return false
	}
	bc, err := json.Marshal(bv)
	if err != nil {
		return false
	}
	return bytes.Equal(ac, bc)
}

type scanner interface {
	Scan(dest ...any) error
}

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
	if f.State == ResponsibilityKnown || (f.State == ResponsibilityUnknown && f.Version > 1) {
		if err := validateAcceptedResponsibilityBasis(f); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO responsibility_facts(
		component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
	) VALUES(?,?,?,?,?,?,?,?,?)`,
		f.ComponentID, string(f.Dimension), f.Version, string(f.State), f.Value, []byte(f.Provenance), f.DerivationRuleID,
		nullInt64(f.SupersedesVersion), timeText(f.RecordedAt))
	return err
}

func validateAcceptedResponsibilityBasis(f ResponsibilityFact) error {
	var p struct {
		Source    string `json:"source"`
		BasisKind string `json:"basis_kind"`
	}
	if err := json.Unmarshal(f.Provenance, &p); err != nil {
		return fmt.Errorf("%w: invalid provenance JSON", ErrUnqualifiedResponsibilityBasis)
	}
	if strings.TrimSpace(p.Source) == "" {
		return ErrUnqualifiedResponsibilityBasis
	}
	switch p.BasisKind {
	case "human_evidence", "accepted_decision", "official_contract", "accepted_fact":
		return nil
	case "structured_fact", "derived_rule":
		if strings.TrimSpace(f.DerivationRuleID) == "" {
			return ErrUnqualifiedResponsibilityBasis
		}
		return nil
	default:
		return ErrUnqualifiedResponsibilityBasis
	}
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
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, ErrMissingProvenance
	}
	if !json.Valid(trimmed) {
		return nil, ErrInvalidProvenance
	}
	var value any
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return nil, ErrInvalidProvenance
	}
	switch v := value.(type) {
	case map[string]any:
		if len(v) == 0 {
			return nil, ErrMissingProvenance
		}
	case []any:
		if len(v) == 0 {
			return nil, ErrMissingProvenance
		}
	default:
		return nil, ErrInvalidProvenance
	}
	canonical, err := json.Marshal(value)
	if err != nil {
		return nil, ErrInvalidProvenance
	}
	return canonical, nil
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
