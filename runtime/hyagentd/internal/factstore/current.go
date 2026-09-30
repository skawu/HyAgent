package factstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrCurrentProjectionMismatch = errors.New("factstore: current truth projection must match fact type and scope")

type CurrentFactRef struct {
	Kind       string    `json:"kind"`
	SubjectKey string    `json:"subject_key"`
	Scope      string    `json:"scope"`
	FactID     string    `json:"fact_id"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ResolveCurrentFact atomically appends a new semantic fact, its provenance
// relations, and the corresponding current-truth pointer. If any relation or
// pointer update fails, none of the writes become visible.
func (s *Store) ResolveCurrentFact(ctx context.Context, kind, subjectKey, scope string, f Fact, relations []FactRelation) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := resolveCurrentFactTx(ctx, tx, kind, subjectKey, scope, f, relations); err != nil {
		return err
	}
	return tx.Commit()
}

// resolveCurrentFactTx is the single implementation of a current-fact resolve, shared by
// Store.ResolveCurrentFact (its own transaction) and Tx.ResolveCurrentFact (the caller's transaction),
// so a caller-supplied transaction and a standalone call apply exactly the same rules.
func resolveCurrentFactTx(ctx context.Context, tx *sql.Tx, kind, subjectKey, scope string, f Fact, relations []FactRelation) error {
	if strings.TrimSpace(kind) == "" || strings.TrimSpace(subjectKey) == "" {
		return errors.New("factstore: current fact kind and subject key are required")
	}
	if strings.TrimSpace(f.ID) == "" || strings.TrimSpace(f.Type) == "" || strings.TrimSpace(f.Subject) == "" {
		return errors.New("factstore: fact id/type/subject are required")
	}
	if kind != f.Type || scope != f.Scope {
		return ErrCurrentProjectionMismatch
	}
	payload, err := normalizeJSON(f.Payload, `{}`)
	if err != nil {
		return fmt.Errorf("payload: %w", err)
	}
	prov, err := normalizeRequiredProvenance(f.Provenance)
	if err != nil {
		return fmt.Errorf("current fact provenance: %w", err)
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
		return fmt.Errorf("insert current fact %s: %w", f.ID, err)
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO fact_search(fact_id,fact_type,subject,content) VALUES(?,?,?,?)",
		f.ID, f.Type, f.Subject, string(payload)); err != nil {
		return fmt.Errorf("index current fact %s: %w", f.ID, err)
	}

	for _, r := range relations {
		if r.ID == "" || r.FromFactID == "" || r.Type == "" || r.ToFactID == "" {
			return errors.New("factstore: relation id/from/type/to are required")
		}
		rp, err := normalizeRequiredProvenance(r.Provenance)
		if err != nil {
			return fmt.Errorf("relation %s provenance: %w", r.ID, err)
		}
		if r.RecordedAt.IsZero() {
			r.RecordedAt = time.Now().UTC()
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO fact_relations(id,from_fact_id,relation_type,to_fact_id,provenance_json,recorded_at)
			VALUES(?,?,?,?,?,?)`, r.ID, r.FromFactID, r.Type, r.ToFactID, rp, timeText(r.RecordedAt)); err != nil {
			return fmt.Errorf("insert relation %s: %w", r.ID, err)
		}
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO current_facts(kind,subject_key,scope,fact_id,updated_at)
		VALUES(?,?,?,?,?)
		ON CONFLICT(kind,subject_key,scope) DO UPDATE SET fact_id=excluded.fact_id, updated_at=excluded.updated_at`,
		kind, subjectKey, scope, f.ID, nowText()); err != nil {
		return fmt.Errorf("update current fact pointer: %w", err)
	}
	return nil
}

func (s *Store) CurrentFact(ctx context.Context, kind, subjectKey, scope string) (Fact, error) {
	return currentFactRow(ctx, s.db, kind, subjectKey, scope)
}

// currentFactRow reads a current-truth projection through any row querier.
func currentFactRow(ctx context.Context, q rowQuerier, kind, subjectKey, scope string) (Fact, error) {
	row := q.QueryRowContext(ctx, `SELECT f.id,f.fact_type,f.subject,f.scope,f.principal,f.occurred_at,f.recorded_at,
		f.lifecycle_state,f.authority_context,f.visibility,f.payload_json,f.payload_digest,f.provenance_json
		FROM current_facts c JOIN facts f ON f.id=c.fact_id
		WHERE c.kind=? AND c.subject_key=? AND c.scope=?`, kind, subjectKey, scope)
	var f Fact
	var occurred, recorded string
	var payload, prov []byte
	if err := row.Scan(&f.ID, &f.Type, &f.Subject, &f.Scope, &f.Principal, &occurred, &recorded,
		&f.LifecycleState, &f.AuthorityContext, &f.Visibility, &payload, &f.PayloadDigest, &prov); err != nil {
		return Fact{}, err
	}
	if f.Type != kind || f.Scope != scope {
		return Fact{}, ErrCurrentProjectionMismatch
	}
	if digestBytes(payload) != f.PayloadDigest {
		return Fact{}, fmt.Errorf("factstore: current fact %s payload digest mismatch", f.ID)
	}
	f.OccurredAt = parseTime(occurred)
	f.RecordedAt = parseTime(recorded)
	f.Payload = append(json.RawMessage(nil), payload...)
	f.Provenance = append(json.RawMessage(nil), prov...)
	return f, nil
}
