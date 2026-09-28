package factstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// validateStoreInvariants rejects a workspace that has structurally valid rows
// but no longer has a coherent Current Truth projection. Supported write paths
// maintain these invariants transactionally; this startup check catches manual
// SQL edits, interrupted external maintenance, or on-disk corruption before the
// runtime begins serving semantic facts.
func (s *Store) validateStoreInvariants(ctx context.Context) error {
	var kind, subjectKey, scope, factID string
	err := s.db.QueryRowContext(ctx, `
		SELECT c.kind,c.subject_key,c.scope,c.fact_id
		FROM current_facts c
		LEFT JOIN facts f ON f.id=c.fact_id
		WHERE f.id IS NULL
		   OR c.kind<>f.fact_type
		   OR c.scope<>f.scope
		LIMIT 1`).Scan(&kind, &subjectKey, &scope, &factID)
	if err == nil {
		return fmt.Errorf("factstore: invalid current fact projection %s/%s/%s -> %s", kind, subjectKey, scope, factID)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("factstore: validate current fact projection: %w", err)
	}

	var componentID, dimension string
	var currentVersion, latestAccepted int64
	err = s.db.QueryRowContext(ctx, `
		WITH latest AS (
			SELECT component_id,dimension,
			       MAX(CASE WHEN state<>'CONFLICT' THEN version END) AS latest_version
			FROM responsibility_facts
			GROUP BY component_id,dimension
		)
		SELECT l.component_id,l.dimension,
		       COALESCE(rc.current_version,0),COALESCE(l.latest_version,0)
		FROM latest l
		LEFT JOIN responsibility_current rc
		  ON rc.component_id=l.component_id AND rc.dimension=l.dimension
		WHERE l.latest_version IS NULL
		   OR rc.current_version IS NULL
		   OR rc.current_version<>l.latest_version
		LIMIT 1`).Scan(&componentID, &dimension, &currentVersion, &latestAccepted)
	if err == nil {
		return fmt.Errorf("factstore: invalid current responsibility %s/%s current=%d latest accepted=%d",
			componentID, dimension, currentVersion, latestAccepted)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("factstore: validate current responsibility projection: %w", err)
	}
	return nil
}
