package factstore

const schemaVersion = 11

const migrationV1 = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version INTEGER PRIMARY KEY,
    applied_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS facts (
    id TEXT PRIMARY KEY,
    fact_type TEXT NOT NULL,
    subject TEXT NOT NULL,
    scope TEXT NOT NULL DEFAULT '',
    principal TEXT NOT NULL DEFAULT '',
    occurred_at TEXT NOT NULL DEFAULT '',
    recorded_at TEXT NOT NULL,
    lifecycle_state TEXT NOT NULL DEFAULT '',
    authority_context TEXT NOT NULL DEFAULT '',
    visibility TEXT NOT NULL DEFAULT '',
    payload_json BLOB NOT NULL,
    payload_digest TEXT NOT NULL,
    provenance_json BLOB NOT NULL
);

CREATE TABLE IF NOT EXISTS fact_relations (
    id TEXT PRIMARY KEY,
    from_fact_id TEXT NOT NULL,
    relation_type TEXT NOT NULL,
    to_fact_id TEXT NOT NULL,
    provenance_json BLOB NOT NULL,
    recorded_at TEXT NOT NULL,
    FOREIGN KEY(from_fact_id) REFERENCES facts(id),
    FOREIGN KEY(to_fact_id) REFERENCES facts(id)
);

CREATE TABLE IF NOT EXISTS relation_facts (
    id TEXT PRIMARY KEY,
    component_id TEXT NOT NULL,
    relation_type TEXT NOT NULL,
    target_id TEXT NOT NULL DEFAULT '',
    value_json BLOB NOT NULL,
    provenance_json BLOB NOT NULL,
    recorded_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_relation_facts_component
    ON relation_facts(component_id, relation_type);

CREATE TABLE IF NOT EXISTS responsibility_facts (
    component_id TEXT NOT NULL,
    dimension TEXT NOT NULL,
    version INTEGER NOT NULL,
    state TEXT NOT NULL CHECK(state IN ('KNOWN','UNKNOWN','CONFLICT')),
    value TEXT NOT NULL DEFAULT '',
    provenance_json BLOB NOT NULL,
    derivation_rule_id TEXT NOT NULL DEFAULT '',
    supersedes_version INTEGER,
    recorded_at TEXT NOT NULL,
    PRIMARY KEY(component_id, dimension, version)
);

CREATE TABLE IF NOT EXISTS responsibility_current (
    component_id TEXT NOT NULL,
    dimension TEXT NOT NULL,
    current_version INTEGER NOT NULL,
    PRIMARY KEY(component_id, dimension),
    FOREIGN KEY(component_id, dimension, current_version)
      REFERENCES responsibility_facts(component_id, dimension, version)
);

CREATE TABLE IF NOT EXISTS outbox (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL,
    payload_json BLOB NOT NULL,
    created_at TEXT NOT NULL,
    delivered_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS inbox (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL,
    payload_json BLOB NOT NULL,
    received_at TEXT NOT NULL,
    applied_at TEXT NOT NULL DEFAULT ''
);

CREATE VIRTUAL TABLE IF NOT EXISTS fact_search USING fts5(
    fact_id UNINDEXED,
    fact_type UNINDEXED,
    subject,
    content
);
`

const migrationV2 = `
CREATE TABLE IF NOT EXISTS current_facts (
    kind TEXT NOT NULL,
    subject_key TEXT NOT NULL,
    scope TEXT NOT NULL DEFAULT '',
    fact_id TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY(kind, subject_key, scope),
    FOREIGN KEY(fact_id) REFERENCES facts(id)
);
`

const migrationV3 = `
CREATE TABLE _migration_v3_responsibility_guard (ok INTEGER NOT NULL CHECK(ok = 1));
INSERT INTO _migration_v3_responsibility_guard(ok)
SELECT 0 FROM responsibility_facts
WHERE state = 'KNOWN'
  AND COALESCE(json_extract(CAST(provenance_json AS TEXT), '$.basis_kind'), '')
      NOT IN ('human_evidence','accepted_decision','structured_fact','official_contract','accepted_fact','derived_rule')
LIMIT 1;
DROP TABLE _migration_v3_responsibility_guard;

CREATE TRIGGER IF NOT EXISTS responsibility_known_requires_accepted_basis
BEFORE INSERT ON responsibility_facts
WHEN NEW.state = 'KNOWN' AND COALESCE(json_extract(CAST(NEW.provenance_json AS TEXT), '$.basis_kind'), '')
    NOT IN ('human_evidence','accepted_decision','structured_fact','official_contract','accepted_fact','derived_rule')
BEGIN
    SELECT RAISE(ABORT, 'factstore: known responsibility requires accepted provenance basis');
END;
`

const migrationV4 = `
CREATE TABLE _migration_v4_responsibility_guard (ok INTEGER NOT NULL CHECK(ok = 1));
INSERT INTO _migration_v4_responsibility_guard(ok)
SELECT 0 FROM responsibility_facts
WHERE state = 'KNOWN'
  AND (
      TRIM(COALESCE(json_extract(CAST(provenance_json AS TEXT), '$.source'), '')) = ''
      OR (
          COALESCE(json_extract(CAST(provenance_json AS TEXT), '$.basis_kind'), '') IN ('structured_fact','derived_rule')
          AND TRIM(derivation_rule_id) = ''
      )
  )
LIMIT 1;
DROP TABLE _migration_v4_responsibility_guard;

CREATE TRIGGER IF NOT EXISTS responsibility_known_requires_complete_basis
BEFORE INSERT ON responsibility_facts
WHEN NEW.state = 'KNOWN' AND (
    TRIM(COALESCE(json_extract(CAST(NEW.provenance_json AS TEXT), '$.source'), '')) = ''
    OR (
        COALESCE(json_extract(CAST(NEW.provenance_json AS TEXT), '$.basis_kind'), '') IN ('structured_fact','derived_rule')
        AND TRIM(NEW.derivation_rule_id) = ''
    )
)
BEGIN
    SELECT RAISE(ABORT, 'factstore: known responsibility requires source and derivation rule when applicable');
END;

CREATE TRIGGER IF NOT EXISTS fact_relation_requires_provenance
BEFORE INSERT ON fact_relations
WHEN LOWER(TRIM(CAST(NEW.provenance_json AS TEXT))) IN ('','[]','{}','null')
BEGIN
    SELECT RAISE(ABORT, 'factstore: fact relation provenance is required');
END;

CREATE TRIGGER IF NOT EXISTS relation_fact_requires_provenance
BEFORE INSERT ON relation_facts
WHEN LOWER(TRIM(CAST(NEW.provenance_json AS TEXT))) IN ('','[]','{}','null')
BEGIN
    SELECT RAISE(ABORT, 'factstore: relation fact provenance is required');
END;
`

const migrationV5 = `
CREATE TABLE _migration_v5_traceability_guard (ok INTEGER NOT NULL CHECK(ok = 1));
INSERT INTO _migration_v5_traceability_guard(ok)
SELECT 0 FROM facts WHERE LOWER(TRIM(CAST(provenance_json AS TEXT))) IN ('','[]','{}','null') LIMIT 1;
INSERT INTO _migration_v5_traceability_guard(ok)
SELECT 0 FROM fact_relations WHERE LOWER(TRIM(CAST(provenance_json AS TEXT))) IN ('','[]','{}','null') LIMIT 1;
INSERT INTO _migration_v5_traceability_guard(ok)
SELECT 0 FROM relation_facts WHERE LOWER(TRIM(CAST(provenance_json AS TEXT))) IN ('','[]','{}','null') LIMIT 1;
INSERT INTO _migration_v5_traceability_guard(ok)
SELECT 0
FROM responsibility_current rc
JOIN responsibility_facts rf
  ON rf.component_id=rc.component_id
 AND rf.dimension=rc.dimension
 AND rf.version=rc.current_version
WHERE rf.state='CONFLICT'
LIMIT 1;
DROP TABLE _migration_v5_traceability_guard;

CREATE TRIGGER IF NOT EXISTS fact_requires_provenance
BEFORE INSERT ON facts
WHEN LOWER(TRIM(CAST(NEW.provenance_json AS TEXT))) IN ('','[]','{}','null')
BEGIN
    SELECT RAISE(ABORT, 'factstore: fact provenance is required');
END;

CREATE TRIGGER IF NOT EXISTS responsibility_current_rejects_conflict_insert
BEFORE INSERT ON responsibility_current
WHEN EXISTS (
    SELECT 1 FROM responsibility_facts rf
    WHERE rf.component_id=NEW.component_id
      AND rf.dimension=NEW.dimension
      AND rf.version=NEW.current_version
      AND rf.state='CONFLICT'
)
BEGIN
    SELECT RAISE(ABORT, 'factstore: conflict cannot become current responsibility');
END;

CREATE TRIGGER IF NOT EXISTS responsibility_current_rejects_conflict_update
BEFORE UPDATE OF current_version ON responsibility_current
WHEN EXISTS (
    SELECT 1 FROM responsibility_facts rf
    WHERE rf.component_id=NEW.component_id
      AND rf.dimension=NEW.dimension
      AND rf.version=NEW.current_version
      AND rf.state='CONFLICT'
)
BEGIN
    SELECT RAISE(ABORT, 'factstore: conflict cannot become current responsibility');
END;
`

const migrationV6 = `
CREATE TABLE _migration_v6_provenance_guard (ok INTEGER NOT NULL CHECK(ok = 1));
INSERT INTO _migration_v6_provenance_guard(ok)
SELECT 0 FROM facts WHERE
CASE
  WHEN json_valid(CAST(provenance_json AS TEXT)) = 0 THEN 1
  WHEN json_type(CAST(provenance_json AS TEXT)) = 'object' THEN NOT EXISTS(SELECT 1 FROM json_each(CAST(provenance_json AS TEXT)))
  WHEN json_type(CAST(provenance_json AS TEXT)) = 'array' THEN json_array_length(CAST(provenance_json AS TEXT)) = 0
  ELSE 1
END LIMIT 1;
INSERT INTO _migration_v6_provenance_guard(ok)
SELECT 0 FROM fact_relations WHERE
CASE
  WHEN json_valid(CAST(provenance_json AS TEXT)) = 0 THEN 1
  WHEN json_type(CAST(provenance_json AS TEXT)) = 'object' THEN NOT EXISTS(SELECT 1 FROM json_each(CAST(provenance_json AS TEXT)))
  WHEN json_type(CAST(provenance_json AS TEXT)) = 'array' THEN json_array_length(CAST(provenance_json AS TEXT)) = 0
  ELSE 1
END LIMIT 1;
INSERT INTO _migration_v6_provenance_guard(ok)
SELECT 0 FROM relation_facts WHERE
CASE
  WHEN json_valid(CAST(provenance_json AS TEXT)) = 0 THEN 1
  WHEN json_type(CAST(provenance_json AS TEXT)) = 'object' THEN NOT EXISTS(SELECT 1 FROM json_each(CAST(provenance_json AS TEXT)))
  WHEN json_type(CAST(provenance_json AS TEXT)) = 'array' THEN json_array_length(CAST(provenance_json AS TEXT)) = 0
  ELSE 1
END LIMIT 1;
INSERT INTO _migration_v6_provenance_guard(ok)
SELECT 0 FROM responsibility_facts WHERE
CASE
  WHEN json_valid(CAST(provenance_json AS TEXT)) = 0 THEN 1
  WHEN json_type(CAST(provenance_json AS TEXT)) = 'object' THEN NOT EXISTS(SELECT 1 FROM json_each(CAST(provenance_json AS TEXT)))
  WHEN json_type(CAST(provenance_json AS TEXT)) = 'array' THEN json_array_length(CAST(provenance_json AS TEXT)) = 0
  ELSE 1
END LIMIT 1;
DROP TABLE _migration_v6_provenance_guard;

DROP TRIGGER IF EXISTS fact_requires_provenance;
DROP TRIGGER IF EXISTS fact_relation_requires_provenance;
DROP TRIGGER IF EXISTS relation_fact_requires_provenance;

CREATE TRIGGER fact_requires_provenance
BEFORE INSERT ON facts
WHEN CASE
  WHEN json_valid(CAST(NEW.provenance_json AS TEXT)) = 0 THEN 1
  WHEN json_type(CAST(NEW.provenance_json AS TEXT)) = 'object' THEN NOT EXISTS(SELECT 1 FROM json_each(CAST(NEW.provenance_json AS TEXT)))
  WHEN json_type(CAST(NEW.provenance_json AS TEXT)) = 'array' THEN json_array_length(CAST(NEW.provenance_json AS TEXT)) = 0
  ELSE 1
END
BEGIN SELECT RAISE(ABORT, 'factstore: fact provenance must be non-empty structured JSON'); END;

CREATE TRIGGER fact_relation_requires_provenance
BEFORE INSERT ON fact_relations
WHEN CASE
  WHEN json_valid(CAST(NEW.provenance_json AS TEXT)) = 0 THEN 1
  WHEN json_type(CAST(NEW.provenance_json AS TEXT)) = 'object' THEN NOT EXISTS(SELECT 1 FROM json_each(CAST(NEW.provenance_json AS TEXT)))
  WHEN json_type(CAST(NEW.provenance_json AS TEXT)) = 'array' THEN json_array_length(CAST(NEW.provenance_json AS TEXT)) = 0
  ELSE 1
END
BEGIN SELECT RAISE(ABORT, 'factstore: fact relation provenance must be non-empty structured JSON'); END;

CREATE TRIGGER relation_fact_requires_provenance
BEFORE INSERT ON relation_facts
WHEN CASE
  WHEN json_valid(CAST(NEW.provenance_json AS TEXT)) = 0 THEN 1
  WHEN json_type(CAST(NEW.provenance_json AS TEXT)) = 'object' THEN NOT EXISTS(SELECT 1 FROM json_each(CAST(NEW.provenance_json AS TEXT)))
  WHEN json_type(CAST(NEW.provenance_json AS TEXT)) = 'array' THEN json_array_length(CAST(NEW.provenance_json AS TEXT)) = 0
  ELSE 1
END
BEGIN SELECT RAISE(ABORT, 'factstore: relation fact provenance must be non-empty structured JSON'); END;

CREATE TRIGGER responsibility_fact_requires_provenance
BEFORE INSERT ON responsibility_facts
WHEN CASE
  WHEN json_valid(CAST(NEW.provenance_json AS TEXT)) = 0 THEN 1
  WHEN json_type(CAST(NEW.provenance_json AS TEXT)) = 'object' THEN NOT EXISTS(SELECT 1 FROM json_each(CAST(NEW.provenance_json AS TEXT)))
  WHEN json_type(CAST(NEW.provenance_json AS TEXT)) = 'array' THEN json_array_length(CAST(NEW.provenance_json AS TEXT)) = 0
  ELSE 1
END
BEGIN SELECT RAISE(ABORT, 'factstore: responsibility provenance must be non-empty structured JSON'); END;
`

const migrationV7 = `
CREATE TABLE _migration_v7_current_guard (ok INTEGER NOT NULL CHECK(ok = 1));
INSERT INTO _migration_v7_current_guard(ok)
SELECT 0
FROM current_facts c
LEFT JOIN facts f ON f.id=c.fact_id
WHERE f.id IS NULL
   OR TRIM(c.kind)=''
   OR TRIM(c.subject_key)=''
   OR c.kind<>f.fact_type
   OR c.scope<>f.scope
LIMIT 1;
DROP TABLE _migration_v7_current_guard;

CREATE TABLE _migration_v7_identity_guard (ok INTEGER NOT NULL CHECK(ok = 1));
INSERT INTO _migration_v7_identity_guard(ok)
SELECT 0 FROM facts WHERE TRIM(id)='' OR TRIM(fact_type)='' OR TRIM(subject)='' LIMIT 1;
INSERT INTO _migration_v7_identity_guard(ok)
SELECT 0 FROM fact_relations WHERE TRIM(id)='' OR TRIM(from_fact_id)='' OR TRIM(relation_type)='' OR TRIM(to_fact_id)='' LIMIT 1;
INSERT INTO _migration_v7_identity_guard(ok)
SELECT 0 FROM relation_facts WHERE TRIM(id)='' OR TRIM(component_id)='' OR TRIM(relation_type)='' LIMIT 1;
INSERT INTO _migration_v7_identity_guard(ok)
SELECT 0 FROM responsibility_facts WHERE TRIM(component_id)='' OR TRIM(dimension)='' OR version<=0 LIMIT 1;
DROP TABLE _migration_v7_identity_guard;

CREATE TRIGGER fact_identity_required
BEFORE INSERT ON facts
WHEN TRIM(NEW.id)='' OR TRIM(NEW.fact_type)='' OR TRIM(NEW.subject)=''
BEGIN SELECT RAISE(ABORT, 'factstore: fact id/type/subject are required'); END;

CREATE TRIGGER fact_relation_identity_required
BEFORE INSERT ON fact_relations
WHEN TRIM(NEW.id)='' OR TRIM(NEW.from_fact_id)='' OR TRIM(NEW.relation_type)='' OR TRIM(NEW.to_fact_id)=''
BEGIN SELECT RAISE(ABORT, 'factstore: fact relation identity is required'); END;

CREATE TRIGGER relation_fact_identity_required
BEFORE INSERT ON relation_facts
WHEN TRIM(NEW.id)='' OR TRIM(NEW.component_id)='' OR TRIM(NEW.relation_type)=''
BEGIN SELECT RAISE(ABORT, 'factstore: relation fact identity is required'); END;

CREATE TRIGGER responsibility_fact_identity_required
BEFORE INSERT ON responsibility_facts
WHEN TRIM(NEW.component_id)='' OR TRIM(NEW.dimension)='' OR NEW.version<=0
BEGIN SELECT RAISE(ABORT, 'factstore: responsibility identity/version is required'); END;

CREATE TRIGGER current_fact_projection_required
BEFORE INSERT ON current_facts
WHEN TRIM(NEW.kind)=''
  OR TRIM(NEW.subject_key)=''
  OR NOT EXISTS (
      SELECT 1 FROM facts f
      WHERE f.id=NEW.fact_id AND f.fact_type=NEW.kind AND f.scope=NEW.scope
  )
BEGIN SELECT RAISE(ABORT, 'factstore: current fact projection must match fact type and scope'); END;

CREATE TRIGGER current_fact_projection_update_required
BEFORE UPDATE ON current_facts
WHEN NEW.kind<>OLD.kind
  OR NEW.subject_key<>OLD.subject_key
  OR NEW.scope<>OLD.scope
  OR NOT EXISTS (
      SELECT 1 FROM facts f
      WHERE f.id=NEW.fact_id AND f.fact_type=NEW.kind AND f.scope=NEW.scope
  )
BEGIN SELECT RAISE(ABORT, 'factstore: current fact identity is immutable and projection must match fact type/scope'); END;

CREATE TRIGGER current_fact_no_delete
BEFORE DELETE ON current_facts
BEGIN SELECT RAISE(ABORT, 'factstore: current fact pointer cannot be deleted; materialize a new current fact instead'); END;

CREATE TRIGGER responsibility_current_identity_immutable
BEFORE UPDATE ON responsibility_current
WHEN NEW.component_id<>OLD.component_id OR NEW.dimension<>OLD.dimension
BEGIN SELECT RAISE(ABORT, 'factstore: responsibility current identity is immutable'); END;

CREATE TRIGGER responsibility_current_no_delete
BEFORE DELETE ON responsibility_current
BEGIN SELECT RAISE(ABORT, 'factstore: current responsibility cannot be deleted; materialize UNKNOWN or a new accepted fact'); END;

CREATE TRIGGER facts_append_only_update BEFORE UPDATE ON facts
BEGIN SELECT RAISE(ABORT, 'factstore: facts are append-only'); END;
CREATE TRIGGER facts_append_only_delete BEFORE DELETE ON facts
BEGIN SELECT RAISE(ABORT, 'factstore: facts are append-only'); END;
CREATE TRIGGER fact_relations_append_only_update BEFORE UPDATE ON fact_relations
BEGIN SELECT RAISE(ABORT, 'factstore: fact relations are append-only'); END;
CREATE TRIGGER fact_relations_append_only_delete BEFORE DELETE ON fact_relations
BEGIN SELECT RAISE(ABORT, 'factstore: fact relations are append-only'); END;
CREATE TRIGGER relation_facts_append_only_update BEFORE UPDATE ON relation_facts
BEGIN SELECT RAISE(ABORT, 'factstore: relation facts are append-only'); END;
CREATE TRIGGER relation_facts_append_only_delete BEFORE DELETE ON relation_facts
BEGIN SELECT RAISE(ABORT, 'factstore: relation facts are append-only'); END;
CREATE TRIGGER responsibility_facts_append_only_update BEFORE UPDATE ON responsibility_facts
BEGIN SELECT RAISE(ABORT, 'factstore: responsibility facts are append-only'); END;
CREATE TRIGGER responsibility_facts_append_only_delete BEFORE DELETE ON responsibility_facts
BEGIN SELECT RAISE(ABORT, 'factstore: responsibility facts are append-only'); END;
`

const migrationV8 = `
CREATE TABLE _migration_v8_responsibility_guard (ok INTEGER NOT NULL CHECK(ok = 1));
INSERT INTO _migration_v8_responsibility_guard(ok)
SELECT 0
FROM responsibility_facts rf
WHERE (rf.state='UNKNOWN' AND TRIM(rf.value)<>'')
   OR (rf.state IN ('KNOWN','CONFLICT') AND TRIM(rf.value)='')
   OR (rf.state='CONFLICT' AND rf.version=1)
   OR (rf.version=1 AND rf.supersedes_version IS NOT NULL)
   OR (rf.version>1 AND (
       rf.supersedes_version IS NULL
       OR rf.supersedes_version>=rf.version
       OR NOT EXISTS (
           SELECT 1 FROM responsibility_facts prev
           WHERE prev.component_id=rf.component_id
             AND prev.dimension=rf.dimension
             AND prev.version=rf.version-1
       )
       OR NOT EXISTS (
           SELECT 1 FROM responsibility_facts parent
           WHERE parent.component_id=rf.component_id
             AND parent.dimension=rf.dimension
             AND parent.version=rf.supersedes_version
             AND parent.state<>'CONFLICT'
       )
   ))
LIMIT 1;
DROP TABLE _migration_v8_responsibility_guard;

CREATE TRIGGER responsibility_state_value_required
BEFORE INSERT ON responsibility_facts
WHEN (NEW.state='UNKNOWN' AND TRIM(NEW.value)<>'')
  OR (NEW.state IN ('KNOWN','CONFLICT') AND TRIM(NEW.value)='')
  OR (NEW.state='CONFLICT' AND NEW.version=1)
BEGIN SELECT RAISE(ABORT, 'factstore: responsibility state/value combination is invalid'); END;

CREATE TRIGGER responsibility_history_lineage_required
BEFORE INSERT ON responsibility_facts
WHEN (NEW.version=1 AND NEW.supersedes_version IS NOT NULL)
   OR (NEW.version>1 AND (
       NEW.supersedes_version IS NULL
       OR NEW.supersedes_version>=NEW.version
       OR NOT EXISTS (
           SELECT 1 FROM responsibility_facts prev
           WHERE prev.component_id=NEW.component_id
             AND prev.dimension=NEW.dimension
             AND prev.version=NEW.version-1
       )
       OR NOT EXISTS (
           SELECT 1 FROM responsibility_facts parent
           WHERE parent.component_id=NEW.component_id
             AND parent.dimension=NEW.dimension
             AND parent.version=NEW.supersedes_version
             AND parent.state<>'CONFLICT'
       )
   ))
BEGIN SELECT RAISE(ABORT, 'factstore: responsibility history lineage is invalid'); END;
`

const migrationV9 = `
CREATE TABLE _migration_v9_current_guard (ok INTEGER NOT NULL CHECK(ok = 1));
INSERT INTO _migration_v9_current_guard(ok)
SELECT 0
FROM responsibility_current rc
JOIN responsibility_facts current_rf
  ON current_rf.component_id=rc.component_id
 AND current_rf.dimension=rc.dimension
 AND current_rf.version=rc.current_version
WHERE current_rf.state='CONFLICT'
   OR EXISTS (
       SELECT 1 FROM responsibility_facts newer
       WHERE newer.component_id=rc.component_id
         AND newer.dimension=rc.dimension
         AND newer.state<>'CONFLICT'
         AND newer.version>rc.current_version
   )
LIMIT 1;
DROP TABLE _migration_v9_current_guard;

CREATE TRIGGER responsibility_current_latest_accepted_insert
BEFORE INSERT ON responsibility_current
WHEN EXISTS (
    SELECT 1 FROM responsibility_facts newer
    WHERE newer.component_id=NEW.component_id
      AND newer.dimension=NEW.dimension
      AND newer.state<>'CONFLICT'
      AND newer.version>NEW.current_version
)
BEGIN SELECT RAISE(ABORT, 'factstore: current responsibility must reference latest accepted history'); END;

CREATE TRIGGER responsibility_current_latest_accepted_update
BEFORE UPDATE OF current_version ON responsibility_current
WHEN EXISTS (
    SELECT 1 FROM responsibility_facts newer
    WHERE newer.component_id=NEW.component_id
      AND newer.dimension=NEW.dimension
      AND newer.state<>'CONFLICT'
      AND newer.version>NEW.current_version
)
BEGIN SELECT RAISE(ABORT, 'factstore: current responsibility must reference latest accepted history'); END;
`

const migrationV10 = `
CREATE TABLE _migration_v10_unknown_guard (ok INTEGER NOT NULL CHECK(ok = 1));
INSERT INTO _migration_v10_unknown_guard(ok)
SELECT 0
FROM responsibility_facts rf
WHERE rf.state='UNKNOWN'
  AND rf.version>1
  AND (
      TRIM(COALESCE(json_extract(CAST(rf.provenance_json AS TEXT), '$.source'), ''))=''
      OR COALESCE(json_extract(CAST(rf.provenance_json AS TEXT), '$.basis_kind'), '')
         NOT IN ('human_evidence','accepted_decision','structured_fact','official_contract','accepted_fact','derived_rule')
      OR (
          COALESCE(json_extract(CAST(rf.provenance_json AS TEXT), '$.basis_kind'), '') IN ('structured_fact','derived_rule')
          AND TRIM(rf.derivation_rule_id)=''
      )
  )
LIMIT 1;
DROP TABLE _migration_v10_unknown_guard;

CREATE TRIGGER responsibility_unknown_transition_requires_accepted_basis
BEFORE INSERT ON responsibility_facts
WHEN NEW.state='UNKNOWN'
 AND NEW.version>1
 AND (
     TRIM(COALESCE(json_extract(CAST(NEW.provenance_json AS TEXT), '$.source'), ''))=''
     OR COALESCE(json_extract(CAST(NEW.provenance_json AS TEXT), '$.basis_kind'), '')
        NOT IN ('human_evidence','accepted_decision','structured_fact','official_contract','accepted_fact','derived_rule')
     OR (
         COALESCE(json_extract(CAST(NEW.provenance_json AS TEXT), '$.basis_kind'), '') IN ('structured_fact','derived_rule')
         AND TRIM(NEW.derivation_rule_id)=''
     )
 )
BEGIN SELECT RAISE(ABORT, 'factstore: responsibility retraction to UNKNOWN requires accepted basis'); END;
`

const migrationV11 = `
-- Every responsibility history entry after v1 must refer to the accepted
-- Current Truth that existed immediately before the candidate was recorded.
-- Conflict rows may advance history version, but never accepted current, so a
-- later accepted row legitimately skips conflict versions while superseding the
-- latest prior non-CONFLICT version.
CREATE TABLE _migration_v11_lineage_guard (ok INTEGER NOT NULL CHECK(ok = 1));
INSERT INTO _migration_v11_lineage_guard(ok)
SELECT 0
FROM responsibility_facts rf
WHERE rf.version>1
  AND rf.supersedes_version <> (
      SELECT MAX(prev.version)
      FROM responsibility_facts prev
      WHERE prev.component_id=rf.component_id
        AND prev.dimension=rf.dimension
        AND prev.version<rf.version
        AND prev.state<>'CONFLICT'
  )
LIMIT 1;
DROP TABLE _migration_v11_lineage_guard;

CREATE TRIGGER responsibility_supersedes_latest_accepted
BEFORE INSERT ON responsibility_facts
WHEN NEW.version>1
 AND (
     NEW.supersedes_version IS NULL
     OR NEW.supersedes_version <> (
         SELECT MAX(prev.version)
         FROM responsibility_facts prev
         WHERE prev.component_id=NEW.component_id
           AND prev.dimension=NEW.dimension
           AND prev.version<NEW.version
           AND prev.state<>'CONFLICT'
     )
 )
BEGIN SELECT RAISE(ABORT, 'factstore: responsibility must supersede latest accepted history'); END;
`
