package factstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// validateStoreInvariants rejects a workspace that has structurally valid rows
// but no longer has coherent semantic history or Current Truth projections.
// Supported write paths maintain these invariants transactionally; this startup
// check catches manual SQL edits, interrupted external maintenance, or on-disk
// corruption before the runtime begins serving semantic facts.
func (s *Store) validateStoreInvariants(ctx context.Context) error {
	if err := s.validateResponsibilityHistory(ctx); err != nil {
		return err
	}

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

func (s *Store) validateResponsibilityHistory(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
		FROM responsibility_facts ORDER BY component_id,dimension,version`)
	if err != nil {
		return fmt.Errorf("factstore: read responsibility history for validation: %w", err)
	}
	defer rows.Close()

	type historyKey struct {
		component string
		dimension ResponsibilityDimension
	}
	history := make(map[historyKey][]ResponsibilityFact)
	for rows.Next() {
		f, err := scanResponsibility(rows)
		if err != nil {
			return fmt.Errorf("factstore: scan responsibility history: %w", err)
		}
		validated, err := validateImportedResponsibility(f)
		if err != nil {
			return fmt.Errorf("factstore: invalid responsibility %s/%s/v%d: %w", f.ComponentID, f.Dimension, f.Version, err)
		}
		if validated.State == ResponsibilityKnown || (validated.State == ResponsibilityUnknown && validated.Version > 1) {
			if err := validateAcceptedResponsibilityBasis(validated); err != nil {
				return fmt.Errorf("factstore: unqualified accepted responsibility %s/%s/v%d: %w", validated.ComponentID, validated.Dimension, validated.Version, err)
			}
		}
		key := historyKey{component: validated.ComponentID, dimension: validated.Dimension}
		history[key] = append(history[key], validated)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("factstore: read responsibility history: %w", err)
	}

	for key, facts := range history {
		for i, f := range facts {
			wantVersion := int64(i + 1)
			if f.Version != wantVersion {
				return fmt.Errorf("factstore: responsibility history %s/%s has version gap at %d, got %d", key.component, key.dimension, wantVersion, f.Version)
			}
			if f.Version == 1 {
				if f.State == ResponsibilityConflict || f.SupersedesVersion != nil {
					return fmt.Errorf("factstore: responsibility history %s/%s has invalid first version", key.component, key.dimension)
				}
				continue
			}
			if f.SupersedesVersion == nil || *f.SupersedesVersion <= 0 || *f.SupersedesVersion >= f.Version {
				return fmt.Errorf("factstore: responsibility history %s/%s/v%d has invalid supersedes version", key.component, key.dimension, f.Version)
			}
			parent := facts[*f.SupersedesVersion-1]
			if parent.Version != *f.SupersedesVersion || parent.State == ResponsibilityConflict {
				return fmt.Errorf("factstore: responsibility history %s/%s/v%d supersedes invalid parent v%d", key.component, key.dimension, f.Version, *f.SupersedesVersion)
			}
		}
	}
	return nil
}
