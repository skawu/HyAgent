use std::collections::{HashMap, HashSet};
use std::path::Path;
use std::time::{Duration, SystemTime, UNIX_EPOCH};

use rusqlite::{
    params, Connection, OpenFlags, OptionalExtension, Transaction, TransactionBehavior,
};
use serde_json::json;
use sha2::{Digest, Sha256};
use thiserror::Error;

use crate::types::{
    Attempt, AttemptId, DecisionId, DecisionSource, EffectIntent, EffectIntentId, Event,
    EvidenceId, EvidenceRecord, Goal, GoalId, GoalRevision, GoalSnapshot, GrantRecordId,
    GrantReference, Project, ProjectId, RejectedProposal, RejectedProposalId, WorkItem, WorkItemId,
    WorkItemRevision, WorkItemSnapshot,
};

#[derive(Debug, Error)]
pub enum Error {
    #[error("SQLite operation failed: {0}")]
    Sql(#[from] rusqlite::Error),
    #[error("I/O operation failed: {0}")]
    Io(#[from] std::io::Error),
    #[error("stored object identity is invalid: {0}")]
    Uuid(#[from] uuid::Error),
    #[error("invalid input: {0}")]
    InvalidInput(&'static str),
    #[error("object not found: {0}")]
    NotFound(&'static str),
    #[error("object is outside the requested project or parent identity")]
    ScopeMismatch,
    #[error("revision conflict: expected {expected}, current {current}")]
    RevisionConflict { expected: i64, current: i64 },
    #[error("idempotency key reused for a different request")]
    IdempotencyConflict,
    #[error("database schema version {0} is newer than this binary")]
    NewerSchema(i64),
    #[error("append-only audit digest mismatch at event {0}")]
    AuditMismatch(i64),
    #[error("local database integrity failure: {0}")]
    IntegrityFailure(&'static str),
    #[error(
        "existing database is uninitialized: refusing to recreate an empty engineering history"
    )]
    UninitializedDatabase,
}
pub type Result<T> = std::result::Result<T, Error>;
const CURRENT_SCHEMA_VERSION: i64 = 5;

/// Single local SQLite authority for WK-03 data. External side effects and ALLOW
/// decisions are expressly absent. Open one Store per actor/process; SQLite
/// serializes writes using an IMMEDIATE transaction with a finite busy timeout.
pub struct Store {
    conn: Connection,
}

/// Refuse a redirected parent before initialize() CREATE_NEW can leave a
/// database file in an unintended location. This preflight is deliberately
/// conservative and does not claim to defeat concurrent path swapping:
/// deployments must restrict write access to every ancestor directory.
fn reject_initializer_symlink_components(path: &Path, include_leaf: bool) -> Result<()> {
    // When the caller passes a database file path, only ancestor directory
    // components are inspected here: the leaf is validated in
    // open_internal(), which reports the more specific "must be a regular
    // file, not a symlink" contract for a redirected authority database.
    // When the caller passes a directory path (a backup output directory),
    // the leaf IS the directory of interest and must be inspected too.
    let scanned = if include_leaf {
        path
    } else {
        match path.parent() {
            Some(parent) => parent,
            None => return Ok(()),
        }
    };
    let mut prefix = std::path::PathBuf::new();
    for component in scanned.components() {
        prefix.push(component.as_os_str());
        match std::fs::symlink_metadata(&prefix) {
            Ok(metadata) if metadata.file_type().is_symlink() => {
                return Err(Error::InvalidInput(
                    "New authority path must not traverse a symbolic link",
                ));
            }
            Ok(_) => {}
            Err(error) if error.kind() == std::io::ErrorKind::NotFound => {}
            Err(error) => return Err(Error::Io(error)),
        }
    }
    Ok(())
}

/// Atomically create a new local authority file without exposing it to
/// unrelated OS users on Unix. On Windows the containing directory's ACL
/// remains the access-control authority; that must be validated on Windows.
fn create_private_new_file(path: &Path) -> std::io::Result<std::fs::File> {
    let mut options = std::fs::OpenOptions::new();
    options.write(true).create_new(true);
    #[cfg(unix)]
    {
        use std::os::unix::fs::OpenOptionsExt;
        options.mode(0o600);
    }
    options.open(path)
}

fn now_ms() -> i64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap_or_default()
        .as_millis()
        .min(i64::MAX as u128) as i64
}

fn required(value: &str, message: &'static str) -> Result<()> {
    if value.trim().is_empty() {
        Err(Error::InvalidInput(message))
    } else {
        Ok(())
    }
}

/**
 * The count of protection triggers alone is not an integrity check: a missing
 * guard could be replaced by a no-op trigger with the same protect_* prefix,
 * leaving the count unchanged. Check each immutable table's UPDATE and DELETE
 * guard against the actual versioned schema definition.
 *
 * This is a fail-closed local schema check, not protection against an OS/DB
 * administrator who can rewrite both the database and its external evidence.
 */
fn compact_schema_sql(statement: &str) -> String {
    statement
        .chars()
        .filter(|ch| !ch.is_ascii_whitespace())
        .map(|ch| ch.to_ascii_lowercase())
        .collect()
}

fn verify_append_only_guards(conn: &Connection) -> Result<()> {
    const PROTECTED: &[(&str, &str)] = &[
        ("idempotency", "idempotency"),
        ("goal_revision", "goal_revisions"),
        ("work_item_revision", "work_item_revisions"),
        ("attempt", "attempts"),
        ("decision", "decisions"),
        ("grant", "grant_records"),
        ("evidence", "evidence"),
        ("intent", "effect_intents"),
        ("event", "events"),
        ("rejection", "rejected_proposals"),
    ];
    let count: i64 = conn.query_row(
        "SELECT COUNT(*) FROM sqlite_master WHERE type='trigger' AND name LIKE 'protect_%'",
        [],
        |row| row.get(0),
    )?;
    if count != 20 {
        return Err(Error::IntegrityFailure(
            "append-only trigger set incomplete",
        ));
    }
    // Only the 20 versioned immutable-record guards are authorized. An extra
    // trigger can silently rewrite mutable project/goal fields during otherwise
    // valid Store transactions, bypassing the expected event semantics.
    let all_triggers: i64 = conn.query_row(
        "SELECT COUNT(*) FROM sqlite_master WHERE type='trigger'",
        [],
        |row| row.get(0),
    )?;
    if all_triggers != 20 {
        return Err(Error::IntegrityFailure(
            "unexpected SQLite trigger outside versioned schema",
        ));
    }

    // SQLite retains the original CREATE TRIGGER SQL in sqlite_master.
    // Only insignificant ASCII whitespace and keyword case may vary.
    for &(stem, table) in PROTECTED {
        for operation in ["UPDATE", "DELETE"] {
            let name = format!("protect_{stem}_{}", operation.to_ascii_lowercase());
            let actual: Option<String> = conn.query_row(
                "SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?1 AND tbl_name=?2",
                params![&name, table],
                |row| row.get(0),
            ).optional()?;
            let expected = format!(
                "CREATE TRIGGER {name} BEFORE {operation} ON {table} BEGIN SELECT RAISE(ABORT,'append-only'); END"
            );
            match actual {
                Some(definition)
                    if compact_schema_sql(&definition) == compact_schema_sql(&expected) => {}
                _ => {
                    return Err(Error::IntegrityFailure(
                        "append-only trigger definition mismatch",
                    ))
                }
            }
        }
    }
    Ok(())
}

/// V4's audit lookup index is a required versioned schema element: if it is
/// silently dropped or recreated with different key order, recovery checks can
/// regress to expensive scans without reporting a degraded store.
fn verify_v4_audit_index(conn: &Connection) -> Result<()> {
    let sql: Option<String> = conn
        .query_row(
            "SELECT sql FROM sqlite_master
         WHERE type='index' AND name='events_project_object_kind' AND tbl_name='events'",
            [],
            |row| row.get(0),
        )
        .optional()?;
    let required =
        "CREATE INDEX events_project_object_kind ON events(project_id,object_id,event_kind)";
    match sql {
        Some(definition) if compact_schema_sql(&definition) == compact_schema_sql(required) => {
            Ok(())
        }
        _ => Err(Error::IntegrityFailure(
            "V4 audit lookup index missing or modified",
        )),
    }
}

/// V5 preserves bounded refusal-history pagination under a large ledger.
/// An absent or different index is a schema integrity failure.
fn verify_v5_rejection_index(conn: &Connection) -> Result<()> {
    let sql: Option<String> = conn
        .query_row(
            "SELECT sql FROM sqlite_master
         WHERE type='index' AND name='rejected_project_time_id'
           AND tbl_name='rejected_proposals'",
            [],
            |row| row.get(0),
        )
        .optional()?;
    let required = "CREATE INDEX rejected_project_time_id
                    ON rejected_proposals(project_id,created_at_ms,id)";
    match sql {
        Some(definition) if compact_schema_sql(&definition) == compact_schema_sql(required) => {
            Ok(())
        }
        _ => Err(Error::IntegrityFailure(
            "V5 rejection lookup index missing or modified",
        )),
    }
}

/// Compare refusal provenance against its append-only audit witness.
/// The legacy event representation contains only the original payload and
/// target. Its reason was never independently captured: never claim that
/// historical reasons can be cryptographically reconstructed. New events
/// bind rejection ID, reason and request exactly.
fn verify_rejection_audit_links(conn: &Connection) -> Result<()> {
    // Reconcile event witnesses with PRIMARY KEY lookups instead of loading
    // every rejection's potentially large original payload into a Rust HashMap.
    // Only compact UUIDs of V1/V2-bound records and multiset keys for truly
    // legacy payload-only records must remain in memory.
    type LegacyKey = (String, String, String, String);
    const MISMATCH: Error =
        Error::IntegrityFailure("rejection provenance differs from audit event");
    let mut bound_ids: HashSet<uuid::Uuid> = HashSet::new();
    let mut legacy_counts: HashMap<LegacyKey, usize> = HashMap::new();
    {
        let mut stmt = conn.prepare(
            "SELECT project_id,object_kind,object_id,payload_json,created_at_ms
             FROM events WHERE event_kind='REJECTED_PROPOSAL'",
        )?;
        let mut rows = stmt.query([])?;
        while let Some(row) = rows.next()? {
            let project: String = row.get(0)?;
            let kind: String = row.get(1)?;
            let object: String = row.get(2)?;
            let witness: String = row.get(3)?;
            let event_ms: i64 = row.get(4)?;
            let document: serde_json::Value =
                serde_json::from_str(&witness).map_err(|_| MISMATCH)?;
            // V2 binds the row and Event timestamps to the same clock sample.
            // V1 binds ID/reason/request but did not authenticate the time.
            let binding = document
                .get("wk03_rejection_v2")
                .map(|value| (value, true))
                .or_else(|| {
                    document
                        .get("wk03_rejection_v1")
                        .map(|value| (value, false))
                });
            if let Some((binding, has_bound_time)) = binding {
                let id = binding.get("id").and_then(|v| v.as_str()).ok_or(MISMATCH)?;
                let typed_id = uuid::Uuid::parse_str(id).map_err(|_| MISMATCH)?;
                let reason = binding
                    .get("reason")
                    .and_then(|v| v.as_str())
                    .ok_or(MISMATCH)?;
                let payload = binding
                    .get("request_payload")
                    .and_then(|v| v.as_str())
                    .ok_or(MISMATCH)?;
                let stored: Option<(String, String, String, String, String, i64)> = conn
                    .query_row(
                        "SELECT project_id,object_kind,object_id,reason,payload_json,created_at_ms
                     FROM rejected_proposals WHERE id=?1",
                        params![id],
                        |r| {
                            Ok((
                                r.get(0)?,
                                r.get(1)?,
                                r.get(2)?,
                                r.get(3)?,
                                r.get(4)?,
                                r.get(5)?,
                            ))
                        },
                    )
                    .optional()?;
                let (
                    stored_project,
                    stored_kind,
                    stored_object,
                    stored_reason,
                    stored_payload,
                    stored_ms,
                ) = stored.ok_or(MISMATCH)?;
                if stored_project != project
                    || stored_kind != kind
                    || stored_object != object
                    || stored_reason != reason
                    || stored_payload != payload
                    || (has_bound_time
                        && (binding.get("created_at_ms").and_then(|v| v.as_i64())
                            != Some(stored_ms)
                            || event_ms != stored_ms))
                    || !bound_ids.insert(typed_id)
                {
                    return Err(MISMATCH);
                }
            } else {
                *legacy_counts
                    .entry((project, kind, object, witness))
                    .or_insert(0) += 1;
            }
        }
    }

    // One sequential scan enforces that every persisted refusal is accounted
    // for by exactly one bound witness or one historical raw-payload witness.
    let mut stmt = conn.prepare(
        "SELECT id,project_id,object_kind,object_id,payload_json
         FROM rejected_proposals",
    )?;
    let mut rows = stmt.query([])?;
    while let Some(row) = rows.next()? {
        let id: String = row.get(0)?;
        let parsed = uuid::Uuid::parse_str(&id).map_err(|_| MISMATCH)?;
        if bound_ids.contains(&parsed) {
            continue;
        }
        let project: String = row.get(1)?;
        let kind: String = row.get(2)?;
        let object: String = row.get(3)?;
        let payload: String = row.get(4)?;
        let count = legacy_counts
            .get_mut(&(project, kind, object, payload))
            .ok_or(MISMATCH)?;
        if *count == 0 {
            return Err(MISMATCH);
        }
        *count -= 1;
    }
    if legacy_counts.values().any(|count| *count != 0) {
        return Err(MISMATCH);
    }
    Ok(())
}

/// PROJECT_CREATED has always recorded the name in its immutable
/// payload. A later direct UPDATE to projects.name must not silently change
/// which engineering Project the restored authority presents to a user.
fn verify_project_creation_witness(conn: &Connection) -> Result<()> {
    const MISMATCH: Error = Error::IntegrityFailure("project identity differs from creation event");
    let mut stmt = conn.prepare(
        "SELECT p.name,e.object_kind,e.payload_json
         FROM projects p JOIN events e
           ON e.project_id=p.id AND e.object_id=p.id
          AND e.event_kind='PROJECT_CREATED'",
    )?;
    let mut rows = stmt.query([])?;
    while let Some(row) = rows.next()? {
        let current_name: String = row.get(0)?;
        let event_kind: String = row.get(1)?;
        let raw_payload: String = row.get(2)?;
        let payload: serde_json::Value =
            serde_json::from_str(&raw_payload).map_err(|_| MISMATCH)?;
        if event_kind != "Project"
            || payload.get("name").and_then(|v| v.as_str()) != Some(current_name.as_str())
        {
            return Err(MISMATCH);
        }
    }
    Ok(())
}

/// An Attempt's predecessor is its retry responsibility chain, not an
/// interchangeable Attempt from the same WorkItem. The immutable creation
/// Event already records the original predecessor and work revision, so
/// replay-fingerprint rewrites must not silently change those relationships.
fn verify_attempt_creation_witness(conn: &Connection) -> Result<()> {
    const MISMATCH: Error =
        Error::IntegrityFailure("Attempt provenance differs from creation event");
    let mut stmt = conn.prepare(
        "SELECT e.payload_json,a.work_item_id,a.work_item_revision,a.predecessor_id
         FROM events e JOIN attempts a ON a.id=e.object_id
           AND a.project_id=e.project_id
         WHERE e.event_kind='ATTEMPT_CREATED_NOT_DISPATCHED'",
    )?;
    let mut rows = stmt.query([])?;
    while let Some(row) = rows.next()? {
        let raw: String = row.get(0)?;
        let work_id: String = row.get(1)?;
        let work_revision: i64 = row.get(2)?;
        let predecessor: Option<String> = row.get(3)?;
        let payload: serde_json::Value = serde_json::from_str(&raw).map_err(|_| MISMATCH)?;
        let prior = payload.get("predecessor").ok_or(MISMATCH)?;
        let claimed_predecessor = match prior {
            serde_json::Value::Null => None,
            serde_json::Value::String(value) => Some(value.as_str()),
            _ => return Err(MISMATCH),
        };
        if payload.get("work_item_id").and_then(|v| v.as_str()) != Some(work_id.as_str())
            || payload.get("work_item_revision").and_then(|v| v.as_i64()) != Some(work_revision)
            || claimed_predecessor != predecessor.as_deref()
        {
            return Err(MISMATCH);
        }
    }
    Ok(())
}

/// EffectIntent stores only non-executing write-ahead metadata. Its exact
/// scope is still an immutable engineering fact: rewriting the row plus the
/// replay receipt cannot change what its creation Event originally recorded.
fn verify_effect_intent_creation_witness(conn: &Connection) -> Result<()> {
    const MISMATCH: Error =
        Error::IntegrityFailure("EffectIntent scope differs from creation event");
    let mut stmt = conn.prepare(
        "SELECT e.payload_json,i.attempt_id,i.goal_revision,i.scope_digest
         FROM events e JOIN effect_intents i ON i.id=e.object_id
           AND i.project_id=e.project_id
         WHERE e.event_kind='EFFECT_INTENT_RECORDED_NOT_SENT'",
    )?;
    let mut rows = stmt.query([])?;
    while let Some(row) = rows.next()? {
        let raw: String = row.get(0)?;
        let attempt: String = row.get(1)?;
        let goal_revision: i64 = row.get(2)?;
        let scope: String = row.get(3)?;
        let payload: serde_json::Value = serde_json::from_str(&raw).map_err(|_| MISMATCH)?;
        if payload.get("attempt_id").and_then(|v| v.as_str()) != Some(attempt.as_str())
            || payload.get("goal_revision").and_then(|v| v.as_i64()) != Some(goal_revision)
            || payload.get("scope_digest").and_then(|v| v.as_str()) != Some(scope.as_str())
        {
            return Err(MISMATCH);
        }
    }
    Ok(())
}

/// The DecisionSource is UNVERIFIED, but its declared original source
/// and Goal reference are still immutable facts. Legacy GoalRevision may
/// remain UNKNOWN (NULL) and must not be invented during recovery.
fn verify_decision_source_witness(conn: &Connection) -> Result<()> {
    const MISMATCH: Error = Error::IntegrityFailure("Decision source differs from creation event");
    let mut stmt = conn.prepare(
        "SELECT e.payload_json,d.goal_id,d.goal_revision,d.source_ref,d.kind
         FROM events e JOIN decisions d ON d.id=e.object_id
           AND d.project_id=e.project_id
         WHERE e.event_kind='DECISION_SOURCE_UNVERIFIED'",
    )?;
    let mut rows = stmt.query([])?;
    while let Some(row) = rows.next()? {
        let raw: String = row.get(0)?;
        let goal: String = row.get(1)?;
        let revision: Option<i64> = row.get(2)?;
        let source: String = row.get(3)?;
        let kind: String = row.get(4)?;
        let payload: serde_json::Value = serde_json::from_str(&raw).map_err(|_| MISMATCH)?;
        let marker = payload.get("wk03_decision_v1");
        let strict = marker.is_some();
        if strict && marker.and_then(|v| v.as_bool()) != Some(true) {
            return Err(MISMATCH);
        }
        // Older decision Events may not have all present-day provenance
        // fields. Check every field actually present, but do not falsely
        // invent absent historical claims or UNKNOWN revision provenance.
        if (strict || payload.get("goal_id").is_some())
            && payload.get("goal_id").and_then(|v| v.as_str()) != Some(goal.as_str())
        {
            return Err(MISMATCH);
        }
        if (strict || payload.get("source_ref").is_some())
            && payload.get("source_ref").and_then(|v| v.as_str()) != Some(source.as_str())
        {
            return Err(MISMATCH);
        }
        if strict && payload.get("kind").and_then(|v| v.as_str()) != Some(kind.as_str()) {
            return Err(MISMATCH);
        }
        if let Some(stored_revision) = revision {
            let claimed = payload.get("goal_revision").and_then(|v| v.as_i64());
            if (strict || payload.get("goal_revision").is_some())
                && claimed != Some(stored_revision)
            {
                return Err(MISMATCH);
            }
        }
    }
    Ok(())
}

/// GrantReference is never a permit. Its original decision and scope are
/// still facts: an offline rewrite must not change an unverified reference
/// into a different grant claim. V3 legacy GoalRevision NULL remains UNKNOWN.
fn verify_grant_reference_witness(conn: &Connection) -> Result<()> {
    const MISMATCH: Error = Error::IntegrityFailure("GrantReference differs from creation event");
    let mut stmt = conn.prepare(
        "SELECT e.payload_json,g.goal_id,g.decision_id,g.goal_revision,g.scope_digest
         FROM events e JOIN grant_records g ON g.id=e.object_id
           AND g.project_id=e.project_id
         WHERE e.event_kind='GRANT_REFERENCE_UNVERIFIED'",
    )?;
    let mut rows = stmt.query([])?;
    while let Some(row) = rows.next()? {
        let raw: String = row.get(0)?;
        let goal: String = row.get(1)?;
        let decision: String = row.get(2)?;
        let revision: Option<i64> = row.get(3)?;
        let scope: String = row.get(4)?;
        let payload: serde_json::Value = serde_json::from_str(&raw).map_err(|_| MISMATCH)?;
        let marker = payload.get("wk03_grant_v1");
        let strict = marker.is_some();
        if strict && marker.and_then(|v| v.as_bool()) != Some(true) {
            return Err(MISMATCH);
        }
        if (strict || payload.get("goal_id").is_some())
            && payload.get("goal_id").and_then(|v| v.as_str()) != Some(goal.as_str())
        {
            return Err(MISMATCH);
        }
        if (strict || payload.get("decision_id").is_some())
            && payload.get("decision_id").and_then(|v| v.as_str()) != Some(decision.as_str())
        {
            return Err(MISMATCH);
        }
        if (strict || payload.get("scope_digest").is_some())
            && payload.get("scope_digest").and_then(|v| v.as_str()) != Some(scope.as_str())
        {
            return Err(MISMATCH);
        }
        if let Some(recorded) = revision {
            if (strict || payload.get("goal_revision").is_some())
                && payload.get("goal_revision").and_then(|v| v.as_i64()) != Some(recorded)
            {
                return Err(MISMATCH);
            }
        }
    }
    Ok(())
}

/// Evidence is an unverified claim, not a validated external result. New
/// entries record the claimed digest, parent Goal and optional Attempt in the
/// Event. Old events are checked only for fields that existed in their record.
fn verify_evidence_creation_witness(conn: &Connection) -> Result<()> {
    const MISMATCH: Error =
        Error::IntegrityFailure("Evidence provenance differs from creation event");
    let mut stmt = conn.prepare(
        "SELECT e.payload_json,v.goal_id,v.goal_revision,v.attempt_id,
                v.source_kind,v.source_ref,v.claimed_digest
         FROM events e JOIN evidence v ON v.id=e.object_id
           AND v.project_id=e.project_id
         WHERE e.event_kind='EVIDENCE_UNVERIFIED'",
    )?;
    let mut rows = stmt.query([])?;
    while let Some(row) = rows.next()? {
        let raw: String = row.get(0)?;
        let goal: String = row.get(1)?;
        let revision: Option<i64> = row.get(2)?;
        let attempt: Option<String> = row.get(3)?;
        let kind: String = row.get(4)?;
        let source: String = row.get(5)?;
        let digest: String = row.get(6)?;
        let payload: serde_json::Value = serde_json::from_str(&raw).map_err(|_| MISMATCH)?;
        let marker = payload.get("wk03_evidence_v1");
        let strict = marker.is_some();
        if strict && marker.and_then(|v| v.as_bool()) != Some(true) {
            return Err(MISMATCH);
        }
        if (strict || payload.get("goal_id").is_some())
            && payload.get("goal_id").and_then(|v| v.as_str()) != Some(goal.as_str())
        {
            return Err(MISMATCH);
        }
        if (strict || payload.get("source_kind").is_some())
            && payload.get("source_kind").and_then(|v| v.as_str()) != Some(kind.as_str())
        {
            return Err(MISMATCH);
        }
        if (strict || payload.get("source_ref").is_some())
            && payload.get("source_ref").and_then(|v| v.as_str()) != Some(source.as_str())
        {
            return Err(MISMATCH);
        }
        if (strict || payload.get("claimed_digest").is_some())
            && payload.get("claimed_digest").and_then(|v| v.as_str()) != Some(digest.as_str())
        {
            return Err(MISMATCH);
        }
        if strict || payload.get("attempt_id").is_some() {
            let claimed = payload.get("attempt_id").ok_or(MISMATCH)?;
            let claimed_attempt = match claimed {
                serde_json::Value::Null => None,
                serde_json::Value::String(id) => Some(id.as_str()),
                _ => return Err(MISMATCH),
            };
            if claimed_attempt != attempt.as_deref() {
                return Err(MISMATCH);
            }
        }
        if let Some(recorded) = revision {
            if (strict || payload.get("goal_revision").is_some())
                && payload.get("goal_revision").and_then(|v| v.as_i64()) != Some(recorded)
            {
                return Err(MISMATCH);
            }
        }
    }
    Ok(())
}

/// New creation events bind the original idempotency key, not just the
/// submitted request fingerprint. A privileged offline edit of a receipt key
/// otherwise leaves the stored object and fingerprint mutually consistent,
/// yet silently changes what future replays will mean. Legacy events never
/// recorded the key; they remain readable with that historical limitation.
fn verify_creation_replay_key_witness(conn: &Connection) -> Result<()> {
    const MISMATCH: Error = Error::IntegrityFailure("idempotency key differs from creation event");
    // The V4 event index (project_id,object_id,event_kind) serves this join.
    // Driving from one receipt per original object avoids a per-event scan
    // of the whole idempotency ledger as the project history grows.
    let mut stmt = conn.prepare(
        "SELECT i.project_id,i.key,e.payload_json FROM idempotency i
         JOIN events e ON e.project_id=i.project_id
           AND e.object_id=i.object_id
           AND e.event_kind=CASE i.operation
             WHEN 'REGISTER_GOAL' THEN 'GOAL_DRAFT_REGISTERED'
             WHEN 'WORK_ITEM' THEN 'WORK_ITEM_DRAFT_CREATED'
             WHEN 'ATTEMPT' THEN 'ATTEMPT_CREATED_NOT_DISPATCHED'
             WHEN 'EFFECT_INTENT' THEN 'EFFECT_INTENT_RECORDED_NOT_SENT'
           END",
    )?;
    let mut rows = stmt.query([])?;
    while let Some(row) = rows.next()? {
        let project: String = row.get(0)?;
        let stored_key: String = row.get(1)?;
        let raw: String = row.get(2)?;
        let payload: serde_json::Value = serde_json::from_str(&raw).map_err(|_| MISMATCH)?;
        if let Some(marker) = payload.get("wk03_replay_key_v1") {
            // Store a domain-separated digest rather than the raw replay
            // key in every readable Event payload. The receipt still holds
            // the key for exact idempotency lookup; the audit binds its value.
            let expected =
                digest_fields(&["WK03_REPLAY_KEY_V1", project.as_str(), stored_key.as_str()]);
            if marker.as_bool() != Some(true)
                || payload
                    .get("idempotency_key_digest")
                    .and_then(|v| v.as_str())
                    != Some(expected.as_str())
            {
                return Err(MISMATCH);
            }
        }
    }
    Ok(())
}

/// An append-only digest alone does not make an arbitrary Event a valid
/// engineering fact. Unknown kinds (including anything claiming approval)
/// and known kinds bound to nonexistent/wrongly-typed objects are refused
/// before Event data is exposed by a reopened authority or backup.
fn verify_event_vocabulary(conn: &Connection) -> Result<()> {
    const SQL: &str = r#"
    SELECT EXISTS (
      SELECT 1 FROM events e WHERE NOT (
        (e.event_kind='PROJECT_CREATED'
         AND e.object_kind='Project' AND e.object_id=e.project_id)
        OR (e.event_kind IN ('GOAL_DRAFT_REGISTERED','GOAL_DRAFT_REVISED')
         AND e.object_kind='Goal' AND EXISTS (
           SELECT 1 FROM goals g WHERE g.id=e.object_id AND g.project_id=e.project_id))
        OR (e.event_kind IN ('WORK_ITEM_DRAFT_CREATED','WORK_ITEM_DRAFT_REVISED')
         AND e.object_kind='WorkItem' AND EXISTS (
           SELECT 1 FROM work_items w WHERE w.id=e.object_id AND w.project_id=e.project_id))
        OR (e.event_kind='ATTEMPT_CREATED_NOT_DISPATCHED'
         AND e.object_kind='Attempt' AND EXISTS (
           SELECT 1 FROM attempts a WHERE a.id=e.object_id AND a.project_id=e.project_id))
        OR (e.event_kind='DECISION_SOURCE_UNVERIFIED'
         AND e.object_kind='Decision' AND EXISTS (
           SELECT 1 FROM decisions d WHERE d.id=e.object_id AND d.project_id=e.project_id))
        OR (e.event_kind='GRANT_REFERENCE_UNVERIFIED'
         AND e.object_kind='GrantRecord' AND EXISTS (
           SELECT 1 FROM grant_records g WHERE g.id=e.object_id AND g.project_id=e.project_id))
        OR (e.event_kind='EVIDENCE_UNVERIFIED'
         AND e.object_kind='Evidence' AND EXISTS (
           SELECT 1 FROM evidence v WHERE v.id=e.object_id AND v.project_id=e.project_id))
        OR (e.event_kind='EFFECT_INTENT_RECORDED_NOT_SENT'
         AND e.object_kind='EffectIntent' AND EXISTS (
           SELECT 1 FROM effect_intents i WHERE i.id=e.object_id AND i.project_id=e.project_id))
        OR (e.event_kind='REJECTED_PROPOSAL'
         AND e.object_kind IN ('Goal','WorkItem','Attempt','GrantRecord','EffectIntent'))
      )
    );
    "#;
    let invalid: i64 = conn.query_row(SQL, [], |r| r.get(0))?;
    if invalid != 0 {
        return Err(Error::IntegrityFailure("audit event kind or owner invalid"));
    }
    Ok(())
}

/// Original Goal and WorkItem creation events always identify their
/// source/parent revision, but legacy events did NOT contain a title. New
/// creation events bind title too. Do not backfill missing historical witness
/// fields and falsely claim an independently verified old title.
fn verify_creation_audit_links(conn: &Connection) -> Result<()> {
    const MISMATCH: Error = Error::IntegrityFailure("creation content differs from audit witness");
    let mut stmt = conn.prepare(
        "SELECT project_id,object_kind,object_id,event_kind,payload_json
         FROM events WHERE event_kind IN
           ('GOAL_DRAFT_REGISTERED','WORK_ITEM_DRAFT_CREATED')",
    )?;
    let mut rows = stmt.query([])?;
    while let Some(row) = rows.next()? {
        let project: String = row.get(0)?;
        let kind: String = row.get(1)?;
        let object: String = row.get(2)?;
        let event_kind: String = row.get(3)?;
        let raw: String = row.get(4)?;
        let payload: serde_json::Value = serde_json::from_str(&raw).map_err(|_| MISMATCH)?;
        let marker = payload.get("wk03_creation_v1");
        if marker.is_some() && marker.and_then(|v| v.as_bool()) != Some(true) {
            return Err(MISMATCH);
        }
        match (event_kind.as_str(), kind.as_str()) {
            ("GOAL_DRAFT_REGISTERED", "Goal") => {
                let original: Option<(String, String, String)> = conn
                    .query_row(
                        "SELECT r.title,r.source_ref,r.owner_ref
                     FROM goals g JOIN goal_revisions r
                       ON r.goal_id=g.id AND r.revision=1
                     WHERE g.id=?1 AND g.project_id=?2",
                        params![&object, &project],
                        |r| Ok((r.get(0)?, r.get(1)?, r.get(2)?)),
                    )
                    .optional()?;
                let (title, source, owner) = original.ok_or(MISMATCH)?;
                if payload.get("revision").and_then(|v| v.as_i64()) != Some(1)
                    || payload.get("source_ref").and_then(|v| v.as_str()) != Some(source.as_str())
                    || payload.get("owner_ref").and_then(|v| v.as_str()) != Some(owner.as_str())
                    || (marker.is_some()
                        && payload.get("title").and_then(|v| v.as_str()) != Some(title.as_str()))
                {
                    return Err(MISMATCH);
                }
            }
            ("WORK_ITEM_DRAFT_CREATED", "WorkItem") => {
                let original: Option<(String, i64, String)> = conn
                    .query_row(
                        "SELECT w.goal_id,r.goal_revision,r.title
                     FROM work_items w JOIN work_item_revisions r
                       ON r.work_item_id=w.id AND r.revision=1
                     WHERE w.id=?1 AND w.project_id=?2",
                        params![&object, &project],
                        |r| Ok((r.get(0)?, r.get(1)?, r.get(2)?)),
                    )
                    .optional()?;
                let (goal, goal_revision, title) = original.ok_or(MISMATCH)?;
                if payload.get("goal_id").and_then(|v| v.as_str()) != Some(goal.as_str())
                    || payload.get("goal_revision").and_then(|v| v.as_i64()) != Some(goal_revision)
                    || (marker.is_some()
                        && payload.get("title").and_then(|v| v.as_str()) != Some(title.as_str()))
                {
                    return Err(MISMATCH);
                }
            }
            _ => return Err(MISMATCH),
        }
    }
    Ok(())
}

/// New draft revision Events attest the exact revision content. Earlier
/// event payloads did not contain the draft title, so their historical text
/// cannot be independently authenticated from the old hash chain.
fn verify_revision_audit_links(conn: &Connection) -> Result<()> {
    const MISMATCH: Error = Error::IntegrityFailure("revision content differs from audit witness");
    // Every revision Event, including legacy events without title witnesses,
    // must identify exactly one existing historical revision. The existing
    // relationship integrity query already requires N-1 revision Events for
    // N contiguous Goal/WorkItem revisions. Reject duplicate version witnesses
    // so no valid revision can be silently left without its own Event.
    let mut observed = HashSet::new();
    let mut stmt = conn.prepare(
        "SELECT project_id,object_kind,object_id,event_kind,payload_json
         FROM events WHERE event_kind IN
           ('GOAL_DRAFT_REVISED','WORK_ITEM_DRAFT_REVISED')",
    )?;
    let mut rows = stmt.query([])?;
    while let Some(row) = rows.next()? {
        let project: String = row.get(0)?;
        let object_kind: String = row.get(1)?;
        let object_id: String = row.get(2)?;
        let event_kind: String = row.get(3)?;
        let raw_payload: String = row.get(4)?;
        let payload: serde_json::Value =
            serde_json::from_str(&raw_payload).map_err(|_| MISMATCH)?;
        let revision = payload
            .get("revision")
            .and_then(|v| v.as_i64())
            .ok_or(MISMATCH)?;
        let prior = payload
            .get("previous_revision")
            .and_then(|v| v.as_i64())
            .ok_or(MISMATCH)?;
        if revision < 2
            || prior.checked_add(1) != Some(revision)
            || !observed.insert((
                project.clone(),
                event_kind.clone(),
                object_id.clone(),
                revision,
            ))
        {
            return Err(MISMATCH);
        }
        let version = payload.get("wk03_revision_v1");
        if version.is_some() && version.and_then(|v| v.as_bool()) != Some(true) {
            return Err(MISMATCH);
        }
        match (event_kind.as_str(), object_kind.as_str()) {
            ("GOAL_DRAFT_REVISED", "Goal") => {
                let actual: Option<(String, String)> = conn
                    .query_row(
                        "SELECT r.title,r.source_ref
                     FROM goal_revisions r JOIN goals g ON g.id=r.goal_id
                     WHERE g.id=?1 AND g.project_id=?2 AND r.revision=?3",
                        params![&object_id, &project, revision],
                        |r| Ok((r.get(0)?, r.get(1)?)),
                    )
                    .optional()?;
                let (actual_title, actual_source) = actual.ok_or(MISMATCH)?;
                // Historical Events without the V1 marker never recorded the
                // title, but their source_ref was recorded and must still match.
                let source = payload
                    .get("source_ref")
                    .and_then(|v| v.as_str())
                    .ok_or(MISMATCH)?;
                if actual_source != source {
                    return Err(MISMATCH);
                }
                if version.is_some()
                    && payload.get("title").and_then(|v| v.as_str()) != Some(actual_title.as_str())
                {
                    return Err(MISMATCH);
                }
            }
            ("WORK_ITEM_DRAFT_REVISED", "WorkItem") => {
                let actual: Option<(String, i64)> = conn
                    .query_row(
                        "SELECT r.title,r.goal_revision
                     FROM work_item_revisions r
                     JOIN work_items w ON w.id=r.work_item_id
                     WHERE w.id=?1 AND w.project_id=?2 AND r.revision=?3",
                        params![&object_id, &project, revision],
                        |r| Ok((r.get(0)?, r.get(1)?)),
                    )
                    .optional()?;
                let (actual_title, actual_goal_revision) = actual.ok_or(MISMATCH)?;
                let claimed_goal_revision = payload
                    .get("goal_revision")
                    .and_then(|v| v.as_i64())
                    .ok_or(MISMATCH)?;
                if actual_goal_revision != claimed_goal_revision {
                    return Err(MISMATCH);
                }
                if version.is_some()
                    && payload.get("title").and_then(|v| v.as_str()) != Some(actual_title.as_str())
                {
                    return Err(MISMATCH);
                }
            }
            _ => return Err(MISMATCH),
        }
    }
    Ok(())
}

fn digest_fields(fields: &[&str]) -> String {
    let mut h = Sha256::new();
    for field in fields {
        h.update((field.len() as u64).to_be_bytes());
        h.update(field.as_bytes());
    }
    format!("{:x}", h.finalize())
}

/// Match an Event's timestamp against its hashed witness when one exists.
/// Old events deliberately have no such witness, and the local digest is not
/// an independently trusted signature against a privileged database writer.
fn verify_event_timestamp_witness(seq: i64, payload: &str, created_at_ms: i64) -> Result<()> {
    if payload.contains("\"wk03_event_time_v1\"") {
        let parsed: serde_json::Value =
            serde_json::from_str(payload).map_err(|_| Error::AuditMismatch(seq))?;
        if let Some(witness) = parsed.get("wk03_event_time_v1") {
            if witness.as_i64() != Some(created_at_ms) {
                return Err(Error::AuditMismatch(seq));
            }
        }
    }
    Ok(())
}

/// Verify only the append-only digest chain for one project. This deliberately
/// excludes timestamp witnesses: the digest covers the payload, not the SQLite
/// column, so a rewritten event is reported as the primary AuditMismatch before
/// any semantic witness can mask it with a different error.
fn verify_event_digest_chain(conn: &Connection, project: ProjectId) -> Result<usize> {
    let project_key = project.to_string();
    let mut stmt = conn.prepare(
        "SELECT seq,object_kind,object_id,event_kind,payload_json,previous_digest,digest
         FROM events WHERE project_id=?1 ORDER BY seq",
    )?;
    let mut rows = stmt.query(params![&project_key])?;
    let mut previous = String::from("GENESIS");
    let mut count = 0usize;
    while let Some(row) = rows.next()? {
        let seq: i64 = row.get(0)?;
        let kind: String = row.get(1)?;
        let object_id: String = row.get(2)?;
        let event_kind: String = row.get(3)?;
        let payload: String = row.get(4)?;
        let prior: String = row.get(5)?;
        let digest: String = row.get(6)?;
        let expected = digest_fields(&[
            &previous,
            &project_key,
            &kind,
            &object_id,
            &event_kind,
            &payload,
        ]);
        if prior != previous || digest != expected {
            return Err(Error::AuditMismatch(seq));
        }
        previous = digest;
        count += 1;
    }
    Ok(count)
}

fn project_ids(conn: &Connection) -> Result<Vec<ProjectId>> {
    let mut stmt = conn.prepare("SELECT id FROM projects ORDER BY id")?;
    let rows = stmt.query_map([], |r| r.get::<_, String>(0))?;
    let mut ids = Vec::new();
    for row in rows {
        ids.push(row?.parse()?);
    }
    Ok(ids)
}

fn verify_all_event_digest_chains(conn: &Connection) -> Result<()> {
    for project in project_ids(conn)? {
        verify_event_digest_chain(conn, project)?;
    }
    Ok(())
}

/// Timestamp witnesses are checked after semantic links so a rewritten
/// rejection timestamp is attributed to its authoritative V2 rejection
/// provenance, while an isolated event-time rewrite is still an AuditMismatch.
fn verify_all_event_timestamp_witnesses(conn: &Connection) -> Result<()> {
    let mut stmt =
        conn.prepare("SELECT seq,payload_json,created_at_ms FROM events ORDER BY seq")?;
    let rows = stmt.query_map([], |r| {
        Ok((
            r.get::<_, i64>(0)?,
            r.get::<_, String>(1)?,
            r.get::<_, i64>(2)?,
        ))
    })?;
    for row in rows {
        let (seq, payload, created_at_ms) = row?;
        verify_event_timestamp_witness(seq, &payload, created_at_ms)?;
    }
    Ok(())
}

fn append_event(
    tx: &Transaction<'_>,
    project: ProjectId,
    object_kind: &str,
    object_id: &str,
    event_kind: &str,
    payload: &str,
) -> Result<()> {
    append_event_at(
        tx,
        project,
        object_kind,
        object_id,
        event_kind,
        payload,
        now_ms(),
    )
}

fn append_event_at(
    tx: &Transaction<'_>,
    project: ProjectId,
    object_kind: &str,
    object_id: &str,
    event_kind: &str,
    payload: &str,
    created_at_ms: i64,
) -> Result<()> {
    let project_key = project.to_string();
    // Every NEW Event binds its SQLite timestamp into the hashed payload,
    // so an isolated offline timestamp rewrite breaks the event witness.
    // Older Events lack this marker and retain their honest legacy boundary.
    let mut document: serde_json::Value = serde_json::from_str(payload)
        .map_err(|_| Error::InvalidInput("Audit event payload must be JSON"))?;
    let fields = document.as_object_mut().ok_or(Error::InvalidInput(
        "Audit event payload must be a JSON object",
    ))?;
    if fields.contains_key("wk03_event_time_v1") {
        return Err(Error::InvalidInput(
            "Audit event timestamp witness is reserved",
        ));
    }
    fields.insert("wk03_event_time_v1".to_owned(), json!(created_at_ms));
    let payload = document.to_string();
    let previous: Option<String> = tx
        .query_row(
            "SELECT digest FROM events WHERE project_id=?1 ORDER BY seq DESC LIMIT 1",
            params![project_key],
            |row| row.get(0),
        )
        .optional()?;
    let prev = previous.unwrap_or_else(|| "GENESIS".to_string());
    let digest = digest_fields(&[
        &prev,
        &project_key,
        object_kind,
        object_id,
        event_kind,
        &payload,
    ]);
    tx.execute(
        "INSERT INTO events (id,project_id,object_kind,object_id,event_kind,payload_json,previous_digest,digest,created_at_ms)
         VALUES (?1,?2,?3,?4,?5,?6,?7,?8,?9)",
        params![
            uuid::Uuid::new_v4().to_string(), project_key,
            object_kind, object_id, event_kind, payload, prev, digest, created_at_ms,
        ],
    )?;
    Ok(())
}

fn log_rejection(
    tx: &Transaction<'_>,
    project: ProjectId,
    object_kind: &str,
    object_id: &str,
    reason: &str,
    payload: &str,
) -> Result<()> {
    // Keep a separate, immutable rejection identity. New audit events bind
    // that ID, the reason and the original request. Old events remain readable
    // with their historical raw-payload format; never invent legacy reasons.
    let rejection_id = uuid::Uuid::new_v4().to_string();
    let created_at_ms = now_ms();
    tx.execute(
        "INSERT INTO rejected_proposals (id,project_id,object_kind,object_id,reason,payload_json,created_at_ms)
         VALUES (?1,?2,?3,?4,?5,?6,?7)",
        params![
            &rejection_id, project.to_string(), object_kind,
            object_id, reason, payload, created_at_ms,
        ],
    )?;
    let witness = json!({"wk03_rejection_v2": {
        "id": rejection_id, "reason": reason, "request_payload": payload,
        "created_at_ms": created_at_ms
    }})
    .to_string();
    // Both persistent rows describe the same rejected action and therefore
    // carry the same captured timestamp rather than two clock samples.
    append_event_at(
        tx,
        project,
        object_kind,
        object_id,
        "REJECTED_PROPOSAL",
        &witness,
        created_at_ms,
    )
}

/// Validate the fully migrated image BEFORE commit. A failed integrity
/// check rolls back the schema changes, user_version and any migration rows
/// as one SQLite transaction. Checking only after commit can leave a legacy
/// engineering database partially upgraded even when its facts are invalid.
fn validate_migrated_image(tx: &Transaction<'_>) -> Result<()> {
    let version: i64 = tx.query_row("PRAGMA user_version", [], |r| r.get(0))?;
    if version != CURRENT_SCHEMA_VERSION {
        return Err(Error::IntegrityFailure(
            "migrated database schema version mismatch",
        ));
    }
    // quick_check does not verify UNIQUE constraints or that secondary-index
    // entries match their table. On recovery that can silently hide authority
    // facts behind a damaged index. Full integrity_check is mandatory even
    // though it is more expensive; it remains distinct from the semantic
    // relationship and event-chain checks below.
    let physical: String = tx.query_row("PRAGMA integrity_check", [], |r| r.get(0))?;
    if physical != "ok" {
        return Err(Error::IntegrityFailure("SQLite integrity_check failed"));
    }
    let fk_violation = {
        let mut stmt = tx.prepare("PRAGMA foreign_key_check")?;
        let mut rows = stmt.query([])?;
        rows.next()?.is_some()
    };
    if fk_violation {
        return Err(Error::IntegrityFailure("SQLite foreign key violation"));
    }
    verify_append_only_guards(tx)?;
    verify_v4_audit_index(tx)?;
    verify_v5_rejection_index(tx)?;
    let mismatch: i64 = tx.query_row(RELATION_INTEGRITY_SQL, [], |r| r.get(0))?;
    if mismatch != 0 {
        return Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid",
        ));
    }
    verify_idempotency_fingerprints(tx)?;
    // The digest chain is authoritative for rewritten Events. Check it before
    // semantic witnesses so the refusal is an AuditMismatch at the exact seq.
    verify_all_event_digest_chains(tx)?;
    verify_rejection_audit_links(tx)?;
    verify_revision_audit_links(tx)?;
    verify_event_vocabulary(tx)?;
    verify_attempt_creation_witness(tx)?;
    verify_effect_intent_creation_witness(tx)?;
    verify_decision_source_witness(tx)?;
    verify_grant_reference_witness(tx)?;
    verify_evidence_creation_witness(tx)?;
    verify_project_creation_witness(tx)?;
    verify_creation_audit_links(tx)?;
    verify_creation_replay_key_witness(tx)?;
    verify_all_event_timestamp_witnesses(tx)?;
    Ok(())
}

fn current_goal_revision(tx: &Transaction<'_>, project: ProjectId, goal: GoalId) -> Result<i64> {
    let row: Option<(String, i64)> = tx
        .query_row(
            "SELECT project_id,revision FROM goals WHERE id=?1",
            params![goal.to_string()],
            |r| Ok((r.get(0)?, r.get(1)?)),
        )
        .optional()?;
    match row {
        None => Err(Error::NotFound("Goal")),
        Some((actual_project, _)) if actual_project != project.to_string() => {
            Err(Error::ScopeMismatch)
        }
        Some((_, revision)) => Ok(revision),
    }
}

fn check_project(tx: &Transaction<'_>, project: ProjectId) -> Result<()> {
    let found: Option<i64> = tx
        .query_row(
            "SELECT 1 FROM projects WHERE id=?1",
            params![project.to_string()],
            |r| r.get(0),
        )
        .optional()?;
    if found.is_none() {
        Err(Error::NotFound("Project"))
    } else {
        Ok(())
    }
}

fn idempotent_lookup(
    tx: &Transaction<'_>,
    project: ProjectId,
    operation: &str,
    key: &str,
    fingerprint: &str,
) -> Result<Option<String>> {
    let prior: Option<(String, String)> = tx.query_row(
        "SELECT fingerprint,object_id FROM idempotency WHERE project_id=?1 AND operation=?2 AND key=?3",
        params![project.to_string(), operation, key],
        |r| Ok((r.get(0)?, r.get(1)?)),
    ).optional()?;
    match prior {
        None => Ok(None),
        Some((old_hash, object_id)) if old_hash == fingerprint => Ok(Some(object_id)),
        Some(_) => Err(Error::IdempotencyConflict),
    }
}

/// Validate every persisted replay fingerprint against the ORIGINAL
/// immutable object revision, not the mutable current display fields.
/// This detects a key rebound to a different valid object when its
/// original request differs, even if FK checks and object counts pass.
/// The key itself was not in legacy creation events: two *identical*
/// source requests cannot be distinguished without an external anchor.
fn verify_idempotency_fingerprints(conn: &Connection) -> Result<()> {
    // Keep only the current receipt in memory. Large projects may have a
    // replay receipt for every Goal, WorkItem, Attempt and EffectIntent;
    // materializing all five fields into a Vec inflated recovery memory.
    // SQLite supports independent read statements on the same connection.
    let mut stmt =
        conn.prepare("SELECT project_id,operation,key,fingerprint,object_id FROM idempotency")?;
    let mut rows = stmt.query([])?;
    while let Some(row) = rows.next()? {
        let project: String = row.get(0)?;
        let operation: String = row.get(1)?;
        let key: String = row.get(2)?;
        let stored: String = row.get(3)?;
        let object_id: String = row.get(4)?;
        let expected = match operation.as_str() {
            "REGISTER_GOAL" => {
                let origin: Option<(String, String, String)> = conn
                    .query_row(
                        "SELECT r.title,r.source_ref,r.owner_ref
                     FROM goals g JOIN goal_revisions r
                     ON r.goal_id=g.id AND r.revision=1
                     WHERE g.id=?1 AND g.project_id=?2",
                        params![&object_id, &project],
                        |r| Ok((r.get(0)?, r.get(1)?, r.get(2)?)),
                    )
                    .optional()?;
                origin.map(|(title, source, owner)| {
                    digest_fields(&[&project, "REGISTER_GOAL", &title, &source, &owner])
                })
            }
            "WORK_ITEM" => {
                let origin: Option<(String, i64, String)> = conn
                    .query_row(
                        "SELECT w.goal_id,w.goal_revision,r.title
                     FROM work_items w JOIN work_item_revisions r
                       ON r.work_item_id=w.id AND r.revision=1
                     WHERE w.id=?1 AND w.project_id=?2",
                        params![&object_id, &project],
                        |r| Ok((r.get(0)?, r.get(1)?, r.get(2)?)),
                    )
                    .optional()?;
                origin.map(|(goal, revision, title)| {
                    digest_fields(&[&project, &goal, &revision.to_string(), &title])
                })
            }
            "ATTEMPT" => {
                let origin: Option<(String, i64, Option<String>)> = conn
                    .query_row(
                        "SELECT work_item_id,work_item_revision,predecessor_id
                     FROM attempts WHERE id=?1 AND project_id=?2",
                        params![&object_id, &project],
                        |r| Ok((r.get(0)?, r.get(1)?, r.get(2)?)),
                    )
                    .optional()?;
                origin.map(|(work, revision, predecessor)| {
                    let predecessor = predecessor.unwrap_or_default();
                    digest_fields(&[&project, &work, &revision.to_string(), &predecessor])
                })
            }
            "EFFECT_INTENT" => {
                let origin: Option<(String, i64, String, String, String)> = conn
                    .query_row(
                        "SELECT goal_id,goal_revision,attempt_id,scope_digest,idempotency_key
                     FROM effect_intents WHERE id=?1 AND project_id=?2",
                        params![&object_id, &project],
                        |r| Ok((r.get(0)?, r.get(1)?, r.get(2)?, r.get(3)?, r.get(4)?)),
                    )
                    .optional()?;
                if let Some((_, _, _, _, original_key)) = &origin {
                    if original_key != &key {
                        return Err(Error::IntegrityFailure(
                            "effect intent replay key no longer matches its object",
                        ));
                    }
                }
                origin.map(|(goal, revision, attempt, scope, _)| {
                    digest_fields(&[&project, &goal, &revision.to_string(), &attempt, &scope])
                })
            }
            _ => None,
        };
        if expected.as_deref() != Some(stored.as_str()) {
            return Err(Error::IntegrityFailure(
                "idempotency receipt no longer matches original object",
            ));
        }
    }
    Ok(())
}

fn idempotent_insert(
    tx: &Transaction<'_>,
    project: ProjectId,
    operation: &str,
    key: &str,
    fingerprint: &str,
    object_id: &str,
) -> Result<()> {
    tx.execute(
        "INSERT INTO idempotency (project_id,operation,key,fingerprint,object_id) VALUES (?1,?2,?3,?4,?5)",
        params![project.to_string(), operation, key, fingerprint, object_id],
    )?;
    Ok(())
}

impl Store {
    /// Explicit first-time initialization. Atomic create_new rejects an
    /// existing file or symlink: this API never overwrites prior project data.
    /// An incomplete initialization is left as an uninitialized file and
    /// must be handled explicitly, not silently retried as a new project.
    pub fn initialize(path: impl AsRef<Path>) -> Result<Self> {
        let path = path.as_ref();
        if path == Path::new(":memory:") {
            return Err(Error::InvalidInput(
                "in-memory database is not a durable Store",
            ));
        }
        reject_initializer_symlink_components(path, false)?;
        let file = create_private_new_file(path)?;
        drop(file);
        Self::open_internal(path, true)
    }

    /// Recovery path. Opening a missing or uninitialized database FAILS;
    /// the ordinary SQLite CREATE default is forbidden here, because losing
    /// a file must never be reported as a brand-new empty engineering project.
    pub fn open(path: impl AsRef<Path>) -> Result<Self> {
        Self::open_internal(path.as_ref(), false)
    }

    fn open_internal(path: &Path, initializing: bool) -> Result<Self> {
        // Perform the same full-component preflight as initialize() before
        // SQLite opens or toggles WAL. This additionally protects Windows
        // paths where a VFS may not implement Unix-style NOFOLLOW traversal.
        // The VFS NOFOLLOW flag below remains mandatory for in-open checks.
        reject_initializer_symlink_components(path, false)?;
        // SQLite follows a symlink at the final path component. Silently
        // opening another engineering authority's file through an alias can
        // violate the caller's explicit data-location choice, even though
        // both database images are individually valid. Refuse non-regular
        // files and final-component symlinks before SQLite can alter WAL.
        // This is a defensive preflight, NOT a TOCTOU-safe file handle
        // binding: concurrent filesystem adversaries need OS-level sandboxing.
        match std::fs::symlink_metadata(path) {
            Ok(metadata) if !metadata.file_type().is_file() => {
                return Err(Error::InvalidInput(
                    "Authority database path must be a regular file, not a symlink",
                ));
            }
            Ok(metadata) => {
                // Hard links to one SQLite database under two names can cause
                // each alias to use distinct WAL/-shm sidecar paths. Beyond
                // identity confusion this can invalidate SQLite's locking
                // assumptions. Refuse multi-linked authority files on Unix.
                #[cfg(unix)]
                {
                    use std::os::unix::fs::MetadataExt;
                    if metadata.nlink() != 1 {
                        return Err(Error::InvalidInput(
                            "Authority database must not have hard-link aliases",
                        ));
                    }
                }
                #[cfg(not(unix))]
                let _ = metadata;
            }
            // Preserve the existing SQLite NotFound error contract: open()
            // must never create a missing engineering history.
            Err(error) if error.kind() == std::io::ErrorKind::NotFound => {}
            Err(error) => return Err(Error::Io(error)),
        }
        // SQLite's NOFOLLOW check is performed by the VFS during open,
        // rather than relying solely on a raceable preflight metadata read.
        // The Unix VFS rejects symlinks in parent path components as well as
        // the final database filename. Supported by bundled SQLite >=3.31.
        let mut conn = Connection::open_with_flags(
            path,
            OpenFlags::SQLITE_OPEN_READ_WRITE | OpenFlags::SQLITE_OPEN_NOFOLLOW,
        )?;
        conn.busy_timeout(Duration::from_secs(5))?;
        // Check identity BEFORE toggling journal_mode: SQLite may write a
        // header simply by changing to WAL. An uninitialized existing file
        // is a recovery failure, not a database to bootstrap or modify.
        let observed_version: i64 = conn.query_row("PRAGMA user_version", [], |r| r.get(0))?;
        if observed_version > CURRENT_SCHEMA_VERSION {
            return Err(Error::NewerSchema(observed_version));
        }
        if observed_version == 0 && !initializing {
            return Err(Error::UninitializedDatabase);
        }
        conn.pragma_update(None, "foreign_keys", "ON")?;
        // A current WAL authority must not acquire an unnecessary journal
        // conversion lock on every open. Older DELETE-mode databases still
        // switch to WAL before any schema migration starts.
        let prior_mode: String = conn.query_row("PRAGMA journal_mode", [], |r| r.get(0))?;
        if !prior_mode.eq_ignore_ascii_case("wal") {
            conn.pragma_update(None, "journal_mode", "WAL")?;
        }
        conn.pragma_update(None, "synchronous", "FULL")?;
        // SQLite can silently select MEMORY/DELETE journal modes for special
        // paths or unsupported filesystems. A crash-durable Store must refuse
        // that fallback rather than accepting the pragma call as proof.
        let mode: String = conn.query_row("PRAGMA journal_mode", [], |r| r.get(0))?;
        if !mode.eq_ignore_ascii_case("wal") {
            return Err(Error::IntegrityFailure("SQLite WAL journal is required"));
        }
        let foreign_keys: i64 = conn.query_row("PRAGMA foreign_keys", [], |r| r.get(0))?;
        if foreign_keys != 1 {
            return Err(Error::IntegrityFailure(
                "SQLite foreign keys must be enabled",
            ));
        }
        let synchronous: i64 = conn.query_row("PRAGMA synchronous", [], |r| r.get(0))?;
        if synchronous < 2 {
            return Err(Error::IntegrityFailure(
                "SQLite FULL synchronous durability required",
            ));
        }
        // Fast path: V5 recovery is READ-ONLY verification, not a schema
        // migration. Previously every open acquired an IMMEDIATE writer
        // lock, ran the entire physical/semantic audit inside it, then ran
        // the same checks a second time after COMMIT. This blocked other
        // engineering writers and doubled startup work on active projects.
        //
        // verify_integrity() checks the version again INSIDE one DEFERRED
        // read snapshot, rejecting races or offline schema drift.
        if observed_version == CURRENT_SCHEMA_VERSION {
            let store = Self { conn };
            store.verify_integrity()?;
            return Ok(store);
        }
        {
            let tx = conn.transaction_with_behavior(TransactionBehavior::Immediate)?;
            let version: i64 = tx.query_row("PRAGMA user_version", [], |r| r.get(0))?;
            if version > CURRENT_SCHEMA_VERSION {
                return Err(Error::NewerSchema(version));
            }
            if version == 0 {
                if !initializing {
                    return Err(Error::UninitializedDatabase);
                }
                tx.execute_batch(SCHEMA_V1)?;
                tx.execute_batch("PRAGMA user_version = 1;")?;
            }
            if version < 2 {
                tx.execute_batch(SCHEMA_V2)?;
                tx.execute_batch("PRAGMA user_version = 2;")?;
            }
            if version < 3 {
                // Legacy provenance has no trustworthy original Goal revision.
                // NULL is explicitly UNKNOWN; NEVER backfill with the current Goal revision.
                tx.execute_batch(SCHEMA_V3)?;
                tx.execute_batch("PRAGMA user_version = 3;")?;
            }
            if version < 4 {
                // Read-path index for the per-object audit checks. This is
                // a transactionally versioned V4 migration, not an untracked
                // on-open schema mutation. The historical events are untouched.
                tx.execute_batch(SCHEMA_V4)?;
                tx.execute_batch("PRAGMA user_version = 4;")?;
            }
            if version < 5 {
                // Upgrade rejection readback by index only, preserving old
                // rejected proposals and every original audit event.
                tx.execute_batch(SCHEMA_V5)?;
                tx.execute_batch("PRAGMA user_version = 5;")?;
            }
            // Do not expose a new schema version until ALL existing facts,
            // ownership relationships and audit history are internally valid.
            validate_migrated_image(&tx)?;
            tx.commit()?;
        }
        let store = Self { conn };
        store.verify_integrity()?;
        Ok(store)
    }

    /// Checks the local physical database AND the persisted event provenance
    /// before a caller may rely on the reopened store or export a backup.
    /// This cannot establish protection against a privileged DB administrator.
    pub fn verify_integrity(&self) -> Result<()> {
        // Every physical, schema, ownership, refusal and event-chain check
        // must observe ONE WAL snapshot. Without a read transaction, a
        // concurrent legitimate writer could commit between independent
        // checks, producing contradictory results from multiple snapshots.
        // unchecked_transaction is available on &Connection and opens a
        // DEFERRED transaction; no nested transaction is permitted here.
        let read_tx = self.conn.unchecked_transaction()?;
        // A live Store is already migrated. A changed user_version is not a
        // recoverable fresh baseline and must not be accepted for backup.
        let version: i64 = self
            .conn
            .query_row("PRAGMA user_version", [], |r| r.get(0))?;
        if version != CURRENT_SCHEMA_VERSION {
            return Err(Error::IntegrityFailure(
                "active database schema version mismatch",
            ));
        }
        // A fast quick_check can return "ok" for a physically wrong index.
        // Never admit or publish engineering history on that weaker signal.
        let physical: String = self
            .conn
            .query_row("PRAGMA integrity_check", [], |r| r.get(0))?;
        if physical != "ok" {
            return Err(Error::IntegrityFailure("SQLite integrity_check failed"));
        }

        // sqlite version 1 must retain its immutable-record fence. The
        // guard is not an authorization service, but missing write barriers
        // must not be accepted as a valid persistence image.
        verify_append_only_guards(&self.conn)?;
        verify_v4_audit_index(&self.conn)?;
        verify_v5_rejection_index(&self.conn)?;

        let fk_violation = {
            let mut stmt = self.conn.prepare("PRAGMA foreign_key_check")?;
            let mut rows = stmt.query([])?;
            rows.next()?.is_some()
        };
        if fk_violation {
            return Err(Error::IntegrityFailure("SQLite foreign key violation"));
        }

        // A plain FOREIGN KEY only checks that referenced IDs exist. It
        // does not prove those objects have the same Project authority or
        // that a retry key points to an object in the declared project.
        // This read-only check refuses inconsistent/restored databases.
        let relation_mismatch: i64 = self
            .conn
            .query_row(RELATION_INTEGRITY_SQL, [], |r| r.get(0))?;
        if relation_mismatch != 0 {
            return Err(Error::IntegrityFailure(
                "cross-object authority relationship invalid",
            ));
        }
        verify_idempotency_fingerprints(&self.conn)?;
        // Report a rewritten Event as AuditMismatch before semantic witnesses.
        verify_all_event_digest_chains(&self.conn)?;
        verify_rejection_audit_links(&self.conn)?;
        verify_revision_audit_links(&self.conn)?;
        verify_event_vocabulary(&self.conn)?;
        verify_attempt_creation_witness(&self.conn)?;
        verify_effect_intent_creation_witness(&self.conn)?;
        verify_decision_source_witness(&self.conn)?;
        verify_grant_reference_witness(&self.conn)?;
        verify_evidence_creation_witness(&self.conn)?;
        verify_project_creation_witness(&self.conn)?;
        verify_creation_audit_links(&self.conn)?;
        verify_creation_replay_key_witness(&self.conn)?;
        verify_all_event_timestamp_witnesses(&self.conn)?;
        // All checks succeeded on the same read snapshot. A failing check
        // drops read_tx and rolls back its read transaction automatically.
        read_tx.commit()?;
        Ok(())
    }

    pub fn create_project(&mut self, name: &str) -> Result<Project> {
        required(name, "Project name is required")?;
        let project = Project {
            id: ProjectId::new(),
            name: name.to_owned(),
        };
        let tx = self
            .conn
            .transaction_with_behavior(TransactionBehavior::Immediate)?;
        tx.execute(
            "INSERT INTO projects (id,name,created_at_ms) VALUES (?1,?2,?3)",
            params![project.id.to_string(), project.name, now_ms()],
        )?;
        append_event(
            &tx,
            project.id,
            "Project",
            &project.id.to_string(),
            "PROJECT_CREATED",
            &json!({"name":project.name}).to_string(),
        )?;
        tx.commit()?;
        Ok(project)
    }

    pub fn project(&self, project_id: ProjectId) -> Result<Project> {
        let name: Option<String> = self
            .conn
            .query_row(
                "SELECT name FROM projects WHERE id=?1",
                params![project_id.to_string()],
                |r| r.get(0),
            )
            .optional()?;
        name.map(|name| Project {
            id: project_id,
            name,
        })
        .ok_or(Error::NotFound("Project"))
    }

    /// A newly registered Goal is DRAFT, never Human-approved by this call.
    /// The same project+operation+key+payload returns the original GoalId.
    pub fn register_goal(
        &mut self,
        project: ProjectId,
        title: &str,
        source_ref: &str,
        owner_ref: &str,
        idempotency_key: &str,
    ) -> Result<Goal> {
        for (v, label) in [
            (title, "Goal title is required"),
            (source_ref, "Verifiable source reference is required"),
            (owner_ref, "Owner reference is required"),
            (idempotency_key, "Idempotency key is required"),
        ] {
            required(v, label)?;
        }
        let fingerprint = digest_fields(&[
            &project.to_string(),
            "REGISTER_GOAL",
            title,
            source_ref,
            owner_ref,
        ]);
        let tx = self
            .conn
            .transaction_with_behavior(TransactionBehavior::Immediate)?;
        check_project(&tx, project)?;
        match idempotent_lookup(&tx, project, "REGISTER_GOAL", idempotency_key, &fingerprint) {
            Ok(Some(existing)) => {
                let id: GoalId = existing.parse()?;
                drop(tx);
                return self.goal(project, id);
            }
            Err(Error::IdempotencyConflict) => {
                log_rejection(
                    &tx,
                    project,
                    "Goal",
                    idempotency_key,
                    "IDEMPOTENCY_KEY_REUSE",
                    &json!({"key":idempotency_key,"title":title,"source_ref":source_ref,
                        "owner_ref":owner_ref,"fingerprint":fingerprint})
                    .to_string(),
                )?;
                tx.commit()?;
                return Err(Error::IdempotencyConflict);
            }
            Err(e) => return Err(e),
            Ok(None) => {}
        }
        let goal = Goal {
            id: GoalId::new(),
            project_id: project,
            revision: 1,
            title: title.to_owned(),
            source_ref: source_ref.to_owned(),
            owner_ref: owner_ref.to_owned(),
            state: "DRAFT".to_string(),
        };
        tx.execute(
            "INSERT INTO goals (id,project_id,revision,title,source_ref,owner_ref,state,created_at_ms)
             VALUES (?1,?2,1,?3,?4,?5,'DRAFT',?6)",
            params![goal.id.to_string(), project.to_string(), title, source_ref, owner_ref, now_ms()],
        )?;
        tx.execute(
            "INSERT INTO goal_revisions (goal_id,revision,title,source_ref,owner_ref,created_at_ms)
             VALUES (?1,1,?2,?3,?4,?5)",
            params![goal.id.to_string(), title, source_ref, owner_ref, now_ms()],
        )?;
        idempotent_insert(
            &tx,
            project,
            "REGISTER_GOAL",
            idempotency_key,
            &fingerprint,
            &goal.id.to_string(),
        )?;
        append_event(
            &tx,
            project,
            "Goal",
            &goal.id.to_string(),
            "GOAL_DRAFT_REGISTERED",
            &json!({"revision":1,"source_ref":source_ref,"owner_ref":owner_ref,
                "title":title,"wk03_creation_v1":true,
                "idempotency_key_digest":digest_fields(&[
                    "WK03_REPLAY_KEY_V1",&project.to_string(),idempotency_key
                ]),"wk03_replay_key_v1":true})
            .to_string(),
        )?;
        tx.commit()?;
        Ok(goal)
    }

    pub fn goal(&self, project: ProjectId, id: GoalId) -> Result<Goal> {
        let row: Option<(String, i64, String, String, String, String)> = self.conn.query_row(
            "SELECT project_id,revision,title,source_ref,owner_ref,state FROM goals WHERE id=?1 AND project_id=?2",
            params![id.to_string(),project.to_string()],
            |r| Ok((r.get(0)?,r.get(1)?,r.get(2)?,r.get(3)?,r.get(4)?,r.get(5)?)),
        ).optional()?;
        let (project_id, revision, title, source_ref, owner_ref, state) =
            row.ok_or(Error::NotFound("Goal"))?;
        Ok(Goal {
            id,
            project_id: project_id.parse()?,
            revision,
            title,
            source_ref,
            owner_ref,
            state,
        })
    }

    /// Project-scoped overview query, not a GlobalGoal list. It does not
    /// promote DRAFT objects into verified or approved engineering goals.
    pub fn goals_for_project(&self, project: ProjectId) -> Result<Vec<Goal>> {
        self.project(project)?;
        // One SELECT is one consistent SQLite statement snapshot. The older
        // ID list followed by N individual goal() queries could interleave
        // versions committed by another actor and incurred N+1 queries.
        let mut stmt = self.conn.prepare(
            "SELECT id,revision,title,source_ref,owner_ref,state
             FROM goals WHERE project_id=?1 ORDER BY created_at_ms,id",
        )?;
        let rows = stmt.query_map(params![project.to_string()], |r| {
            Ok((
                r.get::<_, String>(0)?,
                r.get::<_, i64>(1)?,
                r.get::<_, String>(2)?,
                r.get::<_, String>(3)?,
                r.get::<_, String>(4)?,
                r.get::<_, String>(5)?,
            ))
        })?;
        let mut goals = Vec::new();
        for row in rows {
            let (raw_id, revision, title, source_ref, owner_ref, state) = row?;
            goals.push(Goal {
                id: raw_id.parse()?,
                project_id: project,
                revision,
                title,
                source_ref,
                owner_ref,
                state,
            });
        }
        Ok(goals)
    }

    /// Immutable Goal revision snapshots for user-facing revision comparisons.
    /// An edit never mutates the original provenance or prior title.
    pub fn goal_history(&self, project: ProjectId, id: GoalId) -> Result<Vec<GoalRevision>> {
        self.goal(project, id)?;
        let mut stmt = self.conn.prepare(
            "SELECT revision,title,source_ref,owner_ref,created_at_ms
             FROM goal_revisions WHERE goal_id=?1 ORDER BY revision",
        )?;
        let rows = stmt.query_map(params![id.to_string()], |r| {
            Ok(GoalRevision {
                goal_id: id,
                revision: r.get(0)?,
                title: r.get(1)?,
                source_ref: r.get(2)?,
                owner_ref: r.get(3)?,
                created_at_ms: r.get(4)?,
            })
        })?;
        let mut result = Vec::new();
        for row in rows {
            result.push(row?);
        }
        Ok(result)
    }

    /// A project-scoped, consistent read for the future user-facing Goal
    /// journey. Unlike stitching several public getters together, this uses
    /// a single DEFERRED SQLite read transaction: one snapshot for current
    /// draft, historical revisions, WorkItems, their revisions and Attempts.
    /// It cannot mint authority, execute work, or certify evidence.
    pub fn goal_snapshot(&mut self, project: ProjectId, id: GoalId) -> Result<GoalSnapshot> {
        let tx = self
            .conn
            .transaction_with_behavior(TransactionBehavior::Deferred)?;
        let project_key = project.to_string();
        let goal_key = id.to_string();
        let current: Option<(i64, String, String, String, String)> = tx
            .query_row(
                "SELECT revision,title,source_ref,owner_ref,state
             FROM goals WHERE project_id=?1 AND id=?2",
                params![project_key, goal_key],
                |r| Ok((r.get(0)?, r.get(1)?, r.get(2)?, r.get(3)?, r.get(4)?)),
            )
            .optional()?;
        let (revision, title, source_ref, owner_ref, state) =
            current.ok_or(Error::NotFound("Goal"))?;
        let goal = Goal {
            id,
            project_id: project,
            revision,
            title,
            source_ref,
            owner_ref,
            state,
        };

        let history = {
            let mut stmt = tx.prepare(
                "SELECT revision,title,source_ref,owner_ref,created_at_ms
                 FROM goal_revisions WHERE goal_id=?1 ORDER BY revision",
            )?;
            let rows = stmt.query_map(params![goal_key], |r| {
                Ok(GoalRevision {
                    goal_id: id,
                    revision: r.get(0)?,
                    title: r.get(1)?,
                    source_ref: r.get(2)?,
                    owner_ref: r.get(3)?,
                    created_at_ms: r.get(4)?,
                })
            })?;
            rows.collect::<std::result::Result<Vec<_>, _>>()?
        };
        let current_work_items = {
            let mut stmt = tx.prepare(
                "SELECT id,goal_revision,revision,title,state
                 FROM work_items WHERE project_id=?1 AND goal_id=?2
                 ORDER BY created_at_ms,id",
            )?;
            let rows = stmt.query_map(params![project_key, goal_key], |r| {
                Ok((
                    r.get::<_, String>(0)?,
                    r.get::<_, i64>(1)?,
                    r.get::<_, i64>(2)?,
                    r.get::<_, String>(3)?,
                    r.get::<_, String>(4)?,
                ))
            })?;
            rows.collect::<std::result::Result<Vec<_>, _>>()?
        };

        let mut work_items = Vec::with_capacity(current_work_items.len());
        for (raw_work_id, goal_revision, work_revision, title, state) in current_work_items {
            let work_id: WorkItemId = raw_work_id.parse()?;
            let work = WorkItem {
                id: work_id,
                project_id: project,
                goal_id: id,
                goal_revision,
                revision: work_revision,
                title,
                state,
            };
            let work_history = {
                let mut stmt = tx.prepare(
                    "SELECT revision,goal_revision,title,created_at_ms
                     FROM work_item_revisions
                     WHERE work_item_id=?1 ORDER BY revision",
                )?;
                let rows = stmt.query_map(params![raw_work_id], |r| {
                    Ok(WorkItemRevision {
                        work_item_id: work_id,
                        revision: r.get(0)?,
                        goal_revision: r.get(1)?,
                        title: r.get(2)?,
                        created_at_ms: r.get(3)?,
                    })
                })?;
                rows.collect::<std::result::Result<Vec<_>, _>>()?
            };
            let raw_attempts = {
                let mut stmt = tx.prepare(
                    "SELECT id,work_item_revision,predecessor_id,state
                     FROM attempts
                     WHERE project_id=?1 AND work_item_id=?2
                     ORDER BY created_at_ms,id",
                )?;
                let rows = stmt.query_map(params![project_key, raw_work_id], |r| {
                    Ok((
                        r.get::<_, String>(0)?,
                        r.get::<_, i64>(1)?,
                        r.get::<_, Option<String>>(2)?,
                        r.get::<_, String>(3)?,
                    ))
                })?;
                rows.collect::<std::result::Result<Vec<_>, _>>()?
            };
            let mut attempts = Vec::with_capacity(raw_attempts.len());
            for (attempt_id, work_item_revision, predecessor_id, attempt_state) in raw_attempts {
                attempts.push(Attempt {
                    id: attempt_id.parse()?,
                    project_id: project,
                    work_item_id: work_id,
                    work_item_revision,
                    predecessor: predecessor_id.map(|v| v.parse()).transpose()?,
                    state: attempt_state,
                });
            }
            work_items.push(WorkItemSnapshot {
                current: work,
                history: work_history,
                attempts,
            });
        }
        // All provenance collections are read inside the SAME read
        // transaction as the Goal/WorkItem/Attempt identities and revisions.
        // No source text, unverified record or local intent can yield ALLOW.
        let raw_decisions = {
            let mut stmt = tx.prepare(
                "SELECT id,goal_revision,kind,source_ref,verification_state,created_at_ms
                 FROM decisions WHERE project_id=?1 AND goal_id=?2
                 ORDER BY created_at_ms,id",
            )?;
            let rows = stmt.query_map(params![&project_key, &goal_key], |r| {
                Ok((
                    r.get::<_, String>(0)?,
                    r.get::<_, Option<i64>>(1)?,
                    r.get::<_, String>(2)?,
                    r.get::<_, String>(3)?,
                    r.get::<_, String>(4)?,
                    r.get::<_, i64>(5)?,
                ))
            })?;
            rows.collect::<std::result::Result<Vec<_>, _>>()?
        };
        let mut decisions = Vec::with_capacity(raw_decisions.len());
        for (raw_id, goal_revision, kind, source_ref, verification_state, created_at_ms) in
            raw_decisions
        {
            decisions.push(DecisionSource {
                id: raw_id.parse()?,
                project_id: project,
                goal_id: id,
                goal_revision,
                kind,
                source_ref,
                verification_state,
                created_at_ms,
            });
        }
        let raw_grants = {
            let mut stmt = tx.prepare(
                "SELECT id,goal_revision,decision_id,scope_digest,state,created_at_ms
                 FROM grant_records WHERE project_id=?1 AND goal_id=?2
                 ORDER BY created_at_ms,id",
            )?;
            let rows = stmt.query_map(params![&project_key, &goal_key], |r| {
                Ok((
                    r.get::<_, String>(0)?,
                    r.get::<_, Option<i64>>(1)?,
                    r.get::<_, String>(2)?,
                    r.get::<_, String>(3)?,
                    r.get::<_, String>(4)?,
                    r.get::<_, i64>(5)?,
                ))
            })?;
            rows.collect::<std::result::Result<Vec<_>, _>>()?
        };
        let mut grant_references = Vec::with_capacity(raw_grants.len());
        for (raw_id, goal_revision, raw_decision, scope_digest, state, created_at_ms) in raw_grants
        {
            grant_references.push(GrantReference {
                id: raw_id.parse()?,
                project_id: project,
                goal_id: id,
                goal_revision,
                decision_id: raw_decision.parse()?,
                scope_digest,
                state,
                created_at_ms,
            });
        }
        let raw_evidence = {
            let mut stmt = tx.prepare(
                "SELECT id,goal_revision,attempt_id,source_kind,source_ref,claimed_digest,
                        verification_state,created_at_ms
                 FROM evidence WHERE project_id=?1 AND goal_id=?2
                 ORDER BY created_at_ms,id",
            )?;
            let rows = stmt.query_map(params![&project_key, &goal_key], |r| {
                Ok((
                    r.get::<_, String>(0)?,
                    r.get::<_, Option<i64>>(1)?,
                    r.get::<_, Option<String>>(2)?,
                    r.get::<_, String>(3)?,
                    r.get::<_, String>(4)?,
                    r.get::<_, String>(5)?,
                    r.get::<_, String>(6)?,
                    r.get::<_, i64>(7)?,
                ))
            })?;
            rows.collect::<std::result::Result<Vec<_>, _>>()?
        };
        let mut evidence = Vec::with_capacity(raw_evidence.len());
        for (
            raw_id,
            goal_revision,
            raw_attempt,
            source_kind,
            source_ref,
            claimed_digest,
            verification_state,
            created_at_ms,
        ) in raw_evidence
        {
            evidence.push(EvidenceRecord {
                id: raw_id.parse()?,
                project_id: project,
                goal_id: id,
                goal_revision,
                attempt_id: raw_attempt.map(|a| a.parse()).transpose()?,
                source_kind,
                source_ref,
                claimed_digest,
                verification_state,
                created_at_ms,
            });
        }
        let raw_intents = {
            let mut stmt = tx.prepare(
                "SELECT id,goal_revision,attempt_id,idempotency_key,
                        scope_digest,state
                 FROM effect_intents WHERE project_id=?1 AND goal_id=?2
                 ORDER BY created_at_ms,id",
            )?;
            let rows = stmt.query_map(params![&project_key, &goal_key], |r| {
                Ok((
                    r.get::<_, String>(0)?,
                    r.get::<_, i64>(1)?,
                    r.get::<_, String>(2)?,
                    r.get::<_, String>(3)?,
                    r.get::<_, String>(4)?,
                    r.get::<_, String>(5)?,
                ))
            })?;
            rows.collect::<std::result::Result<Vec<_>, _>>()?
        };
        let mut effect_intents = Vec::with_capacity(raw_intents.len());
        for (raw_id, goal_revision, raw_attempt, idempotency_key, effect_scope_digest, state) in
            raw_intents
        {
            effect_intents.push(EffectIntent {
                id: raw_id.parse()?,
                project_id: project,
                goal_id: id,
                goal_revision,
                attempt_id: raw_attempt.parse()?,
                idempotency_key,
                effect_scope_digest,
                state,
            });
        }

        tx.commit()?;
        Ok(GoalSnapshot {
            current: goal,
            history,
            work_items,
            decisions,
            grant_references,
            evidence,
            effect_intents,
        })
    }

    /// CAS updates only a DRAFT record. An authoritatively approved baseline
    /// cannot be created or changed by WK-03.
    pub fn revise_goal_draft(
        &mut self,
        project: ProjectId,
        id: GoalId,
        expected_revision: i64,
        new_title: &str,
        new_source_ref: &str,
    ) -> Result<Goal> {
        required(new_title, "Draft title is required")?;
        required(new_source_ref, "Source reference is required")?;
        if expected_revision < 1 {
            return Err(Error::InvalidInput("Expected revision must be positive"));
        }
        let tx = self
            .conn
            .transaction_with_behavior(TransactionBehavior::Immediate)?;
        let current = current_goal_revision(&tx, project, id)?;
        if current != expected_revision {
            let evidence = json!({
                "expected_revision":expected_revision,"current_revision":current,
                "proposed_title":new_title,"proposed_source_ref":new_source_ref
            })
            .to_string();
            log_rejection(
                &tx,
                project,
                "Goal",
                &id.to_string(),
                "STALE_REVISION",
                &evidence,
            )?;
            tx.commit()?;
            return Err(Error::RevisionConflict {
                expected: expected_revision,
                current,
            });
        }
        let next = current
            .checked_add(1)
            .ok_or(Error::InvalidInput("Goal revision overflow"))?;
        let updated = tx.execute(
            "UPDATE goals SET revision=?1,title=?2,source_ref=?3 WHERE id=?4 AND project_id=?5 AND revision=?6 AND state='DRAFT'",
            params![next, new_title, new_source_ref, id.to_string(), project.to_string(), current],
        )?;
        if updated != 1 {
            return Err(Error::InvalidInput("Only DRAFT goals may be revised"));
        }
        let owner: String = tx.query_row(
            "SELECT owner_ref FROM goals WHERE id=?1",
            params![id.to_string()],
            |r| r.get(0),
        )?;
        tx.execute(
            "INSERT INTO goal_revisions (goal_id,revision,title,source_ref,owner_ref,created_at_ms)
             VALUES (?1,?2,?3,?4,?5,?6)",
            params![
                id.to_string(),
                next,
                new_title,
                new_source_ref,
                owner,
                now_ms()
            ],
        )?;
        append_event(
            &tx,
            project,
            "Goal",
            &id.to_string(),
            "GOAL_DRAFT_REVISED",
            &json!({"previous_revision":current,"revision":next,
                "source_ref":new_source_ref,"title":new_title,
                "wk03_revision_v1":true})
            .to_string(),
        )?;
        tx.commit()?;
        self.goal(project, id)
    }

    pub fn create_work_item(
        &mut self,
        project: ProjectId,
        goal: GoalId,
        expected_goal_revision: i64,
        title: &str,
        idempotency_key: &str,
    ) -> Result<WorkItem> {
        required(title, "WorkItem title is required")?;
        required(idempotency_key, "WorkItem idempotency key is required")?;
        let tx = self
            .conn
            .transaction_with_behavior(TransactionBehavior::Immediate)?;
        // The fingerprint belongs to the *submitted* revision, not whatever
        // revision is current at the time of retry. Check for an already
        // committed identical request BEFORE rejecting new stale operations.
        let fingerprint = digest_fields(&[
            &project.to_string(),
            &goal.to_string(),
            &expected_goal_revision.to_string(),
            title,
        ]);
        match idempotent_lookup(&tx, project, "WORK_ITEM", idempotency_key, &fingerprint) {
            Ok(Some(existing)) => {
                let id: WorkItemId = existing.parse()?;
                drop(tx);
                return self.work_item(project, id);
            }
            Err(Error::IdempotencyConflict) => {
                log_rejection(
                    &tx,
                    project,
                    "WorkItem",
                    &goal.to_string(),
                    "IDEMPOTENCY_KEY_REUSE",
                    &json!({"key":idempotency_key,"requested_goal_revision":expected_goal_revision,
                        "title":title,"fingerprint":fingerprint})
                    .to_string(),
                )?;
                tx.commit()?;
                return Err(Error::IdempotencyConflict);
            }
            Err(e) => return Err(e),
            Ok(None) => {}
        }
        let current = current_goal_revision(&tx, project, goal)?;
        if expected_goal_revision != current {
            let payload =
                json!({"expected_revision":expected_goal_revision,"current_revision":current,
                "title":title})
                .to_string();
            log_rejection(
                &tx,
                project,
                "WorkItem",
                &goal.to_string(),
                "GOAL_REVISION_STALE",
                &payload,
            )?;
            tx.commit()?;
            return Err(Error::RevisionConflict {
                expected: expected_goal_revision,
                current,
            });
        }
        let item = WorkItem {
            id: WorkItemId::new(),
            project_id: project,
            goal_id: goal,
            goal_revision: current,
            revision: 1,
            title: title.to_owned(),
            state: "DRAFT".to_string(),
        };
        tx.execute(
            "INSERT INTO work_items (id,project_id,goal_id,goal_revision,revision,title,state,created_at_ms)
             VALUES (?1,?2,?3,?4,1,?5,'DRAFT',?6)",
            params![item.id.to_string(),project.to_string(),goal.to_string(),current,title,now_ms()],
        )?;
        tx.execute(
            "INSERT INTO work_item_revisions (work_item_id,revision,goal_revision,title,created_at_ms)
             VALUES (?1,1,?2,?3,?4)",
            params![item.id.to_string(),current,title,now_ms()],
        )?;
        idempotent_insert(
            &tx,
            project,
            "WORK_ITEM",
            idempotency_key,
            &fingerprint,
            &item.id.to_string(),
        )?;
        append_event(
            &tx,
            project,
            "WorkItem",
            &item.id.to_string(),
            "WORK_ITEM_DRAFT_CREATED",
            &json!({"goal_id":goal.to_string(),"goal_revision":current,
                "title":title,"wk03_creation_v1":true,
                "idempotency_key_digest":digest_fields(&[
                    "WK03_REPLAY_KEY_V1",&project.to_string(),idempotency_key
                ]),"wk03_replay_key_v1":true})
            .to_string(),
        )?;
        tx.commit()?;
        Ok(item)
    }

    pub fn work_item(&self, project: ProjectId, id: WorkItemId) -> Result<WorkItem> {
        let row: Option<(String,String,i64,i64,String,String)> = self.conn.query_row(
            "SELECT project_id,goal_id,goal_revision,revision,title,state FROM work_items WHERE id=?1 AND project_id=?2",
            params![id.to_string(),project.to_string()],
            |r| Ok((r.get(0)?,r.get(1)?,r.get(2)?,r.get(3)?,r.get(4)?,r.get(5)?)),
        ).optional()?;
        let (project_id, goal_id, goal_revision, revision, title, state) =
            row.ok_or(Error::NotFound("WorkItem"))?;
        Ok(WorkItem {
            id,
            project_id: project_id.parse()?,
            goal_id: goal_id.parse()?,
            goal_revision,
            revision,
            title,
            state,
        })
    }

    /// Query a goal's WorkItems without relying on names, UI caches, or
    /// implicitly global identifiers. The parent Goal must belong to project.
    pub fn work_items_for_goal(&self, project: ProjectId, goal: GoalId) -> Result<Vec<WorkItem>> {
        self.goal(project, goal)?;
        let mut stmt = self.conn.prepare(
            "SELECT id,goal_revision,revision,title,state
             FROM work_items WHERE project_id=?1 AND goal_id=?2
             ORDER BY created_at_ms,id",
        )?;
        let rows = stmt.query_map(params![project.to_string(), goal.to_string()], |r| {
            Ok((
                r.get::<_, String>(0)?,
                r.get::<_, i64>(1)?,
                r.get::<_, i64>(2)?,
                r.get::<_, String>(3)?,
                r.get::<_, String>(4)?,
            ))
        })?;
        let mut items = Vec::new();
        for row in rows {
            let (raw_id, goal_revision, revision, title, state) = row?;
            items.push(WorkItem {
                id: raw_id.parse()?,
                project_id: project,
                goal_id: goal,
                goal_revision,
                revision,
                title,
                state,
            });
        }
        Ok(items)
    }

    /// Read immutable revisions, including the original text, so a client can
    /// compare changes without treating a changed title as a new identity.
    pub fn work_item_history(
        &self,
        project: ProjectId,
        id: WorkItemId,
    ) -> Result<Vec<WorkItemRevision>> {
        self.work_item(project, id)?;
        let mut stmt = self.conn.prepare(
            "SELECT revision,goal_revision,title,created_at_ms
             FROM work_item_revisions WHERE work_item_id=?1 ORDER BY revision",
        )?;
        let rows = stmt.query_map(params![id.to_string()], |r| {
            Ok(WorkItemRevision {
                work_item_id: id,
                revision: r.get(0)?,
                goal_revision: r.get(1)?,
                title: r.get(2)?,
                created_at_ms: r.get(3)?,
            })
        })?;
        let mut result = Vec::new();
        for row in rows {
            result.push(row?);
        }
        Ok(result)
    }

    /// Query every immutable Attempt ever made against this WorkItem; this
    /// includes older revisions, whose former authority must never be inferred.
    pub fn attempts_for_work_item(
        &self,
        project: ProjectId,
        id: WorkItemId,
    ) -> Result<Vec<Attempt>> {
        self.work_item(project, id)?;
        let mut stmt = self.conn.prepare(
            "SELECT id,work_item_revision,predecessor_id,state
             FROM attempts WHERE project_id=?1 AND work_item_id=?2
             ORDER BY created_at_ms,id",
        )?;
        let rows = stmt.query_map(params![project.to_string(), id.to_string()], |r| {
            Ok((
                r.get::<_, String>(0)?,
                r.get::<_, i64>(1)?,
                r.get::<_, Option<String>>(2)?,
                r.get::<_, String>(3)?,
            ))
        })?;
        let mut result = Vec::new();
        for row in rows {
            let (raw_id, work_item_revision, predecessor_id, state) = row?;
            result.push(Attempt {
                id: raw_id.parse()?,
                project_id: project,
                work_item_id: id,
                work_item_revision,
                predecessor: predecessor_id.map(|v| v.parse()).transpose()?,
                state,
            });
        }
        Ok(result)
    }

    /// Optimistically revise a WorkItem draft without erasing older Attempts.
    /// This does not approve work or authorize an executor.
    pub fn revise_work_item_draft(
        &mut self,
        project: ProjectId,
        id: WorkItemId,
        expected_work_revision: i64,
        expected_goal_revision: i64,
        new_title: &str,
    ) -> Result<WorkItem> {
        required(new_title, "WorkItem title is required")?;
        if expected_work_revision < 1 || expected_goal_revision < 1 {
            return Err(Error::InvalidInput("Expected revisions must be positive"));
        }
        let tx = self
            .conn
            .transaction_with_behavior(TransactionBehavior::Immediate)?;
        let row: Option<(String, String, i64, i64)> = tx
            .query_row(
                "SELECT project_id,goal_id,goal_revision,revision FROM work_items WHERE id=?1",
                params![id.to_string()],
                |r| Ok((r.get(0)?, r.get(1)?, r.get(2)?, r.get(3)?)),
            )
            .optional()?;
        let (actual_project, goal_id, bound_goal_revision, current_work_revision) =
            row.ok_or(Error::NotFound("WorkItem"))?;
        if actual_project != project.to_string() {
            return Err(Error::ScopeMismatch);
        }
        let actual_goal_revision = current_goal_revision(&tx, project, goal_id.parse()?)?;
        // Two distinct fences: the WorkItem is permanently bound to its
        // original Goal revision, while the caller supplies an expected
        // current revision. If the binding itself is stale, reporting the
        // caller's expected==current hides the actual conflict.
        if bound_goal_revision != actual_goal_revision {
            log_rejection(
                &tx,
                project,
                "WorkItem",
                &id.to_string(),
                "GOAL_BINDING_STALE",
                &json!({"expected_goal_revision":expected_goal_revision,
                    "bound_goal_revision":bound_goal_revision,
                    "current_goal_revision":actual_goal_revision,
                    "proposed_title":new_title})
                .to_string(),
            )?;
            tx.commit()?;
            return Err(Error::RevisionConflict {
                expected: bound_goal_revision,
                current: actual_goal_revision,
            });
        }
        if expected_goal_revision != actual_goal_revision {
            log_rejection(
                &tx,
                project,
                "WorkItem",
                &id.to_string(),
                "GOAL_REVISION_STALE",
                &json!({"expected_goal_revision":expected_goal_revision,
                    "bound_goal_revision":bound_goal_revision,
                    "current_goal_revision":actual_goal_revision,
                    "proposed_title":new_title})
                .to_string(),
            )?;
            tx.commit()?;
            return Err(Error::RevisionConflict {
                expected: expected_goal_revision,
                current: actual_goal_revision,
            });
        }
        if expected_work_revision != current_work_revision {
            log_rejection(
                &tx,
                project,
                "WorkItem",
                &id.to_string(),
                "WORK_REVISION_STALE",
                &json!({"expected_work_revision":expected_work_revision,
                    "current_work_revision":current_work_revision,
                    "proposed_title":new_title})
                .to_string(),
            )?;
            tx.commit()?;
            return Err(Error::RevisionConflict {
                expected: expected_work_revision,
                current: current_work_revision,
            });
        }
        let next = current_work_revision
            .checked_add(1)
            .ok_or(Error::InvalidInput("WorkItem revision overflow"))?;
        let updated = tx.execute(
            "UPDATE work_items SET revision=?1,title=?2
             WHERE id=?3 AND project_id=?4 AND revision=?5
               AND goal_revision=?6 AND state='DRAFT'",
            params![
                next,
                new_title,
                id.to_string(),
                project.to_string(),
                current_work_revision,
                actual_goal_revision
            ],
        )?;
        if updated != 1 {
            return Err(Error::InvalidInput("Only DRAFT WorkItems may be revised"));
        }
        tx.execute(
            "INSERT INTO work_item_revisions
             (work_item_id,revision,goal_revision,title,created_at_ms)
             VALUES (?1,?2,?3,?4,?5)",
            params![
                id.to_string(),
                next,
                bound_goal_revision,
                new_title,
                now_ms()
            ],
        )?;
        append_event(
            &tx,
            project,
            "WorkItem",
            &id.to_string(),
            "WORK_ITEM_DRAFT_REVISED",
            &json!({"previous_revision":current_work_revision,
                "revision":next,"goal_revision":actual_goal_revision,
                "title":new_title,"wk03_revision_v1":true})
            .to_string(),
        )?;
        tx.commit()?;
        self.work_item(project, id)
    }

    /// Attempt creation is never a dispatch. A retry is a new AttemptId.
    pub fn create_attempt(
        &mut self,
        project: ProjectId,
        item_id: WorkItemId,
        predecessor: Option<AttemptId>,
        idempotency_key: &str,
    ) -> Result<Attempt> {
        required(idempotency_key, "Attempt idempotency key is required")?;
        let tx = self
            .conn
            .transaction_with_behavior(TransactionBehavior::Immediate)?;
        // An exact replay of a committed Attempt returns its historical ID.
        // It does not create another Attempt even after the WorkItem changed.
        // New requests still pass the current Goal/Work revision fences below.
        let original_work_revision: Option<i64> = tx
            .query_row(
                "SELECT a.work_item_revision FROM idempotency i
             JOIN attempts a ON a.id=i.object_id
             WHERE i.project_id=?1 AND i.operation='ATTEMPT'
               AND i.key=?2 AND a.project_id=?1",
                params![project.to_string(), idempotency_key],
                |r| r.get(0),
            )
            .optional()?;
        if let Some(stored_revision) = original_work_revision {
            let predecessor_key = predecessor.map(|x| x.to_string()).unwrap_or_default();
            let historical_fingerprint = digest_fields(&[
                &project.to_string(),
                &item_id.to_string(),
                &stored_revision.to_string(),
                &predecessor_key,
            ]);
            match idempotent_lookup(
                &tx,
                project,
                "ATTEMPT",
                idempotency_key,
                &historical_fingerprint,
            ) {
                Ok(Some(existing)) => {
                    let id: AttemptId = existing.parse()?;
                    drop(tx);
                    return self.attempt(project, id);
                }
                Err(Error::IdempotencyConflict) => {
                    log_rejection(
                        &tx,
                        project,
                        "Attempt",
                        &item_id.to_string(),
                        "IDEMPOTENCY_KEY_REUSE",
                        &json!({"key":idempotency_key,
                            "requested_work_item":item_id.to_string(),
                            "predecessor":predecessor_key,
                            "original_work_revision":stored_revision})
                        .to_string(),
                    )?;
                    tx.commit()?;
                    return Err(Error::IdempotencyConflict);
                }
                Err(e) => return Err(e),
                Ok(None) => {
                    return Err(Error::IntegrityFailure(
                        "Existing Attempt key lost its object binding",
                    ))
                }
            }
        }
        let item: Option<(String, String, i64, i64)> = tx
            .query_row(
                "SELECT project_id,goal_id,goal_revision,revision FROM work_items WHERE id=?1",
                params![item_id.to_string()],
                |r| Ok((r.get(0)?, r.get(1)?, r.get(2)?, r.get(3)?)),
            )
            .optional()?;
        let (actual_project, parent_goal, bound_goal_revision, item_revision) =
            item.ok_or(Error::NotFound("WorkItem"))?;
        if actual_project != project.to_string() {
            return Err(Error::ScopeMismatch);
        }
        let current = current_goal_revision(&tx, project, parent_goal.parse()?)?;
        if current != bound_goal_revision {
            let detail = json!({"goal_id":parent_goal,"bound_revision":bound_goal_revision,
                "current_revision":current})
            .to_string();
            log_rejection(
                &tx,
                project,
                "Attempt",
                &item_id.to_string(),
                "GOAL_REVISION_STALE",
                &detail,
            )?;
            tx.commit()?;
            return Err(Error::RevisionConflict {
                expected: bound_goal_revision,
                current,
            });
        }
        if let Some(previous) = predecessor {
            let prior: Option<(String, String)> = tx
                .query_row(
                    "SELECT project_id,work_item_id FROM attempts WHERE id=?1",
                    params![previous.to_string()],
                    |r| Ok((r.get(0)?, r.get(1)?)),
                )
                .optional()?;
            match prior {
                Some((p, w)) if p == project.to_string() && w == item_id.to_string() => {}
                _ => return Err(Error::ScopeMismatch),
            }
        }
        let predecessor_key = predecessor.map(|x| x.to_string()).unwrap_or_default();
        let fingerprint = digest_fields(&[
            &project.to_string(),
            &item_id.to_string(),
            &item_revision.to_string(),
            &predecessor_key,
        ]);
        match idempotent_lookup(&tx, project, "ATTEMPT", idempotency_key, &fingerprint) {
            Ok(Some(existing)) => {
                let id: AttemptId = existing.parse()?;
                drop(tx);
                return self.attempt(project, id);
            }
            Err(Error::IdempotencyConflict) => {
                log_rejection(
                    &tx,
                    project,
                    "Attempt",
                    &item_id.to_string(),
                    "IDEMPOTENCY_KEY_REUSE",
                    &json!({"key":idempotency_key,"work_item_revision":item_revision,
                        "predecessor":predecessor_key,"fingerprint":fingerprint})
                    .to_string(),
                )?;
                tx.commit()?;
                return Err(Error::IdempotencyConflict);
            }
            Err(e) => return Err(e),
            Ok(None) => {}
        }
        let attempt = Attempt {
            id: AttemptId::new(),
            project_id: project,
            work_item_id: item_id,
            work_item_revision: item_revision,
            predecessor,
            state: "CREATED_NOT_DISPATCHED".to_string(),
        };
        tx.execute(
            "INSERT INTO attempts (id,project_id,work_item_id,work_item_revision,predecessor_id,state,created_at_ms)
             VALUES (?1,?2,?3,?4,?5,'CREATED_NOT_DISPATCHED',?6)",
            params![attempt.id.to_string(),project.to_string(),item_id.to_string(),
                item_revision,predecessor.map(|x|x.to_string()),now_ms()],
        )?;
        idempotent_insert(
            &tx,
            project,
            "ATTEMPT",
            idempotency_key,
            &fingerprint,
            &attempt.id.to_string(),
        )?;
        append_event(
            &tx,
            project,
            "Attempt",
            &attempt.id.to_string(),
            "ATTEMPT_CREATED_NOT_DISPATCHED",
            &json!({"work_item_id":item_id.to_string(),
                "work_item_revision":item_revision,"predecessor":predecessor.map(|x|x.to_string()),
                "idempotency_key_digest":digest_fields(&[
                    "WK03_REPLAY_KEY_V1",&project.to_string(),idempotency_key
                ]),"wk03_replay_key_v1":true})
            .to_string(),
        )?;
        tx.commit()?;
        Ok(attempt)
    }

    pub fn attempt(&self, project: ProjectId, id: AttemptId) -> Result<Attempt> {
        let row: Option<(String,String,i64,Option<String>,String)> = self.conn.query_row(
            "SELECT project_id,work_item_id,work_item_revision,predecessor_id,state FROM attempts WHERE id=?1 AND project_id=?2",
            params![id.to_string(),project.to_string()],
            |r| Ok((r.get(0)?,r.get(1)?,r.get(2)?,r.get(3)?,r.get(4)?)),
        ).optional()?;
        let (p, w, rev, prev, state) = row.ok_or(Error::NotFound("Attempt"))?;
        Ok(Attempt {
            id,
            project_id: p.parse()?,
            work_item_id: w.parse()?,
            work_item_revision: rev,
            predecessor: prev.map(|s| s.parse()).transpose()?,
            state,
        })
    }

    /// Persist a source of a decision as UNVERIFIED. WK-03 never turns it into
    /// Human approval or a live authorizing decision.
    pub fn record_decision_source(
        &mut self,
        project: ProjectId,
        goal: GoalId,
        kind: &str,
        source_ref: &str,
    ) -> Result<DecisionId> {
        required(kind, "Decision kind is required")?;
        required(source_ref, "Decision source is required")?;
        let tx = self
            .conn
            .transaction_with_behavior(TransactionBehavior::Immediate)?;
        let goal_revision = current_goal_revision(&tx, project, goal)?;
        let id = DecisionId::new();
        tx.execute(
            "INSERT INTO decisions
             (id,project_id,goal_id,kind,source_ref,verification_state,created_at_ms,goal_revision)
             VALUES (?1,?2,?3,?4,?5,'UNVERIFIED',?6,?7)",
            params![
                id.to_string(),
                project.to_string(),
                goal.to_string(),
                kind,
                source_ref,
                now_ms(),
                goal_revision
            ],
        )?;
        append_event(
            &tx,
            project,
            "Decision",
            &id.to_string(),
            "DECISION_SOURCE_UNVERIFIED",
            &json!({"goal_id":goal.to_string(),"goal_revision":goal_revision,
                "source_ref":source_ref,"kind":kind,"wk03_decision_v1":true})
            .to_string(),
        )?;
        tx.commit()?;
        Ok(id)
    }

    /// Passive provenance record only; not a permit and no ALLOW gate exists here.
    pub fn record_grant_reference(
        &mut self,
        project: ProjectId,
        goal: GoalId,
        decision: DecisionId,
        scope_digest: &str,
    ) -> Result<GrantRecordId> {
        required(scope_digest, "Exact scope digest is required")?;
        let tx = self
            .conn
            .transaction_with_behavior(TransactionBehavior::Immediate)?;
        let current_revision = current_goal_revision(&tx, project, goal)?;
        let decision_row: Option<(String, Option<i64>)> = tx
            .query_row(
                "SELECT goal_id,goal_revision FROM decisions
             WHERE id=?1 AND project_id=?2",
                params![decision.to_string(), project.to_string()],
                |r| Ok((r.get(0)?, r.get(1)?)),
            )
            .optional()?;
        let (decision_goal, decision_revision) = decision_row.ok_or(Error::ScopeMismatch)?;
        if decision_goal != goal.to_string() {
            return Err(Error::ScopeMismatch);
        }
        // A legacy UNKNOWN decision is not silently assigned today's revision.
        let Some(bound_revision) = decision_revision else {
            log_rejection(
                &tx,
                project,
                "GrantRecord",
                &decision.to_string(),
                "UNKNOWN_DECISION_REVISION",
                &json!({"decision_id":decision.to_string(),
                    "goal_id":goal.to_string(),"scope_digest":scope_digest})
                .to_string(),
            )?;
            tx.commit()?;
            return Err(Error::InvalidInput("Decision Goal revision is unknown"));
        };
        if bound_revision != current_revision {
            log_rejection(
                &tx,
                project,
                "GrantRecord",
                &decision.to_string(),
                "STALE_DECISION_REVISION",
                &json!({"decision_id":decision.to_string(),
                    "decision_revision":bound_revision,
                    "current_revision":current_revision,"scope_digest":scope_digest})
                .to_string(),
            )?;
            tx.commit()?;
            return Err(Error::RevisionConflict {
                expected: bound_revision,
                current: current_revision,
            });
        }
        let id = GrantRecordId::new();
        tx.execute(
            "INSERT INTO grant_records
             (id,project_id,goal_id,decision_id,scope_digest,state,created_at_ms,goal_revision)
             VALUES (?1,?2,?3,?4,?5,'RECORDED_UNVERIFIED',?6,?7)",
            params![
                id.to_string(),
                project.to_string(),
                goal.to_string(),
                decision.to_string(),
                scope_digest,
                now_ms(),
                bound_revision
            ],
        )?;
        append_event(
            &tx,
            project,
            "GrantRecord",
            &id.to_string(),
            "GRANT_REFERENCE_UNVERIFIED",
            &json!({"decision_id":decision.to_string(),
                "goal_revision":bound_revision,"scope_digest":scope_digest,
                "goal_id":goal.to_string(),"wk03_grant_v1":true})
            .to_string(),
        )?;
        tx.commit()?;
        Ok(id)
    }

    /// Evidence remains UNVERIFIED even when its source_kind is TOOL_LOG or
    /// HUMAN_DECISION_SOURCE. Verification/acceptance is a different authority.
    pub fn record_evidence(
        &mut self,
        project: ProjectId,
        goal: GoalId,
        attempt: Option<AttemptId>,
        source_kind: &str,
        source_ref: &str,
        claimed_digest: &str,
    ) -> Result<EvidenceId> {
        for (v, label) in [
            (source_kind, "Evidence source kind is required"),
            (source_ref, "Evidence source reference is required"),
            (claimed_digest, "Evidence digest is required"),
        ] {
            required(v, label)?;
        }
        let tx = self
            .conn
            .transaction_with_behavior(TransactionBehavior::Immediate)?;
        let current_revision = current_goal_revision(&tx, project, goal)?;
        let evidence_revision = if let Some(attempt_id) = attempt {
            // Evidence arriving later about an old Attempt must remain bound
            // to that Attempt's original Goal revision; never claim it applies
            // to the current, potentially changed, engineering target.
            let attempt_binding: Option<(String, i64)> = tx
                .query_row(
                    "SELECT w.goal_id,w.goal_revision FROM attempts a
                 JOIN work_items w ON a.work_item_id=w.id
                 WHERE a.id=?1 AND a.project_id=?2 AND w.project_id=?2",
                    params![attempt_id.to_string(), project.to_string()],
                    |r| Ok((r.get(0)?, r.get(1)?)),
                )
                .optional()?;
            let (attempt_goal, revision) = attempt_binding.ok_or(Error::ScopeMismatch)?;
            if attempt_goal != goal.to_string() {
                return Err(Error::ScopeMismatch);
            }
            revision
        } else {
            current_revision
        };
        let id = EvidenceId::new();
        tx.execute(
            "INSERT INTO evidence
             (id,project_id,goal_id,attempt_id,source_kind,source_ref,
              claimed_digest,verification_state,created_at_ms,goal_revision)
             VALUES (?1,?2,?3,?4,?5,?6,?7,'UNVERIFIED',?8,?9)",
            params![
                id.to_string(),
                project.to_string(),
                goal.to_string(),
                attempt.map(|a| a.to_string()),
                source_kind,
                source_ref,
                claimed_digest,
                now_ms(),
                evidence_revision
            ],
        )?;
        append_event(
            &tx,
            project,
            "Evidence",
            &id.to_string(),
            "EVIDENCE_UNVERIFIED",
            &json!({"goal_revision":evidence_revision,
                "source_kind":source_kind,"source_ref":source_ref,
                "goal_id":goal.to_string(),"attempt_id":attempt.map(|x|x.to_string()),
                "claimed_digest":claimed_digest,"wk03_evidence_v1":true})
            .to_string(),
        )?;
        tx.commit()?;
        Ok(id)
    }

    /// Write-before-effect metadata ONLY. No process launch, network call,
    /// Git write or external action is reachable from this method.
    pub fn record_effect_intent(
        &mut self,
        project: ProjectId,
        goal: GoalId,
        attempt: AttemptId,
        idempotency_key: &str,
        exact_scope_digest: &str,
    ) -> Result<EffectIntent> {
        required(idempotency_key, "EffectIntent idempotency key is required")?;
        required(exact_scope_digest, "Exact effect scope digest is required")?;
        let tx = self
            .conn
            .transaction_with_behavior(TransactionBehavior::Immediate)?;
        // A previously persisted intent is only an immutable local receipt,
        // never an execution instruction. Exact retries must still return
        // that receipt after the parent Goal/WorkItem changed. The original
        // goal revision belongs to the stored object, not the latest Goal.
        let prior_receipt: Option<(i64, String)> = tx
            .query_row(
                "SELECT e.goal_revision,e.idempotency_key FROM idempotency i
             JOIN effect_intents e ON e.id=i.object_id
             WHERE i.project_id=?1 AND i.operation='EFFECT_INTENT'
               AND i.key=?2 AND e.project_id=?1",
                params![project.to_string(), idempotency_key],
                |r| Ok((r.get(0)?, r.get(1)?)),
            )
            .optional()?;
        if let Some((original_revision, original_key)) = prior_receipt {
            // Unlike legacy WorkItem/Attempt, an EffectIntent itself retains
            // its original request key. Check this before replay even if an
            // external actor modified the database after Store::open.
            if original_key != idempotency_key {
                return Err(Error::IntegrityFailure(
                    "effect intent replay key no longer matches its object",
                ));
            }
            let historical_fingerprint = digest_fields(&[
                &project.to_string(),
                &goal.to_string(),
                &original_revision.to_string(),
                &attempt.to_string(),
                exact_scope_digest,
            ]);
            match idempotent_lookup(
                &tx,
                project,
                "EFFECT_INTENT",
                idempotency_key,
                &historical_fingerprint,
            ) {
                Ok(Some(existing)) => {
                    let id: EffectIntentId = existing.parse()?;
                    drop(tx);
                    return self.effect_intent(project, id);
                }
                Err(Error::IdempotencyConflict) => {
                    log_rejection(
                        &tx,
                        project,
                        "EffectIntent",
                        &attempt.to_string(),
                        "IDEMPOTENCY_KEY_REUSE",
                        &json!({"key":idempotency_key,
                            "requested_attempt":attempt.to_string(),
                            "scope_digest":exact_scope_digest,
                            "historical_revision":original_revision})
                        .to_string(),
                    )?;
                    tx.commit()?;
                    return Err(Error::IdempotencyConflict);
                }
                Err(e) => return Err(e),
                Ok(None) => {
                    return Err(Error::IntegrityFailure(
                        "Existing effect intent key lost its object binding",
                    ))
                }
            }
        }
        let goal_revision = current_goal_revision(&tx, project, goal)?;
        let bound: Option<(String, i64, i64, i64)> = tx
            .query_row(
                "SELECT w.goal_id,w.goal_revision,w.revision,a.work_item_revision
             FROM attempts a JOIN work_items w ON a.work_item_id=w.id
             WHERE a.id=?1 AND a.project_id=?2 AND w.project_id=?2",
                params![attempt.to_string(), project.to_string()],
                |r| Ok((r.get(0)?, r.get(1)?, r.get(2)?, r.get(3)?)),
            )
            .optional()?;
        let (attempt_goal, bound_revision, current_work_revision, attempt_work_revision) =
            bound.ok_or(Error::ScopeMismatch)?;
        if attempt_goal != goal.to_string() {
            return Err(Error::ScopeMismatch);
        }
        if bound_revision != goal_revision {
            let detail =
                json!({"attempt_id":attempt.to_string(),"bound_goal_revision":bound_revision,
                "current_goal_revision":goal_revision,"scope_digest":exact_scope_digest})
                .to_string();
            log_rejection(
                &tx,
                project,
                "EffectIntent",
                &attempt.to_string(),
                "GOAL_REVISION_STALE",
                &detail,
            )?;
            tx.commit()?;
            return Err(Error::RevisionConflict {
                expected: bound_revision,
                current: goal_revision,
            });
        }
        if attempt_work_revision != current_work_revision {
            log_rejection(
                &tx,
                project,
                "EffectIntent",
                &attempt.to_string(),
                "WORK_REVISION_STALE",
                &json!({"attempt_id":attempt.to_string(),
                    "attempt_work_revision":attempt_work_revision,
                    "current_work_revision":current_work_revision,
                    "scope_digest":exact_scope_digest})
                .to_string(),
            )?;
            tx.commit()?;
            return Err(Error::RevisionConflict {
                expected: attempt_work_revision,
                current: current_work_revision,
            });
        }
        let fingerprint = digest_fields(&[
            &project.to_string(),
            &goal.to_string(),
            &goal_revision.to_string(),
            &attempt.to_string(),
            exact_scope_digest,
        ]);
        match idempotent_lookup(&tx, project, "EFFECT_INTENT", idempotency_key, &fingerprint) {
            Ok(Some(existing)) => {
                let id: EffectIntentId = existing.parse()?;
                drop(tx);
                return self.effect_intent(project, id);
            }
            Err(Error::IdempotencyConflict) => {
                log_rejection(
                    &tx,
                    project,
                    "EffectIntent",
                    &attempt.to_string(),
                    "IDEMPOTENCY_KEY_REUSE",
                    &json!({"key":idempotency_key,"goal_revision":goal_revision,
                        "scope_digest":exact_scope_digest,"fingerprint":fingerprint})
                    .to_string(),
                )?;
                tx.commit()?;
                return Err(Error::IdempotencyConflict);
            }
            Err(e) => return Err(e),
            Ok(None) => {}
        }
        let intent = EffectIntent {
            id: EffectIntentId::new(),
            project_id: project,
            goal_id: goal,
            goal_revision,
            attempt_id: attempt,
            idempotency_key: idempotency_key.to_owned(),
            effect_scope_digest: exact_scope_digest.to_owned(),
            state: "INTENT_RECORDED".to_owned(),
        };
        tx.execute(
            "INSERT INTO effect_intents (id,project_id,goal_id,goal_revision,attempt_id,idempotency_key,scope_digest,state,created_at_ms)
             VALUES (?1,?2,?3,?4,?5,?6,?7,'INTENT_RECORDED',?8)",
            params![intent.id.to_string(),project.to_string(),goal.to_string(),
                goal_revision,attempt.to_string(),idempotency_key,exact_scope_digest,now_ms()],
        )?;
        idempotent_insert(
            &tx,
            project,
            "EFFECT_INTENT",
            idempotency_key,
            &fingerprint,
            &intent.id.to_string(),
        )?;
        append_event(
            &tx,
            project,
            "EffectIntent",
            &intent.id.to_string(),
            "EFFECT_INTENT_RECORDED_NOT_SENT",
            &json!({"attempt_id":attempt.to_string(),"goal_revision":goal_revision,
                "scope_digest":exact_scope_digest,
                "idempotency_key_digest":digest_fields(&[
                    "WK03_REPLAY_KEY_V1",&project.to_string(),idempotency_key
                ]),"wk03_replay_key_v1":true})
            .to_string(),
        )?;
        tx.commit()?;
        Ok(intent)
    }

    pub fn effect_intent(&self, project: ProjectId, id: EffectIntentId) -> Result<EffectIntent> {
        let row:Option<(String,String,i64,String,String,String,String)>=self.conn.query_row(
            "SELECT project_id,goal_id,goal_revision,attempt_id,idempotency_key,scope_digest,state
             FROM effect_intents WHERE id=?1 AND project_id=?2",
            params![id.to_string(),project.to_string()],
            |r|Ok((r.get(0)?,r.get(1)?,r.get(2)?,r.get(3)?,r.get(4)?,r.get(5)?,r.get(6)?)),
        ).optional()?;
        let (p, g, goal_revision, a, key, scope, state) =
            row.ok_or(Error::NotFound("EffectIntent"))?;
        Ok(EffectIntent {
            id,
            project_id: p.parse()?,
            goal_id: g.parse()?,
            goal_revision,
            attempt_id: a.parse()?,
            idempotency_key: key,
            effect_scope_digest: scope,
            state,
        })
    }

    /// Event history is append-only inside the WK-03 API and protected against
    /// ordinary SQLite UPDATE/DELETE by triggers. Digest is integrity, not an
    /// externally signed authority or protection against DB-administrator tampering.
    pub fn events(&self, project: ProjectId) -> Result<Vec<Event>> {
        self.project(project)?;
        let mut stmt=self.conn.prepare(
            "SELECT seq,project_id,object_kind,object_id,event_kind,payload_json,previous_digest,digest,created_at_ms
             FROM events WHERE project_id=?1 ORDER BY seq ASC")?;
        let rows = stmt.query_map(params![project.to_string()], |r| {
            Ok((
                r.get::<_, i64>(0)?,
                r.get::<_, String>(1)?,
                r.get::<_, String>(2)?,
                r.get::<_, String>(3)?,
                r.get::<_, String>(4)?,
                r.get::<_, String>(5)?,
                r.get::<_, String>(6)?,
                r.get::<_, String>(7)?,
                r.get::<_, i64>(8)?,
            ))
        })?;
        let mut out = Vec::new();
        for row in rows {
            let (seq, p, kind, id, event_kind, payload, previous_digest, digest, created_at_ms) =
                row?;
            out.push(Event {
                seq,
                created_at_ms,
                project_id: p.parse()?,
                object_kind: kind,
                object_id: id,
                event_kind,
                payload_json: payload,
                previous_digest,
                digest,
            });
        }
        Ok(out)
    }

    /// Project-scoped bounded audit readback. Use this for normal consumers
    /// instead of events(), which retains its original unbounded legacy API.
    /// The cursor is the global SQLite event sequence; gaps from other
    /// projects are expected and must never be filled from another project.
    /// Rows contain raw stored timestamps, not authoritative wall-clock proof.
    pub fn events_after(
        &self,
        project: ProjectId,
        after_seq: Option<i64>,
        limit: usize,
    ) -> Result<Vec<Event>> {
        if limit == 0 || limit > 500 {
            return Err(Error::InvalidInput(
                "Audit event page limit must be 1..=500",
            ));
        }
        let cursor = after_seq.unwrap_or(0);
        if cursor < 0 {
            return Err(Error::InvalidInput(
                "Audit event cursor must not be negative",
            ));
        }
        self.project(project)?;
        // A cursor is the last Event of THIS Project, not an arbitrary global
        // row number. Without a project-bound cursor check, passing an Event
        // from another project could silently skip valid local history.
        if after_seq.is_some() {
            let belongs_to_project: i64 = self.conn.query_row(
                "SELECT EXISTS(
                    SELECT 1 FROM events WHERE seq=?1 AND project_id=?2
                 )",
                params![cursor, project.to_string()],
                |r| r.get(0),
            )?;
            if belongs_to_project == 0 {
                return Err(Error::NotFound("Event cursor"));
            }
        }
        // Existing events_project_seq(project_id,seq) supports a range seek,
        // so each page is bounded rather than scanning all project history.
        let mut stmt = self.conn.prepare(
            "SELECT seq,project_id,object_kind,object_id,event_kind,payload_json,
                    previous_digest,digest,created_at_ms
             FROM events WHERE project_id=?1 AND seq>?2
             ORDER BY seq ASC LIMIT ?3",
        )?;
        let rows = stmt.query_map(params![project.to_string(), cursor, limit as i64], |r| {
            Ok((
                r.get::<_, i64>(0)?,
                r.get::<_, String>(1)?,
                r.get::<_, String>(2)?,
                r.get::<_, String>(3)?,
                r.get::<_, String>(4)?,
                r.get::<_, String>(5)?,
                r.get::<_, String>(6)?,
                r.get::<_, String>(7)?,
                r.get::<_, i64>(8)?,
            ))
        })?;
        let mut page = Vec::with_capacity(limit);
        for row in rows {
            let (seq, p, kind, id, event_kind, payload, previous_digest, digest, created_at_ms) =
                row?;
            page.push(Event {
                seq,
                created_at_ms,
                project_id: p.parse()?,
                object_kind: kind,
                object_id: id,
                event_kind,
                payload_json: payload,
                previous_digest,
                digest,
            });
        }
        Ok(page)
    }

    /// Verify the append-only digest chain for one project. This is the
    /// per-project digest contract only; full recovery/backup validation goes
    /// through `verify_integrity()`, which also checks timestamp witnesses and
    /// semantic provenance links.
    pub fn verify_event_chain(&self, project: ProjectId) -> Result<usize> {
        self.project(project)?;
        verify_event_digest_chain(&self.conn, project)
    }

    pub fn rejection_count(&self, project: ProjectId) -> Result<i64> {
        self.project(project)?;
        Ok(self.conn.query_row(
            "SELECT COUNT(*) FROM rejected_proposals WHERE project_id=?1",
            params![project.to_string()],
            |r| r.get(0),
        )?)
    }

    /// Return full refusal evidence, not just a count. The cursor is the ID of
    /// the last record read in THIS project; ordering by (timestamp, ID) makes
    /// same-millisecond entries deterministic across restarts. The bounded page
    /// cannot issue grants or execute a proposal and provides no authorization
    /// beyond the WK-03 project-scoped persistence contract.
    pub fn rejected_proposals(
        &self,
        project: ProjectId,
        after: Option<RejectedProposalId>,
        limit: usize,
    ) -> Result<Vec<RejectedProposal>> {
        if !(1..=500).contains(&limit) {
            return Err(Error::InvalidInput(
                "Rejection page size must be within 1..=500",
            ));
        }
        self.project(project)?;
        let (after_ms, after_id) = match after {
            Some(cursor) => {
                let ms: Option<i64> = self
                    .conn
                    .query_row(
                        "SELECT created_at_ms FROM rejected_proposals
                     WHERE id=?1 AND project_id=?2",
                        params![cursor.to_string(), project.to_string()],
                        |r| r.get(0),
                    )
                    .optional()?;
                (
                    ms.ok_or(Error::NotFound("RejectedProposal cursor"))?,
                    cursor.to_string(),
                )
            }
            None => (i64::MIN, String::new()),
        };
        let mut stmt = self.conn.prepare(
            "SELECT id,object_kind,object_id,reason,payload_json,created_at_ms
             FROM rejected_proposals
             WHERE project_id=?1
               AND (created_at_ms,id)>(?2,?3)
             ORDER BY created_at_ms,id LIMIT ?4",
        )?;
        let rows = stmt.query_map(
            params![project.to_string(), after_ms, after_id, limit as i64],
            |r| {
                Ok((
                    r.get::<_, String>(0)?,
                    r.get::<_, String>(1)?,
                    r.get::<_, String>(2)?,
                    r.get::<_, String>(3)?,
                    r.get::<_, String>(4)?,
                    r.get::<_, i64>(5)?,
                ))
            },
        )?;
        let mut result = Vec::new();
        for row in rows {
            let (id, object_kind, object_id, reason, payload_json, created_at_ms) = row?;
            result.push(RejectedProposal {
                id: id.parse()?,
                project_id: project,
                object_kind,
                object_id,
                reason,
                payload_json,
                created_at_ms,
            });
        }
        Ok(result)
    }

    /// Creates a consistent SQLite point-in-time snapshot; does not replace an
    /// existing destination or make a claim about other distributed services.
    /// Publish a verified local snapshot only after it is complete.
    /// VACUUM INTO a final path can expose a partial or untrusted file if
    /// SQLite fails mid-copy. Instead, reserve a unique staging file in the
    /// destination directory and atomically hard-link it into place after
    /// the complete snapshot passes the regular recovery checks.
    ///
    /// A hard link is intentional: unlike rename(), it cannot replace an
    /// existing destination on Unix. If the filesystem lacks hard links,
    /// fail closed without exposing the staging backup as a valid result.
    /// This is a local filesystem contract, not distributed durability.
    pub fn backup_into(&self, destination: impl AsRef<Path>) -> Result<()> {
        let destination = destination.as_ref();
        // Path::exists() follows symlinks and returns false for a dangling
        // link. Reject ANY existing directory entry, even one pointing to a
        // missing target, before scanning or publishing an authority backup.
        match std::fs::symlink_metadata(destination) {
            Ok(_) => return Err(Error::InvalidInput("Backup destination already exists")),
            Err(error) if error.kind() == std::io::ErrorKind::NotFound => {}
            Err(error) => return Err(Error::Io(error)),
        }
        let parent = destination.parent().unwrap_or_else(|| Path::new("."));
        // Backup is an external filesystem side effect even though it is not
        // Agent dispatch. A symlinked parent can redirect sensitive engineering
        // history to a different directory before VACUUM INTO is attempted.
        // Refuse before reserving ANY staging file. The preflight is not a
        // substitute for protected parent directories against TOCTOU attacks.
        reject_initializer_symlink_components(parent, true)?;
        // Reject invalid output paths before the expensive full-source scan.
        self.verify_integrity()?;
        // Reserve the staging name exclusively; never use a shared predictable
        // path that could resolve to another project's file or a symlink.
        let mut reserved = None;
        for _ in 0..4 {
            let stage = parent.join(format!(
                ".hyagent-wk03-backup-{}.staging",
                uuid::Uuid::new_v4()
            ));
            match create_private_new_file(&stage) {
                Ok(file) => {
                    drop(file);
                    reserved = Some(stage);
                    break;
                }
                Err(e) if e.kind() == std::io::ErrorKind::AlreadyExists => continue,
                Err(e) => return Err(Error::Io(e)),
            }
        }
        let stage = reserved.ok_or(Error::InvalidInput(
            "Unable to reserve a unique backup staging path",
        ))?;
        let result = (|| -> Result<()> {
            let stage_name = stage
                .to_str()
                .ok_or(Error::InvalidInput("Backup staging path must be UTF-8"))?;
            self.conn.execute("VACUUM INTO ?1", params![stage_name])?;
            // The staged file is NEVER published before recovery verifies
            // physical integrity, relations, every project event chain and
            // the effective schema version.
            {
                let recovered = Store::open(&stage)?;
                recovered.verify_integrity()?;
            }
            // Flush database content before making the verified image visible.
            // Directory-entry durability across sudden power loss is not
            // guaranteed by this API and must not be represented as such.
            // Windows FlushFileBuffers needs a writable handle; File::open()
            // produces a read-only one and fails here with ERROR_ACCESS_DENIED.
            std::fs::OpenOptions::new()
                .write(true)
                .open(&stage)?
                .sync_all()?;
            std::fs::hard_link(&stage, destination)?;
            Ok(())
        })();
        // On failure, remove the untrusted image. If successful, the backup
        // retains its own hard link even after the staging name is removed.
        // Clean any uniquely named SQLite sidecars as well. The source path
        // and already published destination are never deleted here.
        for suffix in ["-wal", "-shm"] {
            let mut sidecar = stage.as_os_str().to_os_string();
            sidecar.push(suffix);
            let _ = std::fs::remove_file(std::path::PathBuf::from(sidecar));
        }
        let _ = std::fs::remove_file(&stage);
        result
    }
}

const RELATION_INTEGRITY_SQL: &str = r#"
SELECT
  EXISTS (
    SELECT 1 FROM goals g WHERE
      (SELECT count(*) FROM goal_revisions r WHERE r.goal_id=g.id)<>g.revision
      OR NOT EXISTS (SELECT 1 FROM goal_revisions r WHERE r.goal_id=g.id
         AND r.revision=g.revision AND r.title=g.title
         AND r.source_ref=g.source_ref AND r.owner_ref=g.owner_ref)
  )
  -- Revision counts plus a latest-row match are insufficient to reject
  -- a forged future-numbered historical row. Every historical revision must
  -- lie at or below the current revision. Owner binding is immutable across
  -- Goal revisions; WorkItem-to-Goal revision binding is immutable too.
  OR EXISTS (
    SELECT 1 FROM goal_revisions r JOIN goals g ON g.id=r.goal_id
    LEFT JOIN goal_revisions first
      ON first.goal_id=r.goal_id AND first.revision=1
    WHERE r.revision>g.revision OR first.goal_id IS NULL
       OR r.owner_ref<>first.owner_ref
  )
  OR EXISTS (
    SELECT 1 FROM work_item_revisions r
      JOIN work_items w ON w.id=r.work_item_id
    WHERE r.revision>w.revision
       OR r.goal_revision<>w.goal_revision
  )
  OR EXISTS (
    SELECT 1 FROM work_items w JOIN goals g ON g.id=w.goal_id
    WHERE w.project_id<>g.project_id
       OR NOT EXISTS (SELECT 1 FROM goal_revisions r
          WHERE r.goal_id=w.goal_id AND r.revision=w.goal_revision)
  )
  OR EXISTS (
    SELECT 1 FROM work_items w WHERE
       (SELECT count(*) FROM work_item_revisions r
          WHERE r.work_item_id=w.id)<>w.revision
       OR NOT EXISTS (SELECT 1 FROM work_item_revisions r
          WHERE r.work_item_id=w.id AND r.revision=w.revision
            AND r.goal_revision=w.goal_revision AND r.title=w.title)
  )
  OR EXISTS (
    SELECT 1 FROM attempts a JOIN work_items w ON w.id=a.work_item_id
    LEFT JOIN attempts previous ON previous.id=a.predecessor_id
    WHERE a.project_id<>w.project_id
       OR NOT EXISTS (SELECT 1 FROM work_item_revisions r
          WHERE r.work_item_id=a.work_item_id AND r.revision=a.work_item_revision)
       OR (a.predecessor_id IS NOT NULL
          AND (previous.project_id<>a.project_id
               OR previous.work_item_id<>a.work_item_id))
  )
  OR EXISTS (
    SELECT 1 FROM decisions d JOIN goals g ON g.id=d.goal_id
    WHERE d.project_id<>g.project_id
       OR (d.goal_revision IS NOT NULL AND NOT EXISTS (
          SELECT 1 FROM goal_revisions r
          WHERE r.goal_id=d.goal_id AND r.revision=d.goal_revision))
  )
  OR EXISTS (
    SELECT 1 FROM grant_records x
      JOIN goals g ON g.id=x.goal_id
      JOIN decisions d ON d.id=x.decision_id
    WHERE x.project_id<>g.project_id OR x.project_id<>d.project_id
       OR x.goal_id<>d.goal_id
       OR (x.goal_revision IS NOT NULL AND
          (d.goal_revision IS NULL OR x.goal_revision<>d.goal_revision))
       OR (x.goal_revision IS NOT NULL AND NOT EXISTS (
          SELECT 1 FROM goal_revisions r
          WHERE r.goal_id=x.goal_id AND r.revision=x.goal_revision))
  )
  OR EXISTS (
    SELECT 1 FROM evidence e
      JOIN goals g ON g.id=e.goal_id
      LEFT JOIN attempts a ON a.id=e.attempt_id
      LEFT JOIN work_items w ON w.id=a.work_item_id
    WHERE e.project_id<>g.project_id
       OR (e.attempt_id IS NOT NULL
          AND (a.project_id<>e.project_id OR w.goal_id<>e.goal_id))
       OR (e.goal_revision IS NOT NULL AND NOT EXISTS (
          SELECT 1 FROM goal_revisions r
          WHERE r.goal_id=e.goal_id AND r.revision=e.goal_revision))
       OR (e.attempt_id IS NOT NULL AND e.goal_revision IS NOT NULL
          AND e.goal_revision<>w.goal_revision)
  )
  OR EXISTS (
    SELECT 1 FROM effect_intents i
      JOIN goals g ON g.id=i.goal_id
      JOIN attempts a ON a.id=i.attempt_id
      JOIN work_items w ON w.id=a.work_item_id
    WHERE i.project_id<>g.project_id OR i.project_id<>a.project_id
       OR i.project_id<>w.project_id OR i.goal_id<>w.goal_id
       OR i.goal_revision<>w.goal_revision
  )
  OR EXISTS (
    SELECT 1 FROM idempotency i
      LEFT JOIN goals g ON i.operation='REGISTER_GOAL' AND g.id=i.object_id
      LEFT JOIN work_items w ON i.operation='WORK_ITEM' AND w.id=i.object_id
      LEFT JOIN attempts a ON i.operation='ATTEMPT' AND a.id=i.object_id
      LEFT JOIN effect_intents e ON i.operation='EFFECT_INTENT' AND e.id=i.object_id
    WHERE i.operation NOT IN ('REGISTER_GOAL','WORK_ITEM','ATTEMPT','EFFECT_INTENT')
       OR (i.operation='REGISTER_GOAL' AND (g.id IS NULL OR g.project_id<>i.project_id))
       OR (i.operation='WORK_ITEM' AND (w.id IS NULL OR w.project_id<>i.project_id))
       OR (i.operation='ATTEMPT' AND (a.id IS NULL OR a.project_id<>i.project_id))
       OR (i.operation='EFFECT_INTENT' AND
          (e.id IS NULL OR e.project_id<>i.project_id
           OR e.idempotency_key<>i.key))
       -- A key cannot be rebound to an arbitrary valid object that never
       -- participated in its corresponding original creation event.
       OR NOT EXISTS (
           SELECT 1 FROM events ev
           WHERE ev.project_id=i.project_id AND ev.object_id=i.object_id
             AND ev.event_kind=CASE i.operation
               WHEN 'REGISTER_GOAL' THEN 'GOAL_DRAFT_REGISTERED'
               WHEN 'WORK_ITEM' THEN 'WORK_ITEM_DRAFT_CREATED'
               WHEN 'ATTEMPT' THEN 'ATTEMPT_CREATED_NOT_DISPATCHED'
               WHEN 'EFFECT_INTENT' THEN 'EFFECT_INTENT_RECORDED_NOT_SENT'
             END
       )
  )
  -- A valid hash chain over the events that REMAIN cannot prove that a
  -- trailing Event was never deleted. Every durable object and revision
  -- therefore requires its exact creation/revision Event, by project and
  -- object identity. These comparisons protect tail records too.
  OR EXISTS (
    SELECT 1 FROM projects p WHERE
      (SELECT COUNT(*) FROM events e WHERE e.project_id=p.id
         AND e.object_id=p.id AND e.event_kind='PROJECT_CREATED')<>1
  )
  OR EXISTS (
    SELECT 1 FROM goals g WHERE
      (SELECT COUNT(*) FROM events e WHERE e.project_id=g.project_id
         AND e.object_id=g.id AND e.event_kind='GOAL_DRAFT_REGISTERED')<>1
      OR (SELECT COUNT(*) FROM events e WHERE e.project_id=g.project_id
         AND e.object_id=g.id AND e.event_kind='GOAL_DRAFT_REVISED')
           <> g.revision-1
  )
  OR EXISTS (
    SELECT 1 FROM work_items w WHERE
      (SELECT COUNT(*) FROM events e WHERE e.project_id=w.project_id
         AND e.object_id=w.id AND e.event_kind='WORK_ITEM_DRAFT_CREATED')<>1
      OR (SELECT COUNT(*) FROM events e WHERE e.project_id=w.project_id
         AND e.object_id=w.id AND e.event_kind='WORK_ITEM_DRAFT_REVISED')
           <> w.revision-1
  )
  OR EXISTS (
    SELECT 1 FROM attempts a WHERE
      (SELECT COUNT(*) FROM events e WHERE e.project_id=a.project_id
         AND e.object_id=a.id AND e.event_kind='ATTEMPT_CREATED_NOT_DISPATCHED')<>1
  )
  OR EXISTS (
    SELECT 1 FROM decisions d WHERE
      (SELECT COUNT(*) FROM events e WHERE e.project_id=d.project_id
         AND e.object_id=d.id AND e.event_kind='DECISION_SOURCE_UNVERIFIED')<>1
  )
  OR EXISTS (
    SELECT 1 FROM grant_records g WHERE
      (SELECT COUNT(*) FROM events e WHERE e.project_id=g.project_id
         AND e.object_id=g.id AND e.event_kind='GRANT_REFERENCE_UNVERIFIED')<>1
  )
  OR EXISTS (
    SELECT 1 FROM evidence v WHERE
      (SELECT COUNT(*) FROM events e WHERE e.project_id=v.project_id
         AND e.object_id=v.id AND e.event_kind='EVIDENCE_UNVERIFIED')<>1
  )
  OR EXISTS (
    SELECT 1 FROM effect_intents i WHERE
      (SELECT COUNT(*) FROM events e WHERE e.project_id=i.project_id
         AND e.object_id=i.id AND e.event_kind='EFFECT_INTENT_RECORDED_NOT_SENT')<>1
  )
  -- Every accepted object is bound to exactly one replay key; a second key
  -- that points at the same object would make retries ambiguous.
  OR EXISTS (
    SELECT 1 FROM idempotency
    GROUP BY project_id,operation,object_id HAVING COUNT(*)<>1
  )
  -- Each accepted creation is recorded twice in the same transaction:
  -- an idempotency binding and an immutable audit event. If a binding is
  -- illegally deleted while its event survives, the Store must not quietly
  -- accept a replay as an unrelated new object.
  OR EXISTS (
    SELECT 1 FROM projects p WHERE
      (SELECT count(*) FROM idempotency i
       WHERE i.project_id=p.id AND i.operation='REGISTER_GOAL')
        <> (SELECT count(*) FROM events e
            WHERE e.project_id=p.id AND e.event_kind='GOAL_DRAFT_REGISTERED')
      OR (SELECT count(*) FROM idempotency i
          WHERE i.project_id=p.id AND i.operation='WORK_ITEM')
        <> (SELECT count(*) FROM events e
            WHERE e.project_id=p.id AND e.event_kind='WORK_ITEM_DRAFT_CREATED')
      OR (SELECT count(*) FROM idempotency i
          WHERE i.project_id=p.id AND i.operation='ATTEMPT')
        <> (SELECT count(*) FROM events e
            WHERE e.project_id=p.id AND e.event_kind='ATTEMPT_CREATED_NOT_DISPATCHED')
      OR (SELECT count(*) FROM idempotency i
          WHERE i.project_id=p.id AND i.operation='EFFECT_INTENT')
        <> (SELECT count(*) FROM events e
            WHERE e.project_id=p.id AND e.event_kind='EFFECT_INTENT_RECORDED_NOT_SENT')
      -- A recorded rejection is itself an engineering fact. Detect loss of
      -- rejected_proposals even if the deletion guard was bypassed then
      -- restored: the append-only event still witnesses the original reject.
      OR (SELECT count(*) FROM rejected_proposals r
          WHERE r.project_id=p.id)
        <> (SELECT count(*) FROM events e
            WHERE e.project_id=p.id AND e.event_kind='REJECTED_PROPOSAL')
  );
"#;

const SCHEMA_V5: &str = r#"
-- Range seek for stable project-scoped rejection history pagination.
-- Old rejection entries, their events, and replay receipts remain unchanged.
CREATE INDEX rejected_project_time_id
  ON rejected_proposals(project_id,created_at_ms,id);
"#;

const SCHEMA_V4: &str = r#"
-- Each persistent business object must have its own creation/revision Event.
-- The existing events_project_seq index helps project-ordered replay but
-- cannot efficiently serve this (project, object, kind) equality predicate.
CREATE INDEX events_project_object_kind ON events(project_id,object_id,event_kind);
"#;

const SCHEMA_V3: &str = r#"
ALTER TABLE decisions ADD COLUMN goal_revision INTEGER
  CHECK(goal_revision IS NULL OR goal_revision>=1);
ALTER TABLE grant_records ADD COLUMN goal_revision INTEGER
  CHECK(goal_revision IS NULL OR goal_revision>=1);
ALTER TABLE evidence ADD COLUMN goal_revision INTEGER
  CHECK(goal_revision IS NULL OR goal_revision>=1);
-- Existing records retain NULL: their original revision cannot be proved.
-- No record is promoted to the current revision by a schema migration.
"#;

const SCHEMA_V2: &str = r#"
CREATE TABLE work_item_revisions(
  work_item_id TEXT NOT NULL REFERENCES work_items(id),
  revision INTEGER NOT NULL CHECK(revision>=1),
  goal_revision INTEGER NOT NULL CHECK(goal_revision>=1),
  title TEXT NOT NULL,
  created_at_ms INTEGER NOT NULL,
  PRIMARY KEY(work_item_id,revision)
);
INSERT INTO work_item_revisions (work_item_id,revision,goal_revision,title,created_at_ms)
  SELECT id,revision,goal_revision,title,created_at_ms FROM work_items;
CREATE TRIGGER protect_work_item_revision_update BEFORE UPDATE ON work_item_revisions
  BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_work_item_revision_delete BEFORE DELETE ON work_item_revisions
  BEGIN SELECT RAISE(ABORT,'append-only'); END;
"#;

const SCHEMA_V1: &str = r#"
CREATE TABLE projects(
  id TEXT PRIMARY KEY, name TEXT NOT NULL, created_at_ms INTEGER NOT NULL
);
CREATE TABLE goals(
  id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id),
  revision INTEGER NOT NULL CHECK(revision>=1),title TEXT NOT NULL,
  source_ref TEXT NOT NULL,owner_ref TEXT NOT NULL,
  state TEXT NOT NULL CHECK(state='DRAFT'),created_at_ms INTEGER NOT NULL
);
CREATE TABLE goal_revisions(
  goal_id TEXT NOT NULL REFERENCES goals(id),revision INTEGER NOT NULL CHECK(revision>=1),
  title TEXT NOT NULL,source_ref TEXT NOT NULL,owner_ref TEXT NOT NULL,
  created_at_ms INTEGER NOT NULL,PRIMARY KEY(goal_id,revision)
);
CREATE TABLE work_items(
  id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),
  goal_id TEXT NOT NULL REFERENCES goals(id),goal_revision INTEGER NOT NULL,
  revision INTEGER NOT NULL CHECK(revision>=1),title TEXT NOT NULL,
  state TEXT NOT NULL CHECK(state='DRAFT'),created_at_ms INTEGER NOT NULL
);
CREATE TABLE attempts(
  id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),
  work_item_id TEXT NOT NULL REFERENCES work_items(id),work_item_revision INTEGER NOT NULL,
  predecessor_id TEXT REFERENCES attempts(id),
  state TEXT NOT NULL CHECK(state='CREATED_NOT_DISPATCHED'),created_at_ms INTEGER NOT NULL
);
CREATE TABLE decisions(
  id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),
  goal_id TEXT NOT NULL REFERENCES goals(id),kind TEXT NOT NULL,source_ref TEXT NOT NULL,
  verification_state TEXT NOT NULL CHECK(verification_state='UNVERIFIED'),
  created_at_ms INTEGER NOT NULL
);
CREATE TABLE grant_records(
  id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),
  goal_id TEXT NOT NULL REFERENCES goals(id),decision_id TEXT NOT NULL REFERENCES decisions(id),
  scope_digest TEXT NOT NULL,state TEXT NOT NULL CHECK(state='RECORDED_UNVERIFIED'),
  created_at_ms INTEGER NOT NULL
);
CREATE TABLE evidence(
  id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),
  goal_id TEXT NOT NULL REFERENCES goals(id),attempt_id TEXT REFERENCES attempts(id),
  source_kind TEXT NOT NULL,source_ref TEXT NOT NULL,claimed_digest TEXT NOT NULL,
  verification_state TEXT NOT NULL CHECK(verification_state='UNVERIFIED'),
  created_at_ms INTEGER NOT NULL
);
CREATE TABLE effect_intents(
  id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),
  goal_id TEXT NOT NULL REFERENCES goals(id),goal_revision INTEGER NOT NULL CHECK(goal_revision>=1),
  attempt_id TEXT NOT NULL REFERENCES attempts(id),
  idempotency_key TEXT NOT NULL,scope_digest TEXT NOT NULL,
  state TEXT NOT NULL CHECK(state='INTENT_RECORDED'),
  created_at_ms INTEGER NOT NULL
);
CREATE TABLE idempotency(
  project_id TEXT NOT NULL REFERENCES projects(id),operation TEXT NOT NULL,
  key TEXT NOT NULL,fingerprint TEXT NOT NULL,object_id TEXT NOT NULL,
  PRIMARY KEY(project_id,operation,key)
);
CREATE TRIGGER protect_idempotency_update BEFORE UPDATE ON idempotency BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_idempotency_delete BEFORE DELETE ON idempotency BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TABLE events(
  seq INTEGER PRIMARY KEY AUTOINCREMENT,id TEXT NOT NULL UNIQUE,
  project_id TEXT NOT NULL REFERENCES projects(id),
  object_kind TEXT NOT NULL,object_id TEXT NOT NULL,event_kind TEXT NOT NULL,
  payload_json TEXT NOT NULL,previous_digest TEXT NOT NULL,
  digest TEXT NOT NULL,created_at_ms INTEGER NOT NULL
);
CREATE INDEX events_project_seq ON events(project_id,seq);
CREATE TABLE rejected_proposals(
  id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),
  object_kind TEXT NOT NULL,object_id TEXT NOT NULL,
  reason TEXT NOT NULL,payload_json TEXT NOT NULL,created_at_ms INTEGER NOT NULL
);
CREATE TRIGGER protect_goal_revision_update BEFORE UPDATE ON goal_revisions BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_goal_revision_delete BEFORE DELETE ON goal_revisions BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_attempt_update BEFORE UPDATE ON attempts BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_attempt_delete BEFORE DELETE ON attempts BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_decision_update BEFORE UPDATE ON decisions BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_decision_delete BEFORE DELETE ON decisions BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_grant_update BEFORE UPDATE ON grant_records BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_grant_delete BEFORE DELETE ON grant_records BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_evidence_update BEFORE UPDATE ON evidence BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_evidence_delete BEFORE DELETE ON evidence BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_intent_update BEFORE UPDATE ON effect_intents BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_intent_delete BEFORE DELETE ON effect_intents BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_event_update BEFORE UPDATE ON events BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_event_delete BEFORE DELETE ON events BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_rejection_update BEFORE UPDATE ON rejected_proposals BEGIN SELECT RAISE(ABORT,'append-only'); END;
CREATE TRIGGER protect_rejection_delete BEFORE DELETE ON rejected_proposals BEGIN SELECT RAISE(ABORT,'append-only'); END;
"#;
