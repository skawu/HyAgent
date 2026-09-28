package factstore

const schemaVersion = 3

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
-- Relation/candidate facts may be recorded, but an unqualified candidate must
-- never become accepted responsibility truth merely because it is the first
-- value seen for a dimension. KNOWN responsibility therefore requires an
-- independently qualified provenance basis. Rich reference validation remains
-- the job of #93; this trigger is the storage-level fail-closed invariant.
CREATE TRIGGER IF NOT EXISTS responsibility_known_requires_accepted_basis
BEFORE INSERT ON responsibility_facts
WHEN NEW.state = 'KNOWN' AND COALESCE(
    json_extract(CAST(NEW.provenance_json AS TEXT), '$.basis_kind'),
    ''
) NOT IN (
    'human_evidence',
    'accepted_decision',
    'structured_fact',
    'official_contract',
    'accepted_fact',
    'derived_rule'
)
BEGIN
    SELECT RAISE(ABORT, 'factstore: known responsibility requires accepted provenance basis');
END;
`
