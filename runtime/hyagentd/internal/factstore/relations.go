package factstore

import (
	"context"
	"database/sql"
)

// RelationsFrom returns the relations that originate at one fact, ordered by relation id.
//
// It is a read-only accessor over the accepted relation table: relations are the durable edges the
// semantic layers use to express the canonical chain (for example
// Requirement → Mechanism → Evidence → Validation → Acceptance), and a caller must be able to traverse
// them instead of re-deriving the graph from payload conventions. No schema change is involved.
func (s *Store) RelationsFrom(ctx context.Context, factID string) ([]FactRelation, error) {
	if factID == "" {
		return nil, nil
	}
	return relationsFromQuerier(ctx, s.db, factID)
}

// AddFactRelation appends one relation inside the caller's transaction. A semantic layer needs this to
// attach an edge to a fact that was written earlier (for example, recording that an acceptance accepts a
// validation that already exists) without leaving the transaction.
func (t *Tx) AddFactRelation(ctx context.Context, r FactRelation) error {
	if t.closed {
		return ErrTxClosed
	}
	return addFactRelationExec(ctx, t.tx, r)
}

// RelationsFrom reads the outgoing relations of one fact inside the caller's transaction.
func (t *Tx) RelationsFrom(ctx context.Context, factID string) ([]FactRelation, error) {
	if t.closed {
		return nil, ErrTxClosed
	}
	if factID == "" {
		return nil, nil
	}
	return relationsFromQuerier(ctx, t.tx, factID)
}

// rowQueryer is the read surface shared by *sql.DB and *sql.Tx for multi-row queries.
type rowQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func relationsFromQuerier(ctx context.Context, q rowQueryer, factID string) ([]FactRelation, error) {
	rows, err := q.QueryContext(ctx, `SELECT id,from_fact_id,relation_type,to_fact_id,provenance_json,recorded_at
		FROM fact_relations WHERE from_fact_id=? ORDER BY id`, factID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FactRelation
	for rows.Next() {
		var rel FactRelation
		var prov []byte
		var recorded string
		if err := rows.Scan(&rel.ID, &rel.FromFactID, &rel.Type, &rel.ToFactID, &prov, &recorded); err != nil {
			return nil, err
		}
		rel.Provenance = append(rel.Provenance[:0], prov...)
		rel.RecordedAt = parseTime(recorded)
		out = append(out, rel)
	}
	return out, rows.Err()
}
