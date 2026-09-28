package factstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type ResponsibilityCurrentRef struct {
	ComponentID string                  `json:"component_id"`
	Dimension   ResponsibilityDimension `json:"dimension"`
	Version     int64                   `json:"version"`
}

type Snapshot struct {
	SchemaVersion         int                        `json:"schema_version"`
	Facts                 []Fact                     `json:"facts"`
	FactRelations         []FactRelation             `json:"fact_relations"`
	CurrentFacts          []CurrentFactRef            `json:"current_facts"`
	RelationFacts         []RelationFact             `json:"relation_facts"`
	ResponsibilityFacts   []ResponsibilityFact       `json:"responsibility_facts"`
	ResponsibilityCurrent []ResponsibilityCurrentRef `json:"responsibility_current"`
}

type responsibilityKey struct {
	ComponentID string
	Dimension   ResponsibilityDimension
}

func (s *Store) ExportSnapshot(ctx context.Context, w io.Writer) error {
	snap, err := s.snapshot(ctx)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(snap)
}

func (s *Store) snapshot(ctx context.Context) (Snapshot, error) {
	var out Snapshot
	v, err := s.SchemaVersion(ctx)
	if err != nil {
		return out, err
	}
	out.SchemaVersion = v

	rows, err := s.db.QueryContext(ctx, `SELECT id,fact_type,subject,scope,principal,occurred_at,recorded_at,lifecycle_state,
		authority_context,visibility,payload_json,payload_digest,provenance_json FROM facts ORDER BY id`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var f Fact
		var occurred, recorded string
		var payload, prov []byte
		if err := rows.Scan(&f.ID, &f.Type, &f.Subject, &f.Scope, &f.Principal, &occurred, &recorded,
			&f.LifecycleState, &f.AuthorityContext, &f.Visibility, &payload, &f.PayloadDigest, &prov); err != nil {
			rows.Close()
			return out, err
		}
		if digestBytes(payload) != f.PayloadDigest {
			rows.Close()
			return out, fmt.Errorf("factstore: fact %s payload digest mismatch during snapshot export", f.ID)
		}
		if _, err := normalizeRequiredProvenance(prov); err != nil {
			rows.Close()
			return out, fmt.Errorf("factstore: fact %s invalid provenance during snapshot export: %w", f.ID, err)
		}
		f.OccurredAt, f.RecordedAt = parseTime(occurred), parseTime(recorded)
		f.Payload, f.Provenance = append(json.RawMessage(nil), payload...), append(json.RawMessage(nil), prov...)
		out.Facts = append(out.Facts, f)
	}
	if err := rows.Close(); err != nil {
		return out, err
	}

	rows, err = s.db.QueryContext(ctx, `SELECT id,from_fact_id,relation_type,to_fact_id,provenance_json,recorded_at FROM fact_relations ORDER BY id`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var r FactRelation
		var prov []byte
		var recorded string
		if err := rows.Scan(&r.ID, &r.FromFactID, &r.Type, &r.ToFactID, &prov, &recorded); err != nil {
			rows.Close()
			return out, err
		}
		if _, err := normalizeRequiredProvenance(prov); err != nil {
			rows.Close()
			return out, fmt.Errorf("factstore: fact relation %s invalid provenance during snapshot export: %w", r.ID, err)
		}
		r.Provenance, r.RecordedAt = append(json.RawMessage(nil), prov...), parseTime(recorded)
		out.FactRelations = append(out.FactRelations, r)
	}
	if err := rows.Close(); err != nil {
		return out, err
	}

	rows, err = s.db.QueryContext(ctx, `SELECT kind,subject_key,scope,fact_id,updated_at FROM current_facts ORDER BY kind,subject_key,scope`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var r CurrentFactRef
		var updated string
		if err := rows.Scan(&r.Kind, &r.SubjectKey, &r.Scope, &r.FactID, &updated); err != nil {
			rows.Close()
			return out, err
		}
		r.UpdatedAt = parseTime(updated)
		out.CurrentFacts = append(out.CurrentFacts, r)
	}
	if err := rows.Close(); err != nil {
		return out, err
	}

	rows, err = s.db.QueryContext(ctx, `SELECT id,component_id,relation_type,target_id,value_json,provenance_json,recorded_at FROM relation_facts ORDER BY id`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var r RelationFact
		var value, prov []byte
		var recorded string
		if err := rows.Scan(&r.ID, &r.ComponentID, &r.Type, &r.TargetID, &value, &prov, &recorded); err != nil {
			rows.Close()
			return out, err
		}
		if _, err := normalizeRequiredProvenance(prov); err != nil {
			rows.Close()
			return out, fmt.Errorf("factstore: relation fact %s invalid provenance during snapshot export: %w", r.ID, err)
		}
		r.Value, r.Provenance, r.RecordedAt = append(json.RawMessage(nil), value...), append(json.RawMessage(nil), prov...), parseTime(recorded)
		out.RelationFacts = append(out.RelationFacts, r)
	}
	if err := rows.Close(); err != nil {
		return out, err
	}

	rows, err = s.db.QueryContext(ctx, `SELECT component_id,dimension,version,state,value,provenance_json,derivation_rule_id,supersedes_version,recorded_at
		FROM responsibility_facts ORDER BY component_id,dimension,version`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		f, err := scanResponsibility(rows)
		if err != nil {
			rows.Close()
			return out, err
		}
		if _, err := validateImportedResponsibility(f); err != nil {
			rows.Close()
			return out, fmt.Errorf("factstore: invalid responsibility during snapshot export: %w", err)
		}
		out.ResponsibilityFacts = append(out.ResponsibilityFacts, f)
	}
	if err := rows.Close(); err != nil {
		return out, err
	}

	rows, err = s.db.QueryContext(ctx, `SELECT component_id,dimension,current_version FROM responsibility_current ORDER BY component_id,dimension`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var r ResponsibilityCurrentRef
		var dim string
		if err := rows.Scan(&r.ComponentID, &dim, &r.Version); err != nil {
			rows.Close()
			return out, err
		}
		r.Dimension = ResponsibilityDimension(dim)
		out.ResponsibilityCurrent = append(out.ResponsibilityCurrent, r)
	}
	if err := rows.Close(); err != nil {
		return out, err
	}
	if err := validateSnapshotResponsibilityProjection(out); err != nil {
		return out, fmt.Errorf("factstore: cannot export inconsistent responsibility projection: %w", err)
	}
	return out, nil
}

func (s *Store) ImportSnapshot(ctx context.Context, r io.Reader) error {
	var snap Snapshot
	dec := json.NewDecoder(r)
	if err := dec.Decode(&snap); err != nil {
		return err
	}
	if snap.SchemaVersion != schemaVersion {
		return fmt.Errorf("factstore: snapshot schema %d incompatible with %d", snap.SchemaVersion, schemaVersion)
	}
	if err := validateSnapshotResponsibilityProjection(snap); err != nil {
		return fmt.Errorf("factstore: invalid responsibility projection in snapshot: %w", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM facts) +
		(SELECT COUNT(*) FROM fact_relations) +
		(SELECT COUNT(*) FROM current_facts) +
		(SELECT COUNT(*) FROM relation_facts) +
		(SELECT COUNT(*) FROM responsibility_facts) +
		(SELECT COUNT(*) FROM responsibility_current) +
		(SELECT COUNT(*) FROM fact_search)`).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return errors.New("factstore: import requires an empty semantic store")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, f := range snap.Facts {
		payload, err := normalizeJSON(f.Payload, `{}`)
		if err != nil {
			return err
		}
		if digestBytes(payload) != f.PayloadDigest {
			return fmt.Errorf("factstore: fact %s payload digest mismatch", f.ID)
		}
		prov, err := normalizeRequiredProvenance(f.Provenance)
		if err != nil {
			return fmt.Errorf("fact %s provenance: %w", f.ID, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO facts(id,fact_type,subject,scope,principal,occurred_at,recorded_at,lifecycle_state,authority_context,visibility,payload_json,payload_digest,provenance_json)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, f.ID, f.Type, f.Subject, f.Scope, f.Principal, timeText(f.OccurredAt), timeText(f.RecordedAt), f.LifecycleState,
			f.AuthorityContext, f.Visibility, payload, f.PayloadDigest, prov); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO fact_search(fact_id,fact_type,subject,content) VALUES(?,?,?,?)`, f.ID, f.Type, f.Subject, string(payload)); err != nil {
			return err
		}
	}
	for _, fr := range snap.FactRelations {
		prov, err := normalizeRequiredProvenance(fr.Provenance)
		if err != nil {
			return fmt.Errorf("fact relation %s provenance: %w", fr.ID, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO fact_relations(id,from_fact_id,relation_type,to_fact_id,provenance_json,recorded_at) VALUES(?,?,?,?,?,?)`,
			fr.ID, fr.FromFactID, fr.Type, fr.ToFactID, prov, timeText(fr.RecordedAt)); err != nil {
			return err
		}
	}
	for _, cur := range snap.CurrentFacts {
		if _, err := tx.ExecContext(ctx, `INSERT INTO current_facts(kind,subject_key,scope,fact_id,updated_at) VALUES(?,?,?,?,?)`,
			cur.Kind, cur.SubjectKey, cur.Scope, cur.FactID, timeText(cur.UpdatedAt)); err != nil {
			return err
		}
	}
	for _, rf := range snap.RelationFacts {
		value, err := normalizeJSON(rf.Value, `{}`)
		if err != nil {
			return fmt.Errorf("relation fact %s value: %w", rf.ID, err)
		}
		prov, err := normalizeRequiredProvenance(rf.Provenance)
		if err != nil {
			return fmt.Errorf("relation fact %s provenance: %w", rf.ID, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO relation_facts(id,component_id,relation_type,target_id,value_json,provenance_json,recorded_at) VALUES(?,?,?,?,?,?,?)`,
			rf.ID, rf.ComponentID, rf.Type, rf.TargetID, value, prov, timeText(rf.RecordedAt)); err != nil {
			return err
		}
	}
	for _, resp := range snap.ResponsibilityFacts {
		validated, err := validateImportedResponsibility(resp)
		if err != nil {
			return err
		}
		if err := insertResponsibilityTx(ctx, tx, validated); err != nil {
			return err
		}
	}
	for _, cur := range snap.ResponsibilityCurrent {
		if _, err := tx.ExecContext(ctx, `INSERT INTO responsibility_current(component_id,dimension,current_version) VALUES(?,?,?)`,
			cur.ComponentID, string(cur.Dimension), cur.Version); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func validateSnapshotResponsibilityProjection(snap Snapshot) error {
	latestAccepted := make(map[responsibilityKey]int64)
	hasHistory := make(map[responsibilityKey]bool)
	for _, f := range snap.ResponsibilityFacts {
		validated, err := validateImportedResponsibility(f)
		if err != nil {
			return err
		}
		key := responsibilityKey{ComponentID: validated.ComponentID, Dimension: validated.Dimension}
		hasHistory[key] = true
		if validated.State != ResponsibilityConflict && validated.Version > latestAccepted[key] {
			latestAccepted[key] = validated.Version
		}
	}

	currents := make(map[responsibilityKey]int64)
	for _, cur := range snap.ResponsibilityCurrent {
		if strings.TrimSpace(cur.ComponentID) == "" || strings.TrimSpace(string(cur.Dimension)) == "" || cur.Version <= 0 {
			return ErrInvalidResponsibility
		}
		key := responsibilityKey{ComponentID: cur.ComponentID, Dimension: cur.Dimension}
		if _, exists := currents[key]; exists {
			return fmt.Errorf("duplicate current responsibility %s/%s", cur.ComponentID, cur.Dimension)
		}
		if !hasHistory[key] {
			return fmt.Errorf("current responsibility %s/%s has no history", cur.ComponentID, cur.Dimension)
		}
		currents[key] = cur.Version
	}

	for key := range hasHistory {
		latest := latestAccepted[key]
		if latest <= 0 {
			return fmt.Errorf("responsibility %s/%s has no accepted non-conflict history", key.ComponentID, key.Dimension)
		}
		current, ok := currents[key]
		if !ok {
			return fmt.Errorf("responsibility %s/%s is missing current projection", key.ComponentID, key.Dimension)
		}
		if current != latest {
			return fmt.Errorf("responsibility %s/%s current=%d latest accepted=%d", key.ComponentID, key.Dimension, current, latest)
		}
	}
	return nil
}

func validateImportedResponsibility(f ResponsibilityFact) (ResponsibilityFact, error) {
	if strings.TrimSpace(f.ComponentID) == "" || strings.TrimSpace(string(f.Dimension)) == "" || f.Version <= 0 {
		return ResponsibilityFact{}, ErrInvalidResponsibility
	}
	if f.State != ResponsibilityKnown && f.State != ResponsibilityUnknown && f.State != ResponsibilityConflict {
		return ResponsibilityFact{}, ErrInvalidResponsibility
	}
	if f.State == ResponsibilityKnown || f.State == ResponsibilityConflict {
		if strings.TrimSpace(f.Value) == "" {
			return ResponsibilityFact{}, ErrInvalidResponsibility
		}
	}
	if f.State == ResponsibilityUnknown && strings.TrimSpace(f.Value) != "" {
		return ResponsibilityFact{}, ErrInvalidResponsibility
	}
	prov, err := normalizeRequiredProvenance(f.Provenance)
	if err != nil {
		return ResponsibilityFact{}, fmt.Errorf("responsibility %s/%s/v%d provenance: %w", f.ComponentID, f.Dimension, f.Version, err)
	}
	f.Provenance = append(json.RawMessage(nil), prov...)
	return f, nil
}

func (s *Store) CountFacts(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM facts").Scan(&n)
	return n, err
}
