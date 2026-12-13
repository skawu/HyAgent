use std::path::PathBuf;
use std::sync::{Arc, Barrier};
use std::thread;

use hyagent_wk03::{AttemptId, Error, Goal, ProjectId, Store};
use rusqlite::{params, Connection};
use tempfile::TempDir;

fn setup() -> (TempDir, PathBuf, Store, ProjectId, Goal) {
    let temp = tempfile::tempdir().unwrap();
    let path = temp.path().join("hyagent.sqlite");
    let mut store = Store::initialize(&path).unwrap();
    let project = store.create_project("engineering").unwrap();
    let goal = store
        .register_goal(
            project.id,
            "stable goal",
            "source:human-1",
            "owner:team",
            "goal-create-1",
        )
        .unwrap();
    (temp, path, store, project.id, goal)
}

#[test]
fn t01_identical_names_never_share_goal_identity_or_decisions() {
    let (_temp, _path, mut store, project, first) = setup();
    let same_request = store
        .register_goal(
            project,
            "stable goal",
            "source:human-1",
            "owner:team",
            "goal-create-1",
        )
        .unwrap();
    assert_eq!(same_request.id, first.id);

    let second = store
        .register_goal(
            project,
            "stable goal",
            "source:human-1",
            "owner:team",
            "goal-create-2",
        )
        .unwrap();
    assert_ne!(first.id, second.id);
    assert_eq!(second.state, "DRAFT");
    let decision = store
        .record_decision_source(project, first.id, "PROPOSED_APPROVAL", "human:original")
        .unwrap();
    assert!(store
        .record_grant_reference(project, second.id, decision, "scope-a")
        .is_err());
    assert_eq!(store.goal(project, first.id).unwrap().state, "DRAFT");
    assert_eq!(store.goal(project, second.id).unwrap().state, "DRAFT");
}

#[test]
fn t02_retries_are_independent_attempts_and_predecessor_is_scoped() {
    let (_temp, _path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, goal.revision, "coding", "work-key-1")
        .unwrap();
    let first = store
        .create_attempt(project, work.id, None, "attempt-key-1")
        .unwrap();
    let retry = store
        .create_attempt(project, work.id, Some(first.id), "attempt-key-2")
        .unwrap();
    assert_ne!(first.id, retry.id);
    assert_eq!(retry.predecessor, Some(first.id));
    assert_eq!(
        store.attempt(project, first.id).unwrap().state,
        "CREATED_NOT_DISPATCHED"
    );

    let other = store
        .create_work_item(project, goal.id, goal.revision, "testing", "work-key-2")
        .unwrap();
    assert!(matches!(
        store.create_attempt(project, other.id, Some(first.id), "attempt-key-3"),
        Err(Error::ScopeMismatch)
    ));
    assert_ne!(first.id, AttemptId::new());
}

#[test]
fn t03_cas_revision_race_has_one_winner_and_a_durable_rejection() {
    let (_temp, path, store, project, goal) = setup();
    drop(store);
    let barrier = Arc::new(Barrier::new(3));
    let handles: Vec<_> = (0..2)
        .map(|n| {
            let p = path.clone();
            let b = barrier.clone();
            thread::spawn(move || {
                let mut db = Store::open(&p).unwrap();
                b.wait();
                db.revise_goal_draft(
                    project,
                    goal.id,
                    1,
                    &format!("competing revision {}", n),
                    "source:edited",
                )
            })
        })
        .collect();
    barrier.wait();
    let outcomes: Vec<_> = handles.into_iter().map(|h| h.join().unwrap()).collect();
    assert_eq!(outcomes.iter().filter(|r| r.is_ok()).count(), 1);
    assert_eq!(
        outcomes
            .iter()
            .filter(|r| matches!(r, Err(Error::RevisionConflict { .. })))
            .count(),
        1
    );
    let db = Store::open(&path).unwrap();
    assert_eq!(db.goal(project, goal.id).unwrap().revision, 2);
    assert_eq!(db.rejection_count(project).unwrap(), 1);
    db.verify_event_chain(project).unwrap();
}

#[test]
fn t04_audit_and_history_are_append_only_not_overwritten() {
    let (_temp, path, mut store, project, goal) = setup();
    store
        .revise_goal_draft(project, goal.id, 1, "new goal draft", "source:edit")
        .unwrap();
    let events = store.events(project).unwrap();
    assert!(events.len() >= 3);
    assert_eq!(store.verify_event_chain(project).unwrap(), events.len());

    let conn = Connection::open(path).unwrap();
    assert!(conn
        .execute(
            "UPDATE events SET payload_json='forged' WHERE project_id=?1",
            params![project.to_string()]
        )
        .is_err());
    assert!(conn
        .execute(
            "DELETE FROM goal_revisions WHERE goal_id=?1 AND revision=1",
            params![goal.id.to_string()]
        )
        .is_err());
    assert_eq!(store.verify_event_chain(project).unwrap(), events.len());
}

#[test]
fn t06_intent_is_durable_but_is_never_a_dispatched_effect() {
    let (_temp, _path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "bounded action", "work-key-3")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "attempt-key-4")
        .unwrap();
    let intent = store
        .record_effect_intent(
            project,
            goal.id,
            attempt.id,
            "intent-key-1",
            "sha256:exact-effects",
        )
        .unwrap();
    assert_eq!(intent.state, "INTENT_RECORDED");
    assert_eq!(
        store.effect_intent(project, intent.id).unwrap().state,
        "INTENT_RECORDED"
    );
    assert_eq!(
        store.attempt(project, attempt.id).unwrap().state,
        "CREATED_NOT_DISPATCHED"
    );
}

#[test]
fn t07_idempotent_replay_does_not_duplicate_records_or_accept_changed_payload() {
    let (_temp, _path, mut store, project, goal) = setup();
    let initial = store
        .register_goal(
            project,
            "stable goal",
            "source:human-1",
            "owner:team",
            "goal-create-1",
        )
        .unwrap();
    assert_eq!(initial.id, goal.id);
    assert!(matches!(
        store.register_goal(
            project,
            "different goal",
            "source:human-1",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));

    let work = store
        .create_work_item(project, goal.id, 1, "work", "work-key-4")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "attempt-key-5")
        .unwrap();
    let a = store
        .record_effect_intent(project, goal.id, attempt.id, "same-key", "sha256:A")
        .unwrap();
    let b = store
        .record_effect_intent(project, goal.id, attempt.id, "same-key", "sha256:A")
        .unwrap();
    assert_eq!(a.id, b.id);
    assert!(matches!(
        store.record_effect_intent(project, goal.id, attempt.id, "same-key", "sha256:B"),
        Err(Error::IdempotencyConflict)
    ));
    assert_eq!(store.rejection_count(project).unwrap(), 2);
    assert!(
        store
            .events(project)
            .unwrap()
            .iter()
            .filter(|e| e.event_kind == "REJECTED_PROPOSAL")
            .count()
            == 2
    );
    store.verify_event_chain(project).unwrap();
}

#[test]
fn t08_recorded_evidence_and_decisions_remain_unverified() {
    let (_temp, path, mut store, project, goal) = setup();
    let d = store
        .record_decision_source(
            project,
            goal.id,
            "HUMAN_APPROVAL_SOURCE",
            "source:unverified-human-claim",
        )
        .unwrap();
    let grant = store
        .record_grant_reference(project, goal.id, d, "sha256:scope")
        .unwrap();
    let evidence = store
        .record_evidence(
            project,
            goal.id,
            None,
            "AGENT_STATEMENT",
            "agent:result",
            "sha256:claimed",
        )
        .unwrap();
    assert_ne!(d.to_string(), grant.to_string());
    assert!(!evidence.to_string().is_empty());
    let conn = Connection::open(path).unwrap();
    let d_state: String = conn
        .query_row(
            "SELECT verification_state FROM decisions WHERE id=?1",
            params![d.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    let g_state: String = conn
        .query_row(
            "SELECT state FROM grant_records WHERE id=?1",
            params![grant.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    let e_state: String = conn
        .query_row(
            "SELECT verification_state FROM evidence WHERE id=?1",
            params![evidence.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(d_state, "UNVERIFIED");
    assert_eq!(g_state, "RECORDED_UNVERIFIED");
    assert_eq!(e_state, "UNVERIFIED");
}

#[test]
fn t09_backup_is_a_consistent_restorable_point_in_time() {
    let (temp, _path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "work", "work-key-5")
        .unwrap();
    store
        .create_attempt(project, work.id, None, "attempt-key-6")
        .unwrap();
    let event_count_before = store.verify_event_chain(project).unwrap();
    let backup = temp.path().join("backup.sqlite");
    store.backup_into(&backup).unwrap();
    let original_backup = std::fs::read(&backup).unwrap();
    assert!(store.backup_into(&backup).is_err());
    assert_eq!(std::fs::read(&backup).unwrap(), original_backup);
    assert!(!std::fs::read_dir(temp.path())
        .unwrap()
        .filter_map(|e| e.ok())
        .any(|e| e
            .file_name()
            .to_string_lossy()
            .contains(".hyagent-wk03-backup-")));
    let restored = Store::open(backup).unwrap();
    assert_eq!(restored.goal(project, goal.id).unwrap(), goal);
    assert_eq!(restored.work_item(project, work.id).unwrap(), work);
    assert_eq!(
        restored.verify_event_chain(project).unwrap(),
        event_count_before
    );
}

#[test]
fn t10_schema_migration_is_reentrant_and_refuses_future_version() {
    let (_temp, path, store, project, goal) = setup();
    let count = store.verify_event_chain(project).unwrap();
    drop(store);
    let reopened = Store::open(&path).unwrap();
    assert_eq!(reopened.goal(project, goal.id).unwrap(), goal);
    assert_eq!(reopened.verify_event_chain(project).unwrap(), count);
    drop(reopened);

    let conn = Connection::open(&path).unwrap();
    conn.execute_batch("PRAGMA user_version = 999;").unwrap();
    drop(conn);
    assert!(matches!(Store::open(&path), Err(Error::NewerSchema(999))));
}

#[test]
fn t11_project_scope_cannot_be_bypassed_using_foreign_goal_identity() {
    let (_temp, _path, mut store, first_project, goal) = setup();
    let second_project = store.create_project("unrelated").unwrap();
    assert!(matches!(
        store.create_work_item(
            second_project.id,
            goal.id,
            goal.revision,
            "wrong",
            "work-key-6"
        ),
        Err(Error::ScopeMismatch)
    ));
    let work = store
        .create_work_item(first_project, goal.id, goal.revision, "right", "work-key-7")
        .unwrap();
    assert!(matches!(
        store.create_attempt(second_project.id, work.id, None, "attempt-key-7"),
        Err(Error::ScopeMismatch)
    ));
    let evidence = store
        .record_evidence(
            first_project,
            goal.id,
            None,
            "PLATFORM_READBACK",
            "github:sha",
            "sha256:readback",
        )
        .unwrap();
    assert!(!evidence.to_string().is_empty());
    assert!(matches!(
        store.record_evidence(
            second_project.id,
            goal.id,
            None,
            "AGENT_STATEMENT",
            "agent:assertion",
            "sha256:claim"
        ),
        Err(Error::ScopeMismatch)
    ));
}

#[test]
fn t12_unverified_scope_never_creates_permission_to_dispatch() {
    let (_temp, path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, goal.revision, "test", "work-key-8")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "attempt-key-8")
        .unwrap();
    store
        .record_decision_source(project, goal.id, "OWNER_NOTE", "source:note")
        .unwrap();
    store
        .record_effect_intent(project, goal.id, attempt.id, "key", "sha256:scope")
        .unwrap();
    let conn = Connection::open(path).unwrap();
    let attempted_state: String = conn
        .query_row(
            "SELECT state FROM attempts WHERE id=?1",
            params![attempt.id.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    let effect_state: String = conn
        .query_row(
            "SELECT state FROM effect_intents WHERE attempt_id=?1",
            params![attempt.id.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(attempted_state, "CREATED_NOT_DISPATCHED");
    assert_eq!(effect_state, "INTENT_RECORDED");
    // This crate has no SDK/executor/network API. Only the WK-04/06/08 follow-ons may
    // authorize and transmit an action, after separate Human approval.
}

#[test]
fn goal_revision_conflict_does_not_advance_work_or_discard_rejected_proposal() {
    let (_temp, _path, mut store, project, goal) = setup();
    store
        .revise_goal_draft(project, goal.id, 1, "updated", "source:2")
        .unwrap();
    assert!(matches!(
        store.create_work_item(project, goal.id, 1, "stale work", "work-key-9"),
        Err(Error::RevisionConflict {
            expected: 1,
            current: 2
        })
    ));
    assert_eq!(store.rejection_count(project).unwrap(), 1);
    assert_eq!(store.goal(project, goal.id).unwrap().revision, 2);
    assert!(store
        .events(project)
        .unwrap()
        .iter()
        .any(|e| e.event_kind == "REJECTED_PROPOSAL"));
}

#[test]
fn t13_stale_work_item_cannot_create_a_new_attempt_or_effect_intent() {
    let (_temp, _path, mut store, project, goal) = setup();
    let item = store
        .create_work_item(project, goal.id, goal.revision, "bounded", "work-key-10")
        .unwrap();
    let previous = store
        .create_attempt(project, item.id, None, "attempt-key-9")
        .unwrap();

    store
        .revise_goal_draft(
            project,
            goal.id,
            1,
            "changed goal draft",
            "source:new-revision",
        )
        .unwrap();
    assert!(matches!(
        store.create_attempt(project, item.id, Some(previous.id), "attempt-key-10"),
        Err(Error::RevisionConflict {
            expected: 1,
            current: 2
        })
    ));
    assert!(matches!(
        store.record_effect_intent(
            project,
            goal.id,
            previous.id,
            "stale-effect",
            "sha256:stale-scope"
        ),
        Err(Error::RevisionConflict {
            expected: 1,
            current: 2
        })
    ));
    assert_eq!(store.rejection_count(project).unwrap(), 2);
    assert_eq!(
        store.attempt(project, previous.id).unwrap().state,
        "CREATED_NOT_DISPATCHED"
    );
    assert_eq!(
        store.verify_event_chain(project).unwrap(),
        store.events(project).unwrap().len()
    );
}

#[test]
fn t14_intent_captures_the_exact_goal_revision_and_is_not_acknowledgment() {
    let (_temp, _path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "operation", "work-key-11")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "attempt-key-11")
        .unwrap();
    let intent = store
        .record_effect_intent(
            project,
            goal.id,
            attempt.id,
            "intent",
            "sha256:the-precise-effect-scope",
        )
        .unwrap();
    assert_eq!(intent.goal_revision, 1);
    let readback = store.effect_intent(project, intent.id).unwrap();
    assert_eq!(readback.goal_revision, goal.revision);
    assert_eq!(readback.state, "INTENT_RECORDED");
    assert!(store
        .events(project)
        .unwrap()
        .iter()
        .any(|e| e.event_kind == "EFFECT_INTENT_RECORDED_NOT_SENT"));
}

#[test]
fn t15_work_item_and_attempt_replay_are_idempotent_and_conflicts_audited() {
    let (_temp, _path, mut store, project, goal) = setup();
    let work_a = store
        .create_work_item(project, goal.id, 1, "bounded work", "wk-once")
        .unwrap();
    let work_b = store
        .create_work_item(project, goal.id, 1, "bounded work", "wk-once")
        .unwrap();
    assert_eq!(work_a.id, work_b.id);
    assert!(matches!(
        store.create_work_item(project, goal.id, 1, "changed work", "wk-once"),
        Err(Error::IdempotencyConflict)
    ));
    let first = store
        .create_attempt(project, work_a.id, None, "attempt-once")
        .unwrap();
    let first_replayed = store
        .create_attempt(project, work_a.id, None, "attempt-once")
        .unwrap();
    assert_eq!(first.id, first_replayed.id);
    let retry = store
        .create_attempt(project, work_a.id, Some(first.id), "retry-once")
        .unwrap();
    assert_ne!(retry.id, first.id);
    assert!(matches!(
        store.create_attempt(project, work_a.id, Some(first.id), "attempt-once"),
        Err(Error::IdempotencyConflict)
    ));
    assert_eq!(store.rejection_count(project).unwrap(), 2);
    assert_eq!(
        store.verify_event_chain(project).unwrap(),
        store.events(project).unwrap().len()
    );
}

#[test]
fn t16_foreign_project_read_is_not_a_public_identity_oracle() {
    let (_temp, _path, mut store, project, goal) = setup();
    let stranger = store.create_project("stranger").unwrap();
    let work = store
        .create_work_item(project, goal.id, 1, "work with private scope", "scope-work")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "scope-attempt")
        .unwrap();
    let intent = store
        .record_effect_intent(project, goal.id, attempt.id, "scope-intent", "sha256:scope")
        .unwrap();

    // All public getters require a ProjectId and query with BOTH keys,
    // so a foreign caller cannot distinguish a guessed ID from nonexistent.
    assert!(matches!(
        store.goal(stranger.id, goal.id),
        Err(Error::NotFound("Goal"))
    ));
    assert!(matches!(
        store.work_item(stranger.id, work.id),
        Err(Error::NotFound("WorkItem"))
    ));
    assert!(matches!(
        store.attempt(stranger.id, attempt.id),
        Err(Error::NotFound("Attempt"))
    ));
    assert!(matches!(
        store.effect_intent(stranger.id, intent.id),
        Err(Error::NotFound("EffectIntent"))
    ));

    assert_eq!(store.goal(project, goal.id).unwrap().id, goal.id);
    assert_eq!(store.work_item(project, work.id).unwrap().id, work.id);
    assert_eq!(store.attempt(project, attempt.id).unwrap().id, attempt.id);
    assert_eq!(
        store.effect_intent(project, intent.id).unwrap().id,
        intent.id
    );
}

#[test]
fn t17_reopen_and_backup_refuse_a_rewritten_event_even_when_trigger_is_reinstalled() {
    let (temp, path, store, _project, _goal) = setup();
    drop(store);
    let conn = Connection::open(&path).unwrap();
    conn.execute_batch(
        "DROP TRIGGER protect_event_update;
         UPDATE events SET payload_json='forged-history'
           WHERE event_kind='GOAL_DRAFT_REGISTERED';
         CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
           BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(conn);

    assert!(matches!(Store::open(&path), Err(Error::AuditMismatch(_))));
    // A corrupt source cannot export a trusted archive via the WK-03 API.
    // The API refuses to open it, so it cannot obtain a Store to back up.
    assert!(!temp.path().join("trusted-backup.sqlite").exists());
}

#[test]
fn t18_missing_immutable_record_trigger_is_a_hard_open_failure() {
    let (_temp, path, store, _project, _goal) = setup();
    drop(store);
    let conn = Connection::open(&path).unwrap();
    conn.execute_batch("DROP TRIGGER protect_evidence_delete;")
        .unwrap();
    drop(conn);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "append-only trigger set incomplete"
        ))
    ));
}

#[test]
fn t53_same_name_noop_append_only_guard_is_rejected_on_recovery() {
    let (_temp, path, store, _project, _goal) = setup();
    drop(store);
    let conn = Connection::open(&path).unwrap();
    // The historical trigger count is still 20; the UPDATE fence is now inert.
    conn.execute_batch(
        "DROP TRIGGER protect_event_update;
         CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
           BEGIN SELECT 1; END;",
    )
    .unwrap();
    let count: i64 = conn
        .query_row(
            "SELECT COUNT(*) FROM sqlite_master WHERE type='trigger' AND name LIKE 'protect_%'",
            [],
            |row| row.get(0),
        )
        .unwrap();
    assert_eq!(count, 20);
    drop(conn);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "append-only trigger definition mismatch"
        ))
    ));
}

#[test]
fn t54_unrelated_replacement_cannot_mask_a_missing_append_only_guard() {
    let (_temp, path, store, _project, _goal) = setup();
    drop(store);
    let conn = Connection::open(&path).unwrap();
    // The count remains 20, but the expected event UPDATE trigger is absent.
    conn.execute_batch(
        "DROP TRIGGER protect_event_update;
         CREATE TRIGGER protect_fake_event_update BEFORE UPDATE ON events
           BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    let count: i64 = conn
        .query_row(
            "SELECT COUNT(*) FROM sqlite_master WHERE type='trigger' AND name LIKE 'protect_%'",
            [],
            |row| row.get(0),
        )
        .unwrap();
    assert_eq!(count, 20);
    drop(conn);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "append-only trigger definition mismatch"
        ))
    ));
}

#[test]
fn t55_v4_missing_lookup_index_fails_recovery_instead_of_degrading_silently() {
    let (_temp, path, store, _project, _goal) = setup();
    drop(store);
    let conn = Connection::open(&path).unwrap();
    conn.execute_batch("DROP INDEX events_project_object_kind;")
        .unwrap();
    drop(conn);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "V4 audit lookup index missing or modified"
        ))
    ));
}

#[test]
fn t56_v4_same_named_wrong_column_order_index_fails_recovery() {
    let (_temp, path, store, _project, _goal) = setup();
    drop(store);
    let conn = Connection::open(&path).unwrap();
    conn.execute_batch(
        "DROP INDEX events_project_object_kind;
         CREATE INDEX events_project_object_kind
           ON events(project_id,event_kind,object_id);",
    )
    .unwrap();
    drop(conn);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "V4 audit lookup index missing or modified"
        ))
    ));
}

#[test]
fn t57_physical_index_mismatch_is_rejected_even_when_quick_check_says_ok() {
    let (temp, path, mut store, _project, _goal) = setup();
    for n in 0..32 {
        store
            .create_project(&format!("t57-different-project-{n:03}"))
            .unwrap();
    }

    // This test intentionally corrupts a disposable SQLite fixture. Two
    // secondary indexes with different key contents exchange their rootpages.
    // quick_check does not compare index entries against their source table.
    // The business rows, audit events and required V4 index remain unchanged.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "CREATE INDEX t57_project_name ON projects(name);
         CREATE INDEX t57_project_id ON projects(id);",
    )
    .unwrap();
    let first: i64 = raw
        .query_row(
            "SELECT rootpage FROM sqlite_schema WHERE name='t57_project_name'",
            [],
            |r| r.get(0),
        )
        .unwrap();
    let second: i64 = raw
        .query_row(
            "SELECT rootpage FROM sqlite_schema WHERE name='t57_project_id'",
            [],
            |r| r.get(0),
        )
        .unwrap();
    assert_ne!(first, second);
    let version: i64 = raw
        .query_row("PRAGMA schema_version", [], |r| r.get(0))
        .unwrap();
    raw.execute_batch("PRAGMA writable_schema=ON;").unwrap();
    raw.execute(
        "UPDATE sqlite_schema SET rootpage=?1 WHERE name='t57_project_name'",
        params![second],
    )
    .unwrap();
    raw.execute(
        "UPDATE sqlite_schema SET rootpage=?1 WHERE name='t57_project_id'",
        params![first],
    )
    .unwrap();
    raw.execute_batch("PRAGMA writable_schema=OFF;").unwrap();
    raw.execute_batch(&format!("PRAGMA schema_version = {};", version + 1))
        .unwrap();
    drop(raw);

    let raw = Connection::open(&path).unwrap();
    let quick: String = raw
        .query_row("PRAGMA quick_check", [], |r| r.get(0))
        .unwrap();
    let full: String = raw
        .query_row("PRAGMA integrity_check", [], |r| r.get(0))
        .unwrap();
    assert_eq!(
        quick, "ok",
        "fixture must demonstrate quick_check blind spot"
    );
    assert_ne!(full, "ok", "fixture must have a real index/table mismatch");
    drop(raw);
    // Already-open stores must refuse to publish a backup of newly detected
    // physical corruption, not merely reject subsequent open/recovery calls.
    let backup = temp.path().join("t57-rejected-physical-backup.sqlite");
    assert!(matches!(
        store.backup_into(&backup),
        Err(Error::IntegrityFailure("SQLite integrity_check failed"))
    ));
    assert!(!backup.exists());
    drop(store);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure("SQLite integrity_check failed"))
    ));
}

#[test]
fn t58_failed_creation_event_rolls_back_object_revision_and_replay_receipt() {
    let (_temp, path, mut store, project, _goal) = setup();
    let prior_events = store.events(project).unwrap();
    let raw = Connection::open(&path).unwrap();
    let prior_objects: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM goals WHERE project_id=?1",
            params![project.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER t58_fail_event BEFORE INSERT ON events
         WHEN NEW.event_kind='GOAL_DRAFT_REGISTERED'
         BEGIN SELECT RAISE(ABORT,'injected creation event failure'); END;",
    )
    .unwrap();

    // register_goal writes the object, its immutable first revision and replay
    // receipt BEFORE appending the event. The final write must be atomic too.
    assert!(matches!(
        store.register_goal(
            project,
            "never half-publish",
            "source:failure-injection",
            "owner:failure-injection",
            "t58-original-key"
        ),
        Err(Error::Sql(_))
    ));
    raw.execute_batch("DROP TRIGGER t58_fail_event;").unwrap();
    let goal_count: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM goals WHERE project_id=?1",
            params![project.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    let receipts: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM idempotency
         WHERE project_id=?1 AND operation='REGISTER_GOAL' AND key='t58-original-key'",
            params![project.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(goal_count, prior_objects);
    assert_eq!(receipts, 0);
    assert_eq!(store.events(project).unwrap(), prior_events);
    drop(raw);

    // A failed transaction is not an accepted replay. Reopening and retrying
    // the same operation must work without reconstructing fictitious history.
    let restored = Store::open(&path).unwrap();
    restored.verify_integrity().unwrap();
    drop(restored);
    let created = store
        .register_goal(
            project,
            "never half-publish",
            "source:failure-injection",
            "owner:failure-injection",
            "t58-original-key",
        )
        .unwrap();
    assert_eq!(created.state, "DRAFT");
    assert_eq!(store.goal_history(project, created.id).unwrap().len(), 1);
}

#[test]
fn t59_failed_revision_event_rolls_back_current_draft_and_history() {
    let (_temp, path, mut store, project, goal) = setup();
    let before = store.goal_history(project, goal.id).unwrap();
    let prior_events = store.events(project).unwrap();
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "CREATE TRIGGER t59_fail_event BEFORE INSERT ON events
         WHEN NEW.event_kind='GOAL_DRAFT_REVISED'
         BEGIN SELECT RAISE(ABORT,'injected revision event failure'); END;",
    )
    .unwrap();

    assert!(matches!(
        store.revise_goal_draft(
            project,
            goal.id,
            1,
            "would-be-revision",
            "source:uncommitted"
        ),
        Err(Error::Sql(_))
    ));
    raw.execute_batch("DROP TRIGGER t59_fail_event;").unwrap();
    assert_eq!(store.goal(project, goal.id).unwrap(), goal);
    assert_eq!(store.goal_history(project, goal.id).unwrap(), before);
    assert_eq!(store.events(project).unwrap(), prior_events);
    drop(raw);

    let restored = Store::open(&path).unwrap();
    restored.verify_integrity().unwrap();
    drop(restored);
    let revised = store
        .revise_goal_draft(
            project,
            goal.id,
            1,
            "committed-after-recovery",
            "source:retry",
        )
        .unwrap();
    assert_eq!(revised.revision, 2);
    assert_eq!(store.goal_history(project, goal.id).unwrap().len(), 2);
}

#[test]
fn t60_unversioned_mutating_trigger_blocks_recovery_and_backup() {
    let (temp, path, store, project, _goal) = setup();
    let raw = Connection::open(&path).unwrap();
    // A rogue trigger would rewrite an authority object's current display
    // fields without a corresponding WK-03 audit event during a later write.
    // The valid 20 guards still exist; counting only protect_* is insufficient.
    raw.execute_batch(
        "CREATE TRIGGER t60_unversioned_project_rewrite AFTER INSERT ON goals
         BEGIN UPDATE projects SET name='unaudited rewrite'
           WHERE id=NEW.project_id; END;",
    )
    .unwrap();
    let guard_count: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM sqlite_master
         WHERE type='trigger' AND name LIKE 'protect_%'",
            [],
            |row| row.get(0),
        )
        .unwrap();
    let total_count: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM sqlite_master WHERE type='trigger'",
            [],
            |row| row.get(0),
        )
        .unwrap();
    assert_eq!((guard_count, total_count), (20, 21));
    drop(raw);

    let backup = temp.path().join("t60-untrusted-backup.sqlite");
    assert!(matches!(
        store.backup_into(&backup),
        Err(Error::IntegrityFailure(
            "unexpected SQLite trigger outside versioned schema"
        ))
    ));
    assert!(!backup.exists());
    drop(store);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "unexpected SQLite trigger outside versioned schema"
        ))
    ));

    // The test only models a corrupted disposable file, never issues an
    // execution approval or writes an external project/system authority.
    assert!(!project.to_string().is_empty());
}

#[test]
fn t61_rejected_proposal_details_survive_reopen_without_promoting_them() {
    let (_temp, path, mut store, project, goal) = setup();
    assert!(matches!(
        store.register_goal(
            project,
            "changed-key-request",
            "source:original",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));
    store
        .revise_goal_draft(project, goal.id, 1, "legitimate-update", "source:new")
        .unwrap();
    assert!(matches!(
        store.revise_goal_draft(project, goal.id, 1, "stale-proposal", "source:rejected"),
        Err(Error::RevisionConflict { .. })
    ));
    assert_eq!(store.rejection_count(project).unwrap(), 2);
    drop(store);

    let reopened = Store::open(&path).unwrap();
    let rejections = reopened.rejected_proposals(project, None, 10).unwrap();
    assert_eq!(rejections.len(), 2);
    assert!(rejections.iter().all(|r| r.project_id == project));
    let idem = rejections
        .iter()
        .find(|r| r.reason == "IDEMPOTENCY_KEY_REUSE")
        .unwrap();
    assert_eq!(idem.object_kind, "Goal");
    assert!(idem.payload_json.contains("changed-key-request"));
    let stale = rejections
        .iter()
        .find(|r| r.reason == "STALE_REVISION")
        .unwrap();
    assert_eq!(stale.object_id, goal.id.to_string());
    assert!(stale.payload_json.contains("stale-proposal"));
    assert!(stale.payload_json.contains("current_revision"));
    assert!(reopened
        .rejected_proposals(project, None, 10)
        .unwrap()
        .iter()
        .all(|r| r.reason != "APPROVED"));
    reopened.verify_integrity().unwrap();
}

#[test]
fn t62_rejection_readback_pages_are_stable_and_project_isolated() {
    use std::collections::BTreeSet;
    let (_temp, path, mut store, project, _goal) = setup();
    for n in 0..9 {
        assert!(matches!(
            store.register_goal(
                project,
                &format!("different-{n}"),
                "source:human-1",
                "owner:team",
                "goal-create-1"
            ),
            Err(Error::IdempotencyConflict)
        ));
    }
    let foreign = store.create_project("foreign-project").unwrap();
    assert_eq!(store.rejection_count(project).unwrap(), 9);
    drop(store);

    let reopened = Store::open(&path).unwrap();
    let mut visited = BTreeSet::new();
    let mut cursor = None;
    loop {
        let page = reopened.rejected_proposals(project, cursor, 2).unwrap();
        if page.is_empty() {
            break;
        }
        for record in &page {
            assert_eq!(record.project_id, project);
            assert!(
                visited.insert(record.id),
                "duplicate rejection across pages"
            );
        }
        cursor = page.last().map(|r| r.id);
    }
    assert_eq!(visited.len(), 9);
    assert!(reopened
        .rejected_proposals(foreign.id, None, 2)
        .unwrap()
        .is_empty());
    assert!(matches!(
        reopened.rejected_proposals(foreign.id, cursor, 2),
        Err(Error::NotFound("RejectedProposal cursor"))
    ));
    assert!(matches!(
        reopened.rejected_proposals(project, None, 0),
        Err(Error::InvalidInput(_))
    ));
    assert!(matches!(
        reopened.rejected_proposals(project, None, 501),
        Err(Error::InvalidInput(_))
    ));
    reopened.verify_integrity().unwrap();
}

#[test]
fn t63_v4_to_v5_migrates_rejection_index_without_changing_history() {
    let (_temp, path, mut store, project, goal) = setup();
    assert!(matches!(
        store.register_goal(
            project,
            "t63-conflict",
            "source:human-1",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));
    let before_events = store.events(project).unwrap();
    let before_rejections = store.rejected_proposals(project, None, 10).unwrap();
    let before_goal = store.goal(project, goal.id).unwrap();
    drop(store);

    // Remove only the V5 index and adjust the schema version to obtain a
    // faithful prior V4 database without rewriting any engineering facts.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "BEGIN IMMEDIATE;
         DROP INDEX rejected_project_time_id;
         PRAGMA user_version = 4;
         COMMIT;",
    )
    .unwrap();
    drop(raw);
    let restored = Store::open(&path).unwrap();
    assert_eq!(restored.events(project).unwrap(), before_events);
    assert_eq!(
        restored.rejected_proposals(project, None, 10).unwrap(),
        before_rejections
    );
    assert_eq!(restored.goal(project, goal.id).unwrap(), before_goal);
    restored.verify_integrity().unwrap();
    drop(restored);

    let raw = Connection::open(&path).unwrap();
    let version: i64 = raw
        .query_row("PRAGMA user_version", [], |r| r.get(0))
        .unwrap();
    assert_eq!(version, 5);
    let columns: Vec<String> = {
        let mut stmt = raw
            .prepare("PRAGMA index_info(rejected_project_time_id)")
            .unwrap();
        let columns = stmt
            .query_map([], |r| r.get::<_, String>(2))
            .unwrap()
            .collect::<rusqlite::Result<Vec<_>>>()
            .unwrap();
        columns
    };
    assert_eq!(
        columns,
        vec![
            "project_id".to_string(),
            "created_at_ms".to_string(),
            "id".to_string(),
        ]
    );
}

#[test]
fn t64_v5_missing_rejection_index_rejects_recovery_and_backup() {
    let (temp, path, store, _project, _goal) = setup();
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP INDEX rejected_project_time_id;")
        .unwrap();
    drop(raw);
    let backup = temp.path().join("untrusted-rejection-backup.sqlite");
    assert!(matches!(
        store.backup_into(&backup),
        Err(Error::IntegrityFailure(
            "V5 rejection lookup index missing or modified"
        ))
    ));
    assert!(!backup.exists());
    drop(store);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "V5 rejection lookup index missing or modified"
        ))
    ));
}

#[test]
fn t65_v5_reordered_rejection_index_does_not_masquerade_as_valid() {
    let (_temp, path, store, _project, _goal) = setup();
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "DROP INDEX rejected_project_time_id;
         CREATE INDEX rejected_project_time_id
           ON rejected_proposals(project_id,id,created_at_ms);",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "V5 rejection lookup index missing or modified"
        ))
    ));
}

#[test]
fn t66_failed_v4_to_v5_migration_preserves_original_version() {
    let (_temp, path, store, project, _goal) = setup();
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "BEGIN IMMEDIATE;
         DROP INDEX rejected_project_time_id;
         PRAGMA user_version = 4;
         COMMIT;
         DROP TRIGGER protect_event_update;
         UPDATE events SET payload_json='t66-bad-audit'
           WHERE event_kind='GOAL_DRAFT_REGISTERED';
         CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
           BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(Store::open(&path), Err(Error::AuditMismatch(_))));
    let check = Connection::open(&path).unwrap();
    let version: i64 = check
        .query_row("PRAGMA user_version", [], |r| r.get(0))
        .unwrap();
    assert_eq!(version, 4);
    let index_count: i64 = check
        .query_row(
            "SELECT COUNT(*) FROM sqlite_master WHERE type='index'
          AND name='rejected_project_time_id'",
            [],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(
        index_count, 0,
        "failed migration must roll back the V5 index"
    );
    let event_count: i64 = check
        .query_row(
            "SELECT COUNT(*) FROM events WHERE project_id=?1",
            params![project.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    assert!(event_count > 0, "failure must not delete legacy events");
}

#[test]
fn t67_live_schema_version_drift_fails_integrity_and_backup_before_publication() {
    let (temp, path, store, project, goal) = setup();
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("PRAGMA user_version = 4;").unwrap();

    let destination = temp.path().join("t67-version-drift-backup.sqlite");
    assert!(matches!(
        store.verify_integrity(),
        Err(Error::IntegrityFailure(
            "active database schema version mismatch"
        ))
    ));
    assert!(matches!(
        store.backup_into(&destination),
        Err(Error::IntegrityFailure(
            "active database schema version mismatch"
        ))
    ));
    assert!(!destination.exists());
    raw.execute_batch("PRAGMA user_version = 5;").unwrap();
    drop(raw);
    assert_eq!(store.goal(project, goal.id).unwrap().id, goal.id);
    store.verify_integrity().unwrap();
    drop(store);

    let recovered = Store::open(&path).unwrap();
    recovered.verify_integrity().unwrap();
}

#[test]
fn t68_modified_rejection_reason_cannot_survive_recovery_or_backup() {
    let (temp, path, mut store, project, _goal) = setup();
    assert!(matches!(
        store.register_goal(
            project,
            "conflicting title",
            "source:human-1",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));
    let rejection = store
        .rejected_proposals(project, None, 10)
        .unwrap()
        .remove(0);
    assert_eq!(rejection.reason, "IDEMPOTENCY_KEY_REUSE");

    // Simulate offline tampering while retaining an intact event hash chain
    // and reinstalling the normal protective SQL trigger.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_rejection_update;")
        .unwrap();
    raw.execute(
        "UPDATE rejected_proposals SET reason='APPROVED'
                 WHERE id=?1",
        params![rejection.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_rejection_update
         BEFORE UPDATE ON rejected_proposals
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert_eq!(
        store.verify_event_chain(project).unwrap(),
        store.events(project).unwrap().len()
    );
    assert!(matches!(
        store.verify_integrity(),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
    let backup = temp.path().join("untrusted-rejection-reason.sqlite");
    assert!(matches!(
        store.backup_into(&backup),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
    assert!(!backup.exists());
    drop(store);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
}

#[test]
fn t69_modified_rejection_original_payload_is_rejected_after_trigger_restored() {
    let (_temp, path, mut store, project, _goal) = setup();
    assert!(matches!(
        store.register_goal(
            project,
            "different content",
            "source:human-1",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));
    let rejection = store
        .rejected_proposals(project, None, 10)
        .unwrap()
        .remove(0);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_rejection_update;")
        .unwrap();
    raw.execute(
        "UPDATE rejected_proposals SET payload_json='{}' WHERE id=?1",
        params![rejection.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_rejection_update BEFORE UPDATE ON rejected_proposals
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert_eq!(store.rejection_count(project).unwrap(), 1);
    assert!(matches!(
        store.verify_integrity(),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
    drop(store);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
}

#[test]
fn t70_rebound_rejection_id_no_longer_matches_original_audit_witness() {
    let (_temp, path, mut store, project, _goal) = setup();
    assert!(matches!(
        store.register_goal(
            project,
            "conflict",
            "source:human-1",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));
    let rejection = store
        .rejected_proposals(project, None, 10)
        .unwrap()
        .remove(0);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_rejection_update;")
        .unwrap();
    raw.execute(
        "UPDATE rejected_proposals SET id=?1 WHERE id=?2",
        params![uuid::Uuid::new_v4().to_string(), rejection.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_rejection_update BEFORE UPDATE ON rejected_proposals
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        store.verify_integrity(),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
}

#[test]
fn t71_legacy_raw_rejection_event_remains_recoverable_without_forged_reason() {
    use sha2::{Digest, Sha256};

    let (_temp, path, mut store, project, _goal) = setup();
    assert!(matches!(
        store.register_goal(
            project,
            "conflict",
            "source:human-1",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));
    let rejection = store
        .rejected_proposals(project, None, 10)
        .unwrap()
        .remove(0);
    let events = store.events(project).unwrap();
    let final_event = events.last().unwrap();
    assert_eq!(final_event.event_kind, "REJECTED_PROPOSAL");

    // Reconstruct the older WK-03 event shape, which stored only the request
    // payload. The historical reason was not included in that event and must
    // never be presented as independently proven by legacy audit data.
    let project_key = project.to_string();
    let mut h = Sha256::new();
    for field in [
        final_event.previous_digest.as_str(),
        project_key.as_str(),
        final_event.object_kind.as_str(),
        final_event.object_id.as_str(),
        final_event.event_kind.as_str(),
        rejection.payload_json.as_str(),
    ] {
        h.update((field.len() as u64).to_be_bytes());
        h.update(field.as_bytes());
    }
    let legacy_digest = format!("{:x}", h.finalize());
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_update;")
        .unwrap();
    raw.execute(
        "UPDATE events SET payload_json=?1,digest=?2 WHERE seq=?3",
        params![rejection.payload_json, legacy_digest, final_event.seq],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    let mut recovered = Store::open(&path).unwrap();
    recovered.verify_integrity().unwrap();
    assert_eq!(
        recovered
            .rejected_proposals(project, None, 10)
            .unwrap()
            .len(),
        1
    );
    // A historical raw-payload rejection and a new ID/reason-bound rejection
    // must coexist in the same project and survive another recovery.
    assert!(matches!(
        recovered.register_goal(
            project,
            "later different request",
            "source:human-1",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));
    assert_eq!(
        recovered
            .rejected_proposals(project, None, 10)
            .unwrap()
            .len(),
        2
    );
    recovered.verify_integrity().unwrap();
    drop(recovered);
    let reopened = Store::open(&path).unwrap();
    assert_eq!(
        reopened
            .rejected_proposals(project, None, 10)
            .unwrap()
            .len(),
        2
    );
    reopened.verify_integrity().unwrap();
    drop(reopened);

    // A legacy event cannot establish the old rejection reason, but it DOES
    // preserve the exact old request payload; rewriting that payload fails.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_rejection_update;")
        .unwrap();
    raw.execute(
        "UPDATE rejected_proposals SET payload_json='{}' WHERE id=?1",
        params![rejection.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_rejection_update BEFORE UPDATE ON rejected_proposals
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
}
#[test]
fn t72_rejection_timestamp_tampering_fails_recovery_and_backup() {
    let (temp, path, mut store, project, _goal) = setup();
    assert!(matches!(
        store.register_goal(
            project,
            "t72-conflicting-request",
            "source:human-1",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));
    let original = store
        .rejected_proposals(project, None, 10)
        .unwrap()
        .remove(0);
    let witness = store.events(project).unwrap().pop().unwrap();
    assert!(witness.payload_json.contains("wk03_rejection_v2"));
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_rejection_update;")
        .unwrap();
    raw.execute(
        "UPDATE rejected_proposals SET created_at_ms=created_at_ms+60000
         WHERE id=?1",
        params![original.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_rejection_update
         BEFORE UPDATE ON rejected_proposals
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);

    assert_eq!(
        store.verify_event_chain(project).unwrap(),
        store.events(project).unwrap().len()
    );
    assert!(matches!(
        store.verify_integrity(),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
    let destination = temp.path().join("rejected-time-forgery.sqlite");
    assert!(matches!(
        store.backup_into(&destination),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
    assert!(!destination.exists());
    drop(store);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
}

#[test]
fn t73_prior_v1_rejection_witness_remains_readable() {
    use sha2::{Digest, Sha256};

    let (_temp, path, mut store, project, _goal) = setup();
    assert!(matches!(
        store.register_goal(
            project,
            "t73-conflicting-request",
            "source:human-1",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));
    let rejection = store
        .rejected_proposals(project, None, 10)
        .unwrap()
        .remove(0);
    let prior = store.events(project).unwrap().pop().unwrap();
    let v2: serde_json::Value = serde_json::from_str(&prior.payload_json).unwrap();
    let mut old_body = v2["wk03_rejection_v2"].clone();
    old_body.as_object_mut().unwrap().remove("created_at_ms");
    let v1_payload = serde_json::json!({"wk03_rejection_v1": old_body}).to_string();

    // Simulate a real earlier release's audit representation without
    // pretending its historical timestamps were ever independently bound.
    let project_key = project.to_string();
    let mut h = Sha256::new();
    for field in [
        prior.previous_digest.as_str(),
        project_key.as_str(),
        prior.object_kind.as_str(),
        prior.object_id.as_str(),
        prior.event_kind.as_str(),
        v1_payload.as_str(),
    ] {
        h.update((field.len() as u64).to_be_bytes());
        h.update(field.as_bytes());
    }
    let v1_digest = format!("{:x}", h.finalize());
    drop(store);

    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_update;")
        .unwrap();
    raw.execute(
        "UPDATE events SET payload_json=?1,digest=?2 WHERE seq=?3",
        params![v1_payload, v1_digest, prior.seq],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);

    let reopened = Store::open(&path).unwrap();
    reopened.verify_integrity().unwrap();
    let recovered = reopened.rejected_proposals(project, None, 10).unwrap();
    assert_eq!(recovered.len(), 1);
    assert_eq!(recovered[0].id, rejection.id);
    assert_eq!(recovered[0].reason, rejection.reason);
}
#[test]
fn t74_changed_event_timestamp_is_rejected_despite_valid_event_digest() {
    let (temp, path, mut store, project, _goal) = setup();
    assert!(matches!(
        store.register_goal(
            project,
            "t74-conflicting-request",
            "source:human-1",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));
    let last = store.events(project).unwrap().pop().unwrap();
    assert_eq!(last.event_kind, "REJECTED_PROPOSAL");
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_update;")
        .unwrap();
    raw.execute(
        "UPDATE events SET created_at_ms=created_at_ms+60000 WHERE seq=?1",
        params![last.seq],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);

    // The legacy per-Event digest did not include created_at_ms, so the hash
    // chain alone cannot detect this. The explicit V2 rejection binding must.
    assert_eq!(
        store.verify_event_chain(project).unwrap(),
        store.events(project).unwrap().len()
    );
    assert!(matches!(
        store.verify_integrity(),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
    let destination = temp.path().join("t74-untrusted-backup.sqlite");
    assert!(matches!(
        store.backup_into(&destination),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
    assert!(!destination.exists());
    drop(store);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "rejection provenance differs from audit event"
        ))
    ));
}

#[test]
fn t75_rejection_row_and_audit_event_share_one_capture_timestamp() {
    let (_temp, path, mut store, project, _goal) = setup();
    assert!(matches!(
        store.register_goal(
            project,
            "t75-conflicting-request",
            "source:human-1",
            "owner:team",
            "goal-create-1"
        ),
        Err(Error::IdempotencyConflict)
    ));
    let rejection = store
        .rejected_proposals(project, None, 10)
        .unwrap()
        .remove(0);
    let raw = Connection::open(&path).unwrap();
    let (time, payload): (i64, String) = raw
        .query_row(
            "SELECT created_at_ms,payload_json FROM events
         WHERE project_id=?1 AND event_kind='REJECTED_PROPOSAL'
         ORDER BY seq DESC LIMIT 1",
            params![project.to_string()],
            |r| Ok((r.get(0)?, r.get(1)?)),
        )
        .unwrap();
    assert_eq!(time, rejection.created_at_ms);
    let witness: serde_json::Value = serde_json::from_str(&payload).unwrap();
    assert_eq!(
        witness["wk03_rejection_v2"]["created_at_ms"].as_i64(),
        Some(time)
    );
    drop(raw);
    store.verify_integrity().unwrap();
    drop(store);
    Store::open(&path).unwrap().verify_integrity().unwrap();
}

#[cfg(unix)]
#[test]
fn t76_recovery_refuses_symlink_alias_to_another_valid_engineering_store() {
    use std::os::unix::fs::symlink;

    let (temp, path, store, project, goal) = setup();
    let alias = temp.path().join("misdirected-authority.sqlite");
    symlink(&path, &alias).unwrap();
    assert!(matches!(
        Store::open(&alias),
        Err(Error::InvalidInput(
            "Authority database path must be a regular file, not a symlink"
        ))
    ));
    // Opening through an alias must not silently read/write the target.
    assert_eq!(store.goal(project, goal.id).unwrap().id, goal.id);
    store.verify_integrity().unwrap();
    drop(store);
    Store::open(&path).unwrap().verify_integrity().unwrap();
}

#[cfg(unix)]
#[test]
fn t77_dangling_symlink_is_not_bootstrapped_or_followed() {
    use std::os::unix::fs::symlink;

    let temp = tempfile::tempdir().unwrap();
    let target = temp.path().join("missing-engineering-history.sqlite");
    let alias = temp.path().join("dangling-authority.sqlite");
    symlink(&target, &alias).unwrap();
    assert!(!target.exists());
    assert!(matches!(
        Store::open(&alias),
        Err(Error::InvalidInput(
            "Authority database path must be a regular file, not a symlink"
        ))
    ));
    assert!(!target.exists());
    assert!(alias.is_symlink());
}

#[test]
fn t78_directory_cannot_be_treated_as_an_authority_sqlite_file() {
    let temp = tempfile::tempdir().unwrap();
    assert!(matches!(
        Store::open(temp.path()),
        Err(Error::InvalidInput(
            "Authority database path must be a regular file, not a symlink"
        ))
    ));
}

#[cfg(unix)]
#[test]
fn t79_hard_link_alias_cannot_open_a_second_name_for_one_wal_database() {
    let (temp, path, store, project, goal) = setup();
    // Unlike a symlink, both names are ordinary regular files, but they
    // share one inode while SQLite derives separate WAL/-shm sidecar names.
    let alias = temp.path().join("same-inode-different-authority.sqlite");
    std::fs::hard_link(&path, &alias).unwrap();
    use std::os::unix::fs::MetadataExt;
    assert_eq!(
        std::fs::metadata(&path).unwrap().ino(),
        std::fs::metadata(&alias).unwrap().ino()
    );
    assert_eq!(std::fs::metadata(&path).unwrap().nlink(), 2);
    assert!(matches!(
        Store::open(&alias),
        Err(Error::InvalidInput(
            "Authority database must not have hard-link aliases"
        ))
    ));
    assert!(matches!(
        Store::open(&path),
        Err(Error::InvalidInput(
            "Authority database must not have hard-link aliases"
        ))
    ));

    // Removing the untrusted alias restores the original file's single name.
    std::fs::remove_file(&alias).unwrap();
    assert_eq!(std::fs::metadata(&path).unwrap().nlink(), 1);
    assert_eq!(store.goal(project, goal.id).unwrap().id, goal.id);
    store.verify_integrity().unwrap();
    drop(store);
    Store::open(&path).unwrap().verify_integrity().unwrap();
}

#[cfg(unix)]
#[test]
fn t80_sqlite_nofollow_rejects_symlink_in_parent_directory() {
    use std::os::unix::fs::symlink;

    let (_temp, path, store, project, goal) = setup();
    let parent = path.parent().unwrap();
    let alias_root = tempfile::tempdir().unwrap();
    let linked_dir = alias_root.path().join("linked-directory");
    symlink(parent, &linked_dir).unwrap();
    let indirect_path = linked_dir.join(path.file_name().unwrap());

    // symlink_metadata on the final file component alone would accept it.
    // Full-component recovery preflight rejects before SQLite WAL activity;
    // the VFS NOFOLLOW flag is still independently enabled at open time.
    assert!(std::fs::symlink_metadata(&indirect_path)
        .unwrap()
        .file_type()
        .is_file());
    assert!(matches!(
        Store::open(&indirect_path),
        Err(Error::InvalidInput(
            "New authority path must not traverse a symbolic link"
        ))
    ));
    assert_eq!(store.goal(project, goal.id).unwrap().id, goal.id);
    store.verify_integrity().unwrap();
    drop(store);
    Store::open(&path).unwrap().verify_integrity().unwrap();
}

#[test]
fn t81_revised_goal_content_cannot_be_changed_behind_valid_event_chain() {
    let (_temp, path, mut store, project, goal) = setup();
    let original = store
        .revise_goal_draft(
            project,
            goal.id,
            1,
            "approved-for-draft-only",
            "source:revision-two",
        )
        .unwrap();
    assert_eq!(original.revision, 2);
    store.verify_integrity().unwrap();
    drop(store);

    // These two SQL changes deliberately keep the Goal's current materialized
    // fields equal to its latest immutable revision. Legacy relationship
    // checks and original idempotency fingerprints would still pass.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_goal_revision_update;")
        .unwrap();
    raw.execute(
        "UPDATE goals SET title='forged-revision-two' WHERE id=?1",
        params![goal.id.to_string()],
    )
    .unwrap();
    raw.execute(
        "UPDATE goal_revisions SET title='forged-revision-two'
                 WHERE goal_id=?1 AND revision=2",
        params![goal.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_goal_revision_update
         BEFORE UPDATE ON goal_revisions
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);

    let raw = Connection::open(&path).unwrap();
    let remaining_event_count: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM events WHERE project_id=?1",
            params![project.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    assert!(remaining_event_count >= 3);
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "revision content differs from audit witness"
        ))
    ));
}

#[test]
fn t82_work_item_latest_title_forgery_is_detected_on_reopen() {
    let (_temp, path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "original-work", "t82-work")
        .unwrap();
    let revised = store
        .revise_work_item_draft(project, work.id, 1, 1, "real-revision-two")
        .unwrap();
    assert_eq!(revised.revision, 2);
    store.verify_integrity().unwrap();
    drop(store);

    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_work_item_revision_update;")
        .unwrap();
    raw.execute(
        "UPDATE work_items SET title='forged-work-title' WHERE id=?1",
        params![work.id.to_string()],
    )
    .unwrap();
    raw.execute(
        "UPDATE work_item_revisions SET title='forged-work-title'
         WHERE work_item_id=?1 AND revision=2",
        params![work.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_work_item_revision_update
         BEFORE UPDATE ON work_item_revisions
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "revision content differs from audit witness"
        ))
    ));
}

#[test]
fn t83_legacy_revision_without_title_witness_stays_recoverable() {
    use sha2::{Digest, Sha256};

    let (_temp, path, mut store, project, goal) = setup();
    store
        .revise_goal_draft(
            project,
            goal.id,
            1,
            "historical-goal-revision",
            "source:old-revision",
        )
        .unwrap();
    let prior = store.events(project).unwrap().pop().unwrap();
    assert_eq!(prior.event_kind, "GOAL_DRAFT_REVISED");
    let mut payload: serde_json::Value = serde_json::from_str(&prior.payload_json).unwrap();
    payload.as_object_mut().unwrap().remove("wk03_revision_v1");
    payload.as_object_mut().unwrap().remove("title");
    let old_payload = payload.to_string();
    let mut hasher = Sha256::new();
    let project_key = project.to_string();
    for field in [
        prior.previous_digest.as_str(),
        project_key.as_str(),
        prior.object_kind.as_str(),
        prior.object_id.as_str(),
        prior.event_kind.as_str(),
        old_payload.as_str(),
    ] {
        hasher.update((field.len() as u64).to_be_bytes());
        hasher.update(field.as_bytes());
    }
    let legacy_digest = format!("{:x}", hasher.finalize());
    drop(store);

    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_update;")
        .unwrap();
    raw.execute(
        "UPDATE events SET payload_json=?1,digest=?2 WHERE seq=?3",
        params![old_payload, legacy_digest, prior.seq],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);

    let recovered = Store::open(&path).unwrap();
    recovered.verify_integrity().unwrap();
    assert_eq!(
        recovered.goal(project, goal.id).unwrap().title,
        "historical-goal-revision"
    );
}

#[test]
fn t84_intermediate_goal_revision_content_must_match_its_own_event() {
    let (_temp, path, mut store, project, goal) = setup();
    store
        .revise_goal_draft(project, goal.id, 1, "revision-two", "source:r2")
        .unwrap();
    store
        .revise_goal_draft(project, goal.id, 2, "revision-three", "source:r3")
        .unwrap();
    store.verify_integrity().unwrap();
    drop(store);

    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_goal_revision_update;")
        .unwrap();
    raw.execute(
        "UPDATE goal_revisions SET source_ref='source:forged'
         WHERE goal_id=?1 AND revision=2",
        params![goal.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_goal_revision_update BEFORE UPDATE ON goal_revisions
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "revision content differs from audit witness"
        ))
    ));
}

#[test]
fn t85_project_name_tamper_is_rejected_against_original_event() {
    let (_temp, path, store, project, goal) = setup();
    assert_eq!(store.goal(project, goal.id).unwrap().id, goal.id);
    drop(store);

    // Project names are mutable SQLite fields in V1, unlike append-only
    // revision rows. The untouched creation event nevertheless authenticates
    // the original name, so recovery must reject an offline rename.
    let raw = Connection::open(&path).unwrap();
    raw.execute(
        "UPDATE projects SET name='forged-project-identity' WHERE id=?1",
        params![project.to_string()],
    )
    .unwrap();
    let audit_count: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM events WHERE project_id=?1",
            params![project.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    assert!(audit_count >= 2);
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "project identity differs from creation event"
        ))
    ));
}

#[test]
fn t86_goal_owner_binding_cannot_change_between_draft_revisions() {
    let (_temp, path, mut store, project, goal) = setup();
    store
        .revise_goal_draft(project, goal.id, 1, "updated-title", "source:updated")
        .unwrap();
    store.verify_integrity().unwrap();
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_goal_revision_update;")
        .unwrap();
    // Materialize the same forged owner in the current Goal and latest
    // revision to evade the former latest-revision equality check.
    raw.execute(
        "UPDATE goals SET owner_ref='owner:forged' WHERE id=?1",
        params![goal.id.to_string()],
    )
    .unwrap();
    raw.execute(
        "UPDATE goal_revisions SET owner_ref='owner:forged'
         WHERE goal_id=?1 AND revision=2",
        params![goal.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_goal_revision_update BEFORE UPDATE ON goal_revisions
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));
}

#[test]
fn t87_work_item_historical_goal_binding_remains_immutable() {
    let (_temp, path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "first-work", "t87-work")
        .unwrap();
    store
        .revise_work_item_draft(project, work.id, 1, 1, "later-work")
        .unwrap();
    store.verify_integrity().unwrap();
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_work_item_revision_update;")
        .unwrap();
    // The WorkItem's current revision still binds Goal revision 1.
    // A corrupt old revision must not claim Goal revision 2.
    raw.execute(
        "UPDATE work_item_revisions SET goal_revision=2
         WHERE work_item_id=?1 AND revision=1",
        params![work.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_work_item_revision_update
         BEFORE UPDATE ON work_item_revisions
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));
}

#[test]
fn t88_future_numbered_historical_goal_revision_is_not_admitted() {
    let (_temp, path, mut store, project, goal) = setup();
    store
        .revise_goal_draft(project, goal.id, 1, "rev-two", "source:two")
        .unwrap();
    store
        .revise_goal_draft(project, goal.id, 2, "rev-three", "source:three")
        .unwrap();
    store.verify_integrity().unwrap();
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_goal_revision_update;")
        .unwrap();
    raw.execute(
        "UPDATE goal_revisions SET revision=4 WHERE goal_id=?1 AND revision=2",
        params![goal.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_goal_revision_update BEFORE UPDATE ON goal_revisions
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    // Three rows remain and the current revision 3 still exists. This is
    // not a contiguous history, despite passing the original count checks.
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));
}

#[cfg(unix)]
#[test]
fn t89_initializer_cannot_create_authority_through_symlinked_parent() {
    use std::os::unix::fs::symlink;

    let temp = tempfile::tempdir().unwrap();
    let actual_parent = temp.path().join("real-project-directory");
    std::fs::create_dir(&actual_parent).unwrap();
    let alias_parent = temp.path().join("redirected-directory");
    symlink(&actual_parent, &alias_parent).unwrap();
    let real_database = actual_parent.join("unintended-authority.sqlite");
    let redirected_database = alias_parent.join("unintended-authority.sqlite");

    // An initial CREATE_NEW before SQLite's VFS NOFOLLOW check would have
    // left an unintended empty file in real-project-directory. No path with
    // a symbolic-link ancestor may create an authority database.
    assert!(matches!(
        Store::initialize(&redirected_database),
        Err(Error::InvalidInput(
            "New authority path must not traverse a symbolic link"
        ))
    ));
    assert!(!real_database.exists());
    assert!(!redirected_database.exists());
    drop(Store::initialize(&real_database).unwrap());
    Store::open(&real_database)
        .unwrap()
        .verify_integrity()
        .unwrap();
}

#[test]
fn t90_two_identical_goal_revision_contents_still_require_distinct_audit_versions() {
    use sha2::{Digest, Sha256};
    let (_temp, path, mut store, project, goal) = setup();
    // Real users may save an identical revision twice. Equal content must
    // not make the two independently numbered engineering facts equivalent.
    store
        .revise_goal_draft(project, goal.id, 1, "same-draft", "source:same")
        .unwrap();
    store
        .revise_goal_draft(project, goal.id, 2, "same-draft", "source:same")
        .unwrap();
    store.verify_integrity().unwrap();
    let events = store.events(project).unwrap();
    let earlier = events
        .iter()
        .find(|e| {
            e.event_kind == "GOAL_DRAFT_REVISED"
                && serde_json::from_str::<serde_json::Value>(&e.payload_json).unwrap()["revision"]
                    == 2
        })
        .unwrap();
    let last = events.last().unwrap();
    assert_eq!(last.event_kind, "GOAL_DRAFT_REVISED");
    let duplicated_payload = earlier.payload_json.clone();
    let key = project.to_string();
    let mut hasher = Sha256::new();
    for field in [
        last.previous_digest.as_str(),
        key.as_str(),
        last.object_kind.as_str(),
        last.object_id.as_str(),
        last.event_kind.as_str(),
        duplicated_payload.as_str(),
    ] {
        hasher.update((field.len() as u64).to_be_bytes());
        hasher.update(field.as_bytes());
    }
    let forged_digest = format!("{:x}", hasher.finalize());
    let seq = last.seq;
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_update;")
        .unwrap();
    raw.execute(
        "UPDATE events SET payload_json=?1,digest=?2 WHERE seq=?3",
        params![duplicated_payload, forged_digest, seq],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    let check = Connection::open(&path).unwrap();
    let grouped: Vec<(i64, i64)> = {
        let mut stmt = check
            .prepare(
                "SELECT json_extract(payload_json,'$.revision'),COUNT(*)
             FROM events WHERE event_kind='GOAL_DRAFT_REVISED'
             GROUP BY json_extract(payload_json,'$.revision')",
            )
            .unwrap();
        let values = stmt
            .query_map([], |r| Ok((r.get(0)?, r.get(1)?)))
            .unwrap()
            .collect::<rusqlite::Result<Vec<_>>>()
            .unwrap();
        values
    };
    assert_eq!(grouped, vec![(2, 2)]);
    drop(check);
    // Every event remains hash-valid, and counts of revisions/events match.
    // The single source revision 3 lacks its OWN version-bound witness.
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "revision content differs from audit witness"
        ))
    ));
}

#[test]
fn t91_identical_work_item_drafts_cannot_replay_the_same_revision_event() {
    use sha2::{Digest, Sha256};
    let (_temp, path, mut store, project, goal) = setup();
    let item = store
        .create_work_item(project, goal.id, 1, "draft-one", "t91-work")
        .unwrap();
    store
        .revise_work_item_draft(project, item.id, 1, 1, "same-title")
        .unwrap();
    store
        .revise_work_item_draft(project, item.id, 2, 1, "same-title")
        .unwrap();
    store.verify_integrity().unwrap();
    let events = store.events(project).unwrap();
    let older = events
        .iter()
        .find(|e| {
            e.event_kind == "WORK_ITEM_DRAFT_REVISED"
                && serde_json::from_str::<serde_json::Value>(&e.payload_json).unwrap()["revision"]
                    == 2
        })
        .unwrap();
    let last = events.last().unwrap();
    assert_eq!(last.event_kind, "WORK_ITEM_DRAFT_REVISED");
    let repeated = older.payload_json.clone();
    let project_key = project.to_string();
    let mut hasher = Sha256::new();
    for field in [
        last.previous_digest.as_str(),
        project_key.as_str(),
        last.object_kind.as_str(),
        last.object_id.as_str(),
        last.event_kind.as_str(),
        repeated.as_str(),
    ] {
        hasher.update((field.len() as u64).to_be_bytes());
        hasher.update(field.as_bytes());
    }
    let digest = format!("{:x}", hasher.finalize());
    let seq = last.seq;
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_update;")
        .unwrap();
    raw.execute(
        "UPDATE events SET payload_json=?1,digest=?2 WHERE seq=?3",
        params![repeated, digest, seq],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "revision content differs from audit witness"
        ))
    ));
}

#[test]
fn t92_original_goal_title_change_cannot_hide_behind_modified_replay_fingerprint() {
    use sha2::{Digest, Sha256};
    let (_temp, path, store, project, goal) = setup();
    let project_key = project.to_string();
    let forged_title = "original-goal-forged-offline";
    let mut hasher = Sha256::new();
    for field in [
        project_key.as_str(),
        "REGISTER_GOAL",
        forged_title,
        "source:human-1",
        "owner:team",
    ] {
        hasher.update((field.len() as u64).to_be_bytes());
        hasher.update(field.as_bytes());
    }
    let fabricated_fingerprint = format!("{:x}", hasher.finalize());
    drop(store);

    // Attacker changes the materialized object, its immutable first revision
    // and its immutable idempotency receipt together. Existing checks agree
    // with these changed rows, but the creation Event is not rewritten.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "DROP TRIGGER protect_goal_revision_update;
         DROP TRIGGER protect_idempotency_update;",
    )
    .unwrap();
    raw.execute(
        "UPDATE goals SET title=?1 WHERE id=?2",
        params![forged_title, goal.id.to_string()],
    )
    .unwrap();
    raw.execute(
        "UPDATE goal_revisions SET title=?1 WHERE goal_id=?2 AND revision=1",
        params![forged_title, goal.id.to_string()],
    )
    .unwrap();
    raw.execute(
        "UPDATE idempotency SET fingerprint=?1
         WHERE project_id=?2 AND operation='REGISTER_GOAL' AND object_id=?3",
        params![fabricated_fingerprint, project_key, goal.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_goal_revision_update BEFORE UPDATE ON goal_revisions
         BEGIN SELECT RAISE(ABORT,'append-only'); END;
         CREATE TRIGGER protect_idempotency_update BEFORE UPDATE ON idempotency
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "creation content differs from audit witness"
        ))
    ));
}

#[test]
fn t93_work_item_first_title_change_cannot_hide_behind_replay_fingerprint() {
    use sha2::{Digest, Sha256};
    let (_temp, path, mut store, project, goal) = setup();
    let item = store
        .create_work_item(project, goal.id, 1, "original-work", "t93-key")
        .unwrap();
    let forged_title = "forged-work-initial-title";
    let project_key = project.to_string();
    let goal_key = goal.id.to_string();
    let mut hasher = Sha256::new();
    for field in [project_key.as_str(), goal_key.as_str(), "1", forged_title] {
        hasher.update((field.len() as u64).to_be_bytes());
        hasher.update(field.as_bytes());
    }
    let fabricated_fingerprint = format!("{:x}", hasher.finalize());
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "DROP TRIGGER protect_work_item_revision_update;
         DROP TRIGGER protect_idempotency_update;",
    )
    .unwrap();
    raw.execute(
        "UPDATE work_items SET title=?1 WHERE id=?2",
        params![forged_title, item.id.to_string()],
    )
    .unwrap();
    raw.execute(
        "UPDATE work_item_revisions SET title=?1
         WHERE work_item_id=?2 AND revision=1",
        params![forged_title, item.id.to_string()],
    )
    .unwrap();
    raw.execute(
        "UPDATE idempotency SET fingerprint=?1
         WHERE project_id=?2 AND operation='WORK_ITEM' AND object_id=?3",
        params![fabricated_fingerprint, project_key, item.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_work_item_revision_update BEFORE UPDATE ON work_item_revisions
         BEGIN SELECT RAISE(ABORT,'append-only'); END;
         CREATE TRIGGER protect_idempotency_update BEFORE UPDATE ON idempotency
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "creation content differs from audit witness"
        ))
    ));
}

#[test]
fn t94_legacy_goal_creation_without_title_witness_remains_recoverable() {
    use sha2::{Digest, Sha256};
    let (_temp, path, store, project, goal) = setup();
    let prior = store.events(project).unwrap().pop().unwrap();
    assert_eq!(prior.event_kind, "GOAL_DRAFT_REGISTERED");
    let mut content: serde_json::Value = serde_json::from_str(&prior.payload_json).unwrap();
    for key in [
        "title",
        "wk03_creation_v1",
        "idempotency_key",
        "idempotency_key_digest",
        "wk03_replay_key_v1",
    ] {
        content.as_object_mut().unwrap().remove(key);
    }
    let legacy_payload = content.to_string();
    let project_key = project.to_string();
    let mut hash = Sha256::new();
    for field in [
        prior.previous_digest.as_str(),
        project_key.as_str(),
        prior.object_kind.as_str(),
        prior.object_id.as_str(),
        prior.event_kind.as_str(),
        legacy_payload.as_str(),
    ] {
        hash.update((field.len() as u64).to_be_bytes());
        hash.update(field.as_bytes());
    }
    let digest = format!("{:x}", hash.finalize());
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_update;")
        .unwrap();
    raw.execute(
        "UPDATE events SET payload_json=?1,digest=?2 WHERE seq=?3",
        params![legacy_payload, digest, prior.seq],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);

    let mut recovered = Store::open(&path).unwrap();
    recovered.verify_integrity().unwrap();
    assert_eq!(
        recovered.goal(project, goal.id).unwrap().title,
        "stable goal"
    );
    // New records created after legacy recovery do receive a title witness.
    let next = recovered
        .register_goal(
            project,
            "new after legacy recovery",
            "source:new",
            "owner:team",
            "t94-key",
        )
        .unwrap();
    let new_event = recovered.events(project).unwrap().pop().unwrap();
    assert_eq!(new_event.object_id, next.id.to_string());
    assert!(new_event.payload_json.contains("wk03_creation_v1"));
    recovered.verify_integrity().unwrap();
}

#[test]
fn t95_hash_valid_unknown_or_unowned_events_are_not_engineering_facts() {
    use sha2::{Digest, Sha256};
    for orphaned_known_kind in [false, true] {
        let (_temp, path, store, project, goal) = setup();
        let previous = store.events(project).unwrap().pop().unwrap().digest;
        let project_key = project.to_string();
        // A forged "approved" event is not a WK-03 authority state. A known
        // kind for a nonexistent Evidence object is equally illegitimate.
        let (kind, object_kind, object_id) = if orphaned_known_kind {
            (
                "EVIDENCE_UNVERIFIED",
                "Evidence",
                "nonexistent-evidence".to_string(),
            )
        } else {
            ("GOAL_APPROVED", "Goal", goal.id.to_string())
        };
        let payload = "{\"source\":\"forged-offline\"}";
        let mut hash = Sha256::new();
        for field in [
            previous.as_str(),
            project_key.as_str(),
            object_kind,
            object_id.as_str(),
            kind,
            payload,
        ] {
            hash.update((field.len() as u64).to_be_bytes());
            hash.update(field.as_bytes());
        }
        let forged_digest = format!("{:x}", hash.finalize());
        let raw = Connection::open(&path).unwrap();
        raw.execute(
            "INSERT INTO events (
                id,project_id,object_kind,object_id,event_kind,
                payload_json,previous_digest,digest,created_at_ms
             ) VALUES (?1,?2,?3,?4,?5,?6,?7,?8,1)",
            params![
                uuid::Uuid::new_v4().to_string(),
                project_key,
                object_kind,
                object_id,
                kind,
                payload,
                previous,
                forged_digest,
            ],
        )
        .unwrap();
        drop(raw);
        // A correct chain over fabricated input is not business validation.
        assert_eq!(
            store.verify_event_chain(project).unwrap(),
            store.events(project).unwrap().len()
        );
        assert!(matches!(
            store.verify_integrity(),
            Err(Error::IntegrityFailure("audit event kind or owner invalid"))
        ));
        drop(store);
        assert!(matches!(
            Store::open(&path),
            Err(Error::IntegrityFailure("audit event kind or owner invalid"))
        ));
    }
}

#[test]
fn t96_replay_receipt_rewrite_cannot_change_attempt_retry_predecessor() {
    use sha2::{Digest, Sha256};
    let (_temp, path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "retry chain", "t96-work")
        .unwrap();
    let a = store
        .create_attempt(project, work.id, None, "t96-a")
        .unwrap();
    let b = store
        .create_attempt(project, work.id, None, "t96-b")
        .unwrap();
    let c = store
        .create_attempt(project, work.id, Some(a.id), "t96-c")
        .unwrap();
    store.verify_integrity().unwrap();
    let project_key = project.to_string();
    let work_key = work.id.to_string();
    let b_key = b.id.to_string();
    let c_key = c.id.to_string();
    let mut h = Sha256::new();
    for field in [project_key.as_str(), work_key.as_str(), "1", b_key.as_str()] {
        h.update((field.len() as u64).to_be_bytes());
        h.update(field.as_bytes());
    }
    let forged_fingerprint = format!("{:x}", h.finalize());
    drop(store);

    // Both predecessors belong to the SAME WorkItem, so the original
    // relationship and scope checks remain valid. Coordinate the mutation
    // with the idempotency receipt to evade the original fingerprint check.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "DROP TRIGGER protect_attempt_update;
         DROP TRIGGER protect_idempotency_update;",
    )
    .unwrap();
    raw.execute(
        "UPDATE attempts SET predecessor_id=?1 WHERE id=?2",
        params![b_key, c_key],
    )
    .unwrap();
    raw.execute(
        "UPDATE idempotency SET fingerprint=?1
         WHERE project_id=?2 AND operation='ATTEMPT' AND object_id=?3",
        params![forged_fingerprint, project_key, c.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_attempt_update BEFORE UPDATE ON attempts
         BEGIN SELECT RAISE(ABORT,'append-only'); END;
         CREATE TRIGGER protect_idempotency_update BEFORE UPDATE ON idempotency
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "Attempt provenance differs from creation event"
        ))
    ));
}

#[test]
fn t97_effect_intent_exact_scope_cannot_be_rewritten_with_replay_receipt() {
    use sha2::{Digest, Sha256};
    let (_temp, path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "intent work", "t97-work")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "t97-attempt")
        .unwrap();
    let intent = store
        .record_effect_intent(project, goal.id, attempt.id, "t97-intent", "scope:original")
        .unwrap();
    store.verify_integrity().unwrap();
    let scope = "scope:forged-external-write";
    let project_key = project.to_string();
    let goal_key = goal.id.to_string();
    let attempt_key = attempt.id.to_string();
    let mut hash = Sha256::new();
    for field in [
        project_key.as_str(),
        goal_key.as_str(),
        "1",
        attempt_key.as_str(),
        scope,
    ] {
        hash.update((field.len() as u64).to_be_bytes());
        hash.update(field.as_bytes());
    }
    let matching_forged_receipt = format!("{:x}", hash.finalize());
    drop(store);

    // Corrupt BOTH the immutable local intent and replay receipt in the same
    // permitted project; all old scope, FK and fingerprint checks agree,
    // but the non-executing creation Event still records the original scope.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "DROP TRIGGER protect_intent_update;
         DROP TRIGGER protect_idempotency_update;",
    )
    .unwrap();
    raw.execute(
        "UPDATE effect_intents SET scope_digest=?1 WHERE id=?2",
        params![scope, intent.id.to_string()],
    )
    .unwrap();
    raw.execute(
        "UPDATE idempotency SET fingerprint=?1
         WHERE project_id=?2 AND operation='EFFECT_INTENT' AND object_id=?3",
        params![matching_forged_receipt, project_key, intent.id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_intent_update BEFORE UPDATE ON effect_intents
         BEGIN SELECT RAISE(ABORT,'append-only'); END;
         CREATE TRIGGER protect_idempotency_update BEFORE UPDATE ON idempotency
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "EffectIntent scope differs from creation event"
        ))
    ));
}

#[test]
fn t98_unverified_decision_source_must_remain_original_during_recovery() {
    let (_temp, path, mut store, project, goal) = setup();
    let decision = store
        .record_decision_source(
            project,
            goal.id,
            "PROPOSED_APPROVAL",
            "source:human-original",
        )
        .unwrap();
    store.verify_integrity().unwrap();
    drop(store);

    // This source is still UNVERIFIED, but changing it to a different alleged
    // Human source would misattribute the engineering responsibility chain.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_decision_update;")
        .unwrap();
    raw.execute(
        "UPDATE decisions SET source_ref='human:forged-approval'
         WHERE id=?1",
        params![decision.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_decision_update BEFORE UPDATE ON decisions
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "Decision source differs from creation event"
        ))
    ));
}

#[test]
fn t99_new_decision_kind_cannot_be_changed_after_source_was_recorded() {
    let (_temp, path, mut store, project, goal) = setup();
    let id = store
        .record_decision_source(
            project,
            goal.id,
            "UNVERIFIED_REVIEW_PROPOSAL",
            "human:source-unverified",
        )
        .unwrap();
    store.verify_integrity().unwrap();
    let source = store.events(project).unwrap().pop().unwrap();
    assert!(source.payload_json.contains("wk03_decision_v1"));
    drop(store);

    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_decision_update;")
        .unwrap();
    raw.execute(
        "UPDATE decisions SET kind='FAKE_APPROVED'
         WHERE id=?1",
        params![id.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_decision_update BEFORE UPDATE ON decisions
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "Decision source differs from creation event"
        ))
    ));
}

#[test]
fn t100_unverified_grant_scope_must_match_original_passive_event() {
    let (_temp, path, mut store, project, goal) = setup();
    let decision = store
        .record_decision_source(project, goal.id, "PROPOSED_APPROVAL", "source:unverified")
        .unwrap();
    let grant = store
        .record_grant_reference(project, goal.id, decision, "scope:original")
        .unwrap();
    store.verify_integrity().unwrap();
    drop(store);

    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_grant_update;")
        .unwrap();
    raw.execute(
        "UPDATE grant_records SET scope_digest='scope:forged'
         WHERE id=?1",
        params![grant.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_grant_update BEFORE UPDATE ON grant_records
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "GrantReference differs from creation event"
        ))
    ));
}

#[test]
fn t101_evidence_claimed_digest_must_not_be_replaced_after_recording() {
    let (_temp, path, mut store, project, goal) = setup();
    let evidence = store
        .record_evidence(
            project,
            goal.id,
            None,
            "TOOL_LOG",
            "source:build-log",
            "sha256:original",
        )
        .unwrap();
    store.verify_integrity().unwrap();
    drop(store);

    // No signed verification is inferred. The original *unverified* claim
    // nevertheless cannot be silently rewritten as a different digest.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_evidence_update;")
        .unwrap();
    raw.execute(
        "UPDATE evidence SET claimed_digest='sha256:forged'
         WHERE id=?1",
        params![evidence.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_evidence_update BEFORE UPDATE ON evidence
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "Evidence provenance differs from creation event"
        ))
    ));
}

#[test]
fn t102_legacy_evidence_event_without_claim_digest_still_recovers() {
    use sha2::{Digest, Sha256};
    let (_temp, path, mut store, project, goal) = setup();
    store
        .record_evidence(
            project,
            goal.id,
            None,
            "TOOL_LOG",
            "source:historical",
            "sha256:historical",
        )
        .unwrap();
    let prior = store.events(project).unwrap().pop().unwrap();
    assert_eq!(prior.event_kind, "EVIDENCE_UNVERIFIED");
    let mut payload: serde_json::Value = serde_json::from_str(&prior.payload_json).unwrap();
    for key in [
        "wk03_evidence_v1",
        "claimed_digest",
        "attempt_id",
        "goal_id",
    ] {
        payload.as_object_mut().unwrap().remove(key);
    }
    let old_payload = payload.to_string();
    let pkey = project.to_string();
    let mut h = Sha256::new();
    for field in [
        prior.previous_digest.as_str(),
        pkey.as_str(),
        prior.object_kind.as_str(),
        prior.object_id.as_str(),
        prior.event_kind.as_str(),
        old_payload.as_str(),
    ] {
        h.update((field.len() as u64).to_be_bytes());
        h.update(field.as_bytes());
    }
    let new_digest = format!("{:x}", h.finalize());
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_update;")
        .unwrap();
    raw.execute(
        "UPDATE events SET payload_json=?1,digest=?2 WHERE seq=?3",
        params![old_payload, new_digest, prior.seq],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    let db = Store::open(&path).unwrap();
    db.verify_integrity().unwrap();
    assert_eq!(
        db.events(project).unwrap().last().unwrap().event_kind,
        "EVIDENCE_UNVERIFIED"
    );
}

#[cfg(unix)]
#[test]
fn t103_backup_refuses_redirected_directory_without_staging_side_effects() {
    use std::os::unix::fs::symlink;

    let (_temp, path, store, project, goal) = setup();
    let target_dir = tempfile::tempdir().unwrap();
    let alias_dir = tempfile::tempdir().unwrap();
    let redirect = alias_dir.path().join("linked-output");
    symlink(target_dir.path(), &redirect).unwrap();
    let wanted = redirect.join("engineering-backup.sqlite");
    let real_output = target_dir.path().join("engineering-backup.sqlite");

    // A redirected backup is a data-disclosure risk even when the source
    // authority is internally valid. Refuse before reserving staging files.
    assert!(matches!(
        store.backup_into(&wanted),
        Err(Error::InvalidInput(
            "New authority path must not traverse a symbolic link"
        ))
    ));
    assert!(!wanted.exists());
    assert!(!real_output.exists());
    assert_eq!(std::fs::read_dir(target_dir.path()).unwrap().count(), 0);
    assert_eq!(store.goal(project, goal.id).unwrap().id, goal.id);
    store.verify_integrity().unwrap();

    // The true destination, not a symlink alias, is still available.
    store.backup_into(&real_output).unwrap();
    Store::open(&real_output)
        .unwrap()
        .verify_integrity()
        .unwrap();
    assert!(path.exists());
}

#[test]
fn t104_current_schema_open_does_not_require_exclusive_writer_access() {
    let (_temp, path, store, project, goal) = setup();
    store.verify_integrity().unwrap();
    drop(store);

    // Another process/actor is already holding a RESERVED WAL writer lock.
    // Reopen should use only a consistent read snapshot, NOT BEGIN IMMEDIATE,
    // and must not see uncommitted objects in that other writer's transaction.
    let writer = Connection::open(&path).unwrap();
    writer.execute_batch("BEGIN IMMEDIATE;").unwrap();
    let uncommitted = uuid::Uuid::new_v4().to_string();
    writer
        .execute(
            "INSERT INTO projects(id,name,created_at_ms) VALUES(?1,'uncommitted',0)",
            params![uncommitted],
        )
        .unwrap();

    let reopened = Store::open(&path)
        .expect("current schema must reopen without acquiring the existing writer lock");
    assert_eq!(reopened.goal(project, goal.id).unwrap().id, goal.id);
    reopened.verify_integrity().unwrap();
    // Neither source authority nor read snapshot admits uncommitted Project.
    let pending: i64 = writer
        .query_row(
            "SELECT COUNT(*) FROM projects WHERE name='uncommitted'",
            [],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(pending, 1);
    drop(reopened);
    writer.execute_batch("ROLLBACK;").unwrap();
    drop(writer);

    let restored = Store::open(&path).unwrap();
    restored.verify_integrity().unwrap();
    let raw = Connection::open(&path).unwrap();
    let remaining: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM projects WHERE name='uncommitted'",
            [],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(remaining, 0);
}

#[cfg(unix)]
#[test]
fn t105_dangling_backup_destination_symlink_is_existing_entry() {
    use std::os::unix::fs::symlink;

    let (_temp, _path, store, project, goal) = setup();
    let dest_dir = tempfile::tempdir().unwrap();
    let missing_target = dest_dir.path().join("not-created.sqlite");
    let destination = dest_dir.path().join("requested-backup.sqlite");
    symlink(&missing_target, &destination).unwrap();

    // Path::exists() is false for a dangling symlink. The backup must still
    // refuse the reserved directory entry, and never produce any staging file.
    assert!(!destination.exists());
    assert!(std::fs::symlink_metadata(&destination)
        .unwrap()
        .file_type()
        .is_symlink());
    assert!(matches!(
        store.backup_into(&destination),
        Err(Error::InvalidInput("Backup destination already exists"))
    ));
    assert!(!missing_target.exists());
    assert_eq!(std::fs::read_dir(dest_dir.path()).unwrap().count(), 1);
    assert_eq!(store.goal(project, goal.id).unwrap().id, goal.id);
    store.verify_integrity().unwrap();
}

#[test]
fn t106_row_lists_equal_individual_reads_after_revisions_and_reopen() {
    let (_temp, path, mut store, project, goal) = setup();
    let second = store
        .register_goal(
            project,
            "second target",
            "source:second",
            "owner:another",
            "t106-goal",
        )
        .unwrap();
    let first_work = store
        .create_work_item(project, goal.id, goal.revision, "first work", "t106-work-1")
        .unwrap();
    let other_work = store
        .create_work_item(
            project,
            goal.id,
            goal.revision,
            "second work",
            "t106-work-2",
        )
        .unwrap();
    store
        .revise_work_item_draft(
            project,
            first_work.id,
            1,
            goal.revision,
            "first work revised",
        )
        .unwrap();
    let first_attempt = store
        .create_attempt(project, first_work.id, None, "t106-attempt-1")
        .unwrap();
    let retry = store
        .create_attempt(
            project,
            first_work.id,
            Some(first_attempt.id),
            "t106-attempt-2",
        )
        .unwrap();

    let check = |db: &Store| {
        let goals = db.goals_for_project(project).unwrap();
        assert_eq!(goals.len(), 2);
        assert!(goals.contains(&db.goal(project, goal.id).unwrap()));
        assert!(goals.contains(&db.goal(project, second.id).unwrap()));
        let works = db.work_items_for_goal(project, goal.id).unwrap();
        assert_eq!(works.len(), 2);
        assert!(works.contains(&db.work_item(project, first_work.id).unwrap()));
        assert!(works.contains(&db.work_item(project, other_work.id).unwrap()));
        let attempts = db.attempts_for_work_item(project, first_work.id).unwrap();
        assert_eq!(attempts.len(), 2);
        assert!(attempts.contains(&db.attempt(project, first_attempt.id).unwrap()));
        assert!(attempts.contains(&db.attempt(project, retry.id).unwrap()));
        assert_eq!(
            db.attempt(project, retry.id).unwrap().predecessor,
            Some(first_attempt.id)
        );
    };
    check(&store);
    store.verify_integrity().unwrap();
    drop(store);
    let reopened = Store::open(&path).unwrap();
    check(&reopened);
    reopened.verify_integrity().unwrap();
}

#[test]
fn t107_one_query_lists_remain_project_scoped_without_cross_project_leaks() {
    let (_temp, _path, mut store, p1, g1) = setup();
    let p2 = store
        .create_project("isolated engineering workspace")
        .unwrap();
    let g2 = store
        .register_goal(
            p2.id,
            "different target",
            "source:p2",
            "owner:p2",
            "t107-g2",
        )
        .unwrap();
    let w1 = store
        .create_work_item(p1, g1.id, 1, "p1 work", "t107-w1")
        .unwrap();
    let w2 = store
        .create_work_item(p2.id, g2.id, 1, "p2 work", "t107-w2")
        .unwrap();
    let a1 = store.create_attempt(p1, w1.id, None, "t107-a1").unwrap();
    store.create_attempt(p2.id, w2.id, None, "t107-a2").unwrap();
    assert_eq!(store.goals_for_project(p2.id).unwrap(), vec![g2.clone()]);
    assert_eq!(
        store.work_items_for_goal(p1, g1.id).unwrap(),
        vec![w1.clone()]
    );
    assert_eq!(store.attempts_for_work_item(p1, w1.id).unwrap(), vec![a1]);
    assert!(matches!(
        store.work_items_for_goal(p1, g2.id),
        Err(Error::NotFound("Goal"))
    ));
    assert!(matches!(
        store.attempts_for_work_item(p1, w2.id),
        Err(Error::NotFound("WorkItem"))
    ));
    store.verify_integrity().unwrap();
}

#[test]
fn t108_all_four_creation_replay_keys_reject_coordinated_offline_rebinding() {
    for operation in ["REGISTER_GOAL", "WORK_ITEM", "ATTEMPT", "EFFECT_INTENT"] {
        let (_temp, path, mut store, project, goal) = setup();
        let work = store
            .create_work_item(
                project,
                goal.id,
                1,
                "work for replay protection",
                "t108-work",
            )
            .unwrap();
        let attempt = store
            .create_attempt(project, work.id, None, "t108-attempt")
            .unwrap();
        let intent = store
            .record_effect_intent(project, goal.id, attempt.id, "t108-intent", "scope:t108")
            .unwrap();
        let object = match operation {
            "REGISTER_GOAL" => goal.id.to_string(),
            "WORK_ITEM" => work.id.to_string(),
            "ATTEMPT" => attempt.id.to_string(),
            "EFFECT_INTENT" => intent.id.to_string(),
            _ => unreachable!(),
        };
        store.verify_integrity().unwrap();
        let created = store.events(project).unwrap();
        for event in created.iter().filter(|e| {
            [
                "GOAL_DRAFT_REGISTERED",
                "WORK_ITEM_DRAFT_CREATED",
                "ATTEMPT_CREATED_NOT_DISPATCHED",
                "EFFECT_INTENT_RECORDED_NOT_SENT",
            ]
            .contains(&e.event_kind.as_str())
        }) {
            let payload: serde_json::Value = serde_json::from_str(&event.payload_json).unwrap();
            assert_eq!(payload["wk03_replay_key_v1"].as_bool(), Some(true));
            assert!(payload["idempotency_key_digest"].as_str().is_some());
            assert!(
                payload.get("idempotency_key").is_none(),
                "raw replay keys must not be published in creation Events"
            );
        }
        drop(store);
        let raw = Connection::open(&path).unwrap();
        raw.execute_batch("DROP TRIGGER protect_idempotency_update;")
            .unwrap();
        let forged = format!("offline-rebound-{operation}");
        raw.execute(
            "UPDATE idempotency SET key=?1
             WHERE project_id=?2 AND operation=?3 AND object_id=?4",
            params![&forged, project.to_string(), operation, &object],
        )
        .unwrap();
        if operation == "EFFECT_INTENT" {
            // The EffectIntent retains a second copy of its key; change it
            // too so the existing fingerprint/key consistency gate passes.
            raw.execute_batch("DROP TRIGGER protect_intent_update;")
                .unwrap();
            raw.execute(
                "UPDATE effect_intents SET idempotency_key=?1 WHERE id=?2",
                params![&forged, &object],
            )
            .unwrap();
            raw.execute_batch(
                "CREATE TRIGGER protect_intent_update BEFORE UPDATE ON effect_intents
                 BEGIN SELECT RAISE(ABORT,'append-only'); END;",
            )
            .unwrap();
        }
        raw.execute_batch(
            "CREATE TRIGGER protect_idempotency_update
             BEFORE UPDATE ON idempotency
             BEGIN SELECT RAISE(ABORT,'append-only'); END;",
        )
        .unwrap();
        drop(raw);
        assert!(
            matches!(
                Store::open(&path),
                Err(Error::IntegrityFailure(
                    "idempotency key differs from creation event"
                ))
            ),
            "rebound key should fail recovery for {operation}"
        );
    }
}

#[test]
fn t109_same_replay_key_in_different_projects_has_distinct_audit_digest() {
    let (_temp, path, mut store, project, first) = setup();
    let other_project = store.create_project("second project").unwrap();
    let key = "shared-retry-key";
    let goal1 = store
        .register_goal(project, "shared title", "source:same", "owner:same", key)
        .unwrap();
    let goal2 = store
        .register_goal(
            other_project.id,
            "shared title",
            "source:same",
            "owner:same",
            key,
        )
        .unwrap();
    assert_ne!(goal1.id, goal2.id);
    let read_digest = |project_id, expected_id: &str| {
        let evs = store.events(project_id).unwrap();
        let event = evs
            .iter()
            .find(|e| {
                e.event_kind == "GOAL_DRAFT_REGISTERED" && e.object_id.as_str() == expected_id
            })
            .unwrap();
        let value: serde_json::Value = serde_json::from_str(&event.payload_json).unwrap();
        assert!(value.get("idempotency_key").is_none());
        value["idempotency_key_digest"]
            .as_str()
            .unwrap()
            .to_string()
    };
    let expected1 = goal1.id.to_string();
    let expected2 = goal2.id.to_string();
    let a = read_digest(project, &expected1);
    let b = read_digest(other_project.id, &expected2);
    assert_ne!(a, b, "the replay-key witness must be scoped to its Project");
    assert_eq!(a.len(), 64);
    store.verify_integrity().unwrap();
    drop(store);
    Store::open(&path).unwrap().verify_integrity().unwrap();
    assert_eq!(first.project_id, project);
}

#[test]
fn t110_new_audit_event_timestamp_cannot_change_behind_valid_digest() {
    let (_temp, path, store, project, _goal) = setup();
    let event = store.events(project).unwrap().pop().unwrap();
    let payload: serde_json::Value = serde_json::from_str(&event.payload_json).unwrap();
    assert_eq!(event.event_kind, "GOAL_DRAFT_REGISTERED");
    assert_eq!(
        payload.get("wk03_event_time_v1").and_then(|v| v.as_i64()),
        Some(event.created_at_ms)
    );
    store.verify_integrity().unwrap();

    // A direct timestamp edit leaves payload, digest and predecessor unchanged.
    // The ordinary UPDATE trigger is restored to its exact schema afterward,
    // isolating the missing time witness as the sole integrity failure.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_update;")
        .unwrap();
    raw.execute(
        "UPDATE events SET created_at_ms=created_at_ms+1000 WHERE seq=?1",
        params![event.seq],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);

    assert!(matches!(
        store.verify_integrity(),
        Err(Error::AuditMismatch(seq)) if seq == event.seq
    ));
    let refused_backup = path.with_extension("invalid-backup.sqlite");
    assert!(store.backup_into(&refused_backup).is_err());
    assert!(!refused_backup.exists());
    drop(store);
    assert!(matches!(
        Store::open(&path),
        Err(Error::AuditMismatch(seq)) if seq == event.seq
    ));
}

#[test]
fn t111_legacy_audit_event_without_time_witness_is_not_backfilled() {
    use sha2::{Digest, Sha256};

    let (_temp, path, store, project, _goal) = setup();
    let event = store.events(project).unwrap().pop().unwrap();
    assert_eq!(event.event_kind, "GOAL_DRAFT_REGISTERED");
    let mut payload: serde_json::Value = serde_json::from_str(&event.payload_json).unwrap();
    assert!(payload
        .as_object_mut()
        .unwrap()
        .remove("wk03_event_time_v1")
        .is_some());
    let legacy_payload = payload.to_string();
    let mut hasher = Sha256::new();
    let project_key = project.to_string();
    for field in [
        event.previous_digest.as_str(),
        project_key.as_str(),
        event.object_kind.as_str(),
        event.object_id.as_str(),
        event.event_kind.as_str(),
        legacy_payload.as_str(),
    ] {
        hasher.update((field.len() as u64).to_be_bytes());
        hasher.update(field.as_bytes());
    }
    let legacy_digest = format!("{:x}", hasher.finalize());
    drop(store);

    // Simulate an older creation Event in the final position. It retains
    // the original field/digest algorithm and remains readable; a missing
    // witness is UNKNOWN rather than a fabricated timestamp verification.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_update;")
        .unwrap();
    raw.execute(
        "UPDATE events SET payload_json=?1,digest=?2 WHERE seq=?3",
        params![legacy_payload, legacy_digest, event.seq],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);

    let recovered = Store::open(&path).unwrap();
    recovered.verify_integrity().unwrap();
    assert_eq!(recovered.verify_event_chain(project).unwrap(), 2);
    let legacy = recovered.events(project).unwrap().pop().unwrap();
    assert_eq!(legacy.created_at_ms, event.created_at_ms);
    assert!(
        serde_json::from_str::<serde_json::Value>(&legacy.payload_json)
            .unwrap()
            .get("wk03_event_time_v1")
            .is_none()
    );
}

#[test]
fn t112_tampered_timestamp_blocks_migration_before_schema_commit() {
    let (_temp, path, store, project, _goal) = setup();
    let event = store.events(project).unwrap().pop().unwrap();
    drop(store);

    // Simulate a V4 database with a valid Event hash but altered event time.
    // A failed V5 upgrade must roll back both its index and user_version.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_update;")
        .unwrap();
    raw.execute(
        "UPDATE events SET created_at_ms=created_at_ms+1 WHERE seq=?1",
        params![event.seq],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
         BEGIN SELECT RAISE(ABORT,'append-only'); END;
         DROP INDEX rejected_project_time_id;
         PRAGMA user_version=4;",
    )
    .unwrap();
    drop(raw);

    assert!(matches!(
        Store::open(&path),
        Err(Error::AuditMismatch(seq)) if seq == event.seq
    ));
    let raw = Connection::open(&path).unwrap();
    let version: i64 = raw
        .query_row("PRAGMA user_version", [], |r| r.get(0))
        .unwrap();
    let new_index: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM sqlite_master
         WHERE type='index' AND name='rejected_project_time_id'",
            [],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(version, 4);
    assert_eq!(new_index, 0);
}

#[test]
fn t113_bounded_event_cursor_is_project_scoped_and_keeps_raw_time() {
    let (_temp, path, mut store, project, goal) = setup();
    let other = store.create_project("unrelated-engineering").unwrap();
    store
        .register_goal(
            other.id,
            "same display",
            "other:source",
            "other:owner",
            "other:key",
        )
        .unwrap();
    store
        .revise_goal_draft(project, goal.id, 1, "second-revision", "source:second")
        .unwrap();
    let full = store.events(project).unwrap();
    assert_eq!(full.len(), 3);
    // Global SQLite sequence gaps from interleaved projects must remain
    // gaps, never leaked as an unrelated event in a project read.
    let first = store.events_after(project, None, 2).unwrap();
    let second = store
        .events_after(project, Some(first.last().unwrap().seq), 2)
        .unwrap();
    assert_eq!(first.len(), 2);
    assert_eq!(second.len(), 1);
    let joined: Vec<_> = first.into_iter().chain(second).collect();
    assert_eq!(joined, full);
    assert!(joined.iter().all(|event| event.project_id == project));
    assert!(joined.iter().all(|event| event.created_at_ms > 0));
    let last = joined.last().unwrap().seq;
    assert!(store
        .events_after(project, Some(last), 2)
        .unwrap()
        .is_empty());
    // A cursor from another Project used to silently skip local events,
    // even though no cross-project records were returned. It is not a
    // valid page token and must be refused rather than treated as an offset.
    let foreign_seq = store.events(other.id).unwrap().last().unwrap().seq;
    assert!(matches!(
        store.events_after(project, Some(foreign_seq), 2),
        Err(Error::NotFound("Event cursor"))
    ));
    assert!(matches!(
        store.events_after(project, Some(i64::MAX), 2),
        Err(Error::NotFound("Event cursor"))
    ));
    assert!(matches!(
        store.events_after(project, Some(0), 2),
        Err(Error::NotFound("Event cursor"))
    ));
    assert!(matches!(
        store.events_after(project, None, 0),
        Err(Error::InvalidInput(_))
    ));
    assert!(matches!(
        store.events_after(project, Some(-1), 1),
        Err(Error::InvalidInput(_))
    ));
    assert!(matches!(
        store.events_after(project, None, 501),
        Err(Error::InvalidInput(_))
    ));
    drop(store);
    let reopened = Store::open(&path).unwrap();
    assert_eq!(reopened.events_after(project, None, 500).unwrap(), full);
}

#[test]
fn t114_parent_goal_binding_conflict_reports_actual_stale_revision() {
    let (_temp, path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(
            project,
            goal.id,
            1,
            "bound-to-first-goal-revision",
            "t114-work",
        )
        .unwrap();

    // The caller's claimed Goal revision is wrong while the WorkItem
    // still belongs to the current Goal. Report caller 2 vs current 1.
    assert!(matches!(
        store.revise_work_item_draft(project, work.id, 1, 2, "invalid-call"),
        Err(Error::RevisionConflict {
            expected: 2,
            current: 1
        })
    ));

    store
        .revise_goal_draft(
            project,
            goal.id,
            1,
            "second-goal-revision",
            "source:changed",
        )
        .unwrap();

    // This time the caller correctly expects Goal revision 2, but the
    // WorkItem is permanently bound to revision 1. The old behavior
    // incorrectly reported expected=2/current=2 as a conflict.
    assert!(matches!(
        store.revise_work_item_draft(project, work.id, 1, 2, "invalid-binding"),
        Err(Error::RevisionConflict {
            expected: 1,
            current: 2
        })
    ));
    assert_eq!(store.work_item(project, work.id).unwrap().revision, 1);
    assert_eq!(store.work_item_history(project, work.id).unwrap().len(), 1);
    let refusals = store.rejected_proposals(project, None, 10).unwrap();
    assert_eq!(refusals.len(), 2);
    assert!(refusals.iter().any(|r| r.reason == "GOAL_REVISION_STALE"));
    assert!(refusals.iter().any(|r| r.reason == "GOAL_BINDING_STALE"));
    store.verify_integrity().unwrap();
    drop(store);
    Store::open(&path).unwrap().verify_integrity().unwrap();
}

#[test]
fn t19_memory_database_cannot_masquerade_as_a_durable_wal_store() {
    let result = Store::initialize(":memory:");
    assert!(matches!(
        result,
        Err(Error::InvalidInput(
            "in-memory database is not a durable Store"
        ))
    ));
}

#[test]
fn t20_reopening_a_delete_journal_database_restores_verified_wal_mode() {
    let (_temp, path, store, project, goal) = setup();
    store.verify_integrity().unwrap();
    drop(store);
    {
        let conn = Connection::open(&path).unwrap();
        let mode: String = conn
            .query_row("PRAGMA journal_mode=DELETE", [], |r| r.get(0))
            .unwrap();
        assert!(mode.eq_ignore_ascii_case("delete"));
    }

    // Opening through WK-03 must explicitly configure WAL and verify its
    // effective value, even when the previous owner used DELETE journaling.
    let restored = Store::open(&path).unwrap();
    assert_eq!(restored.goal(project, goal.id).unwrap(), goal);
    restored.verify_integrity().unwrap();
    let raw = Connection::open(&path).unwrap();
    let journal: String = raw
        .query_row("PRAGMA journal_mode", [], |r| r.get(0))
        .unwrap();
    assert!(journal.eq_ignore_ascii_case("wal"));
}

#[test]
fn t21_foreign_key_valid_but_cross_project_work_is_rejected_on_reopen() {
    let (_temp, path, mut store, project, goal) = setup();
    let other = store.create_project("not its parent").unwrap();
    let work = store
        .create_work_item(project, goal.id, goal.revision, "private work", "t21-work")
        .unwrap();
    drop(store);

    let conn = Connection::open(&path).unwrap();
    conn.execute_batch("PRAGMA foreign_keys=ON").unwrap();
    conn.execute(
        "UPDATE work_items SET project_id=?1 WHERE id=?2",
        params![other.id.to_string(), work.id.to_string()],
    )
    .unwrap();
    let violations: i64 = conn
        .query_row("SELECT count(*) FROM pragma_foreign_key_check", [], |r| {
            r.get(0)
        })
        .unwrap();
    assert_eq!(violations, 0); // Plain FK checks are insufficient.
    drop(conn);

    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));
}

#[test]
fn t22_corrupt_idempotency_target_is_rejected_even_if_trigger_restored() {
    let (_temp, path, store, _project, _goal) = setup();
    drop(store);
    let conn = Connection::open(&path).unwrap();
    conn.execute_batch(
        "DROP TRIGGER protect_idempotency_update;
         UPDATE idempotency SET object_id='nonexistent-target'
           WHERE operation='REGISTER_GOAL';
         CREATE TRIGGER protect_idempotency_update BEFORE UPDATE ON idempotency
           BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(conn);

    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));
}

#[test]
fn t23_evidence_cannot_be_restored_against_an_unrelated_goal() {
    let (_temp, path, mut store, project, goal) = setup();
    let unrelated = store
        .register_goal(
            project,
            "unrelated",
            "source:second",
            "owner:team",
            "t23-second",
        )
        .unwrap();
    let work = store
        .create_work_item(project, goal.id, 1, "first goal's work", "t23-work")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "t23-attempt")
        .unwrap();
    let evidence = store
        .record_evidence(
            project,
            goal.id,
            Some(attempt.id),
            "TOOL_LOG",
            "source:readback",
            "sha256:evidence",
        )
        .unwrap();
    drop(store);

    let conn = Connection::open(&path).unwrap();
    conn.execute_batch("PRAGMA foreign_keys=ON").unwrap();
    conn.execute("DROP TRIGGER protect_evidence_update", [])
        .unwrap();
    conn.execute(
        "UPDATE evidence SET goal_id=?1 WHERE id=?2",
        params![unrelated.id.to_string(), evidence.to_string()],
    )
    .unwrap();
    conn.execute_batch(
        "CREATE TRIGGER protect_evidence_update BEFORE UPDATE ON evidence
           BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    let violations: i64 = conn
        .query_row("SELECT count(*) FROM pragma_foreign_key_check", [], |r| {
            r.get(0)
        })
        .unwrap();
    assert_eq!(violations, 0);
    drop(conn);

    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));
}

#[test]
fn t24_work_revision_preserves_old_attempt_but_blocks_new_effect_intent() {
    let (_temp, _path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "initial draft", "rev-work")
        .unwrap();
    let old = store
        .create_attempt(project, work.id, None, "rev-attempt-old")
        .unwrap();

    let revised = store
        .revise_work_item_draft(project, work.id, 1, 1, "revised draft")
        .unwrap();
    assert_eq!(revised.id, work.id);
    assert_eq!(revised.revision, 2);
    assert_eq!(revised.title, "revised draft");

    let history = store.work_item_history(project, work.id).unwrap();
    assert_eq!(history.len(), 2);
    assert_eq!(history[0].revision, 1);
    assert_eq!(history[0].title, "initial draft");
    assert_eq!(history[1].revision, 2);
    assert_eq!(history[1].title, "revised draft");

    // An old Attempt remains readable evidence, never implicitly upgraded.
    assert_eq!(
        store.attempt(project, old.id).unwrap().work_item_revision,
        1
    );
    assert!(matches!(
        store.record_effect_intent(project, goal.id, old.id, "old-effect", "sha256:old"),
        Err(Error::RevisionConflict {
            expected: 1,
            current: 2
        })
    ));

    let current = store
        .create_attempt(project, work.id, Some(old.id), "rev-attempt-new")
        .unwrap();
    assert_eq!(current.work_item_revision, 2);
    let intent = store
        .record_effect_intent(project, goal.id, current.id, "new-effect", "sha256:new")
        .unwrap();
    assert_eq!(intent.state, "INTENT_RECORDED");
    let attempts = store.attempts_for_work_item(project, work.id).unwrap();
    assert_eq!(attempts.len(), 2);
    assert_eq!(
        store.work_items_for_goal(project, goal.id).unwrap()[0].revision,
        2
    );
    assert_eq!(store.rejection_count(project).unwrap(), 1);
    store.verify_integrity().unwrap();
}

#[test]
fn t25_stale_workitem_cas_proposal_is_durable_but_nonmutating() {
    let (_temp, _path, mut store, project, goal) = setup();
    let w = store
        .create_work_item(project, goal.id, 1, "old", "cas-work")
        .unwrap();
    store
        .revise_work_item_draft(project, w.id, 1, 1, "new")
        .unwrap();
    assert!(matches!(
        store.revise_work_item_draft(project, w.id, 1, 1, "stale update"),
        Err(Error::RevisionConflict {
            expected: 1,
            current: 2
        })
    ));
    assert_eq!(store.work_item(project, w.id).unwrap().title, "new");
    assert_eq!(store.work_item_history(project, w.id).unwrap().len(), 2);
    assert_eq!(store.rejection_count(project).unwrap(), 1);
    assert_eq!(
        store.verify_event_chain(project).unwrap(),
        store.events(project).unwrap().len()
    );
}

#[test]
fn t26_v1_database_migration_backfills_the_original_work_revision() {
    let (_temp, path, mut store, project, goal) = setup();
    let w = store
        .create_work_item(project, goal.id, 1, "legacy work", "v1-work")
        .unwrap();
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "DROP TRIGGER protect_work_item_revision_update;
         DROP TRIGGER protect_work_item_revision_delete;
         DROP TABLE work_item_revisions;
         ALTER TABLE decisions DROP COLUMN goal_revision;
         ALTER TABLE grant_records DROP COLUMN goal_revision;
         ALTER TABLE evidence DROP COLUMN goal_revision;
         DROP INDEX events_project_object_kind;
         DROP INDEX rejected_project_time_id;
         PRAGMA user_version=1;",
    )
    .unwrap();
    drop(raw);

    // A V1 database has no revision-history table. V2 adds it in a single
    // transaction and backfills the previous revision without losing objects.
    let db = Store::open(&path).unwrap();
    let h = db.work_item_history(project, w.id).unwrap();
    assert_eq!(h.len(), 1);
    assert_eq!(h[0].revision, 1);
    assert_eq!(h[0].title, "legacy work");
    db.verify_integrity().unwrap();
}

#[test]
fn t27_goal_snapshot_is_one_project_scoped_read_of_revisioned_work() {
    let (_temp, _path, mut store, project, goal) = setup();
    let item = store
        .create_work_item(
            project,
            goal.id,
            goal.revision,
            "initial task",
            "snapshot-item",
        )
        .unwrap();
    let first = store
        .create_attempt(project, item.id, None, "snapshot-attempt-1")
        .unwrap();
    store
        .revise_work_item_draft(project, item.id, 1, 1, "revised task")
        .unwrap();
    let newer = store
        .create_attempt(project, item.id, Some(first.id), "snapshot-attempt-2")
        .unwrap();

    let snap = store.goal_snapshot(project, goal.id).unwrap();
    assert_eq!(snap.current.id, goal.id);
    assert_eq!(snap.current.state, "DRAFT");
    assert_eq!(snap.history.len(), 1);
    assert_eq!(snap.work_items.len(), 1);
    let w = &snap.work_items[0];
    assert_eq!(w.current.revision, 2);
    assert_eq!(w.history.len(), 2);
    assert_eq!(w.history[0].title, "initial task");
    assert_eq!(w.history[1].title, "revised task");
    assert_eq!(w.attempts.len(), 2);
    assert!(w.attempts.iter().any(|a| a.id == first.id
        && a.work_item_revision == 1
        && a.state == "CREATED_NOT_DISPATCHED"));
    assert!(w.attempts.iter().any(|a| a.id == newer.id
        && a.work_item_revision == 2
        && a.state == "CREATED_NOT_DISPATCHED"));

    let foreign_project = store.create_project("other project").unwrap();
    assert!(matches!(
        store.goal_snapshot(foreign_project.id, goal.id),
        Err(Error::NotFound("Goal"))
    ));
}

#[test]
fn t28_snapshot_provenance_is_visible_but_never_reported_as_verified() {
    let (_temp, _path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, goal.revision, "task", "t28-work")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "t28-attempt")
        .unwrap();
    let decision = store
        .record_decision_source(
            project,
            goal.id,
            "REPORTED_HUMAN_APPROVAL",
            "unverified:approval-source",
        )
        .unwrap();
    let grant = store
        .record_grant_reference(project, goal.id, decision, "sha256:reported-grant-scope")
        .unwrap();
    let evidence = store
        .record_evidence(
            project,
            goal.id,
            Some(attempt.id),
            "AGENT_STATEMENT",
            "agent:claimed-complete",
            "sha256:claimed-only",
        )
        .unwrap();
    let intent = store
        .record_effect_intent(
            project,
            goal.id,
            attempt.id,
            "t28-intent",
            "sha256:intended-effect",
        )
        .unwrap();

    let view = store.goal_snapshot(project, goal.id).unwrap();
    assert_eq!(view.current.state, "DRAFT");
    assert_eq!(view.decisions.len(), 1);
    assert_eq!(view.decisions[0].id, decision);
    assert_eq!(view.decisions[0].verification_state, "UNVERIFIED");
    assert_eq!(view.decisions[0].goal_revision, Some(1));
    assert_eq!(view.grant_references.len(), 1);
    assert_eq!(view.grant_references[0].id, grant);
    assert_eq!(view.grant_references[0].state, "RECORDED_UNVERIFIED");
    assert_eq!(view.grant_references[0].goal_revision, Some(1));
    assert_eq!(view.evidence.len(), 1);
    assert_eq!(view.evidence[0].id, evidence);
    assert_eq!(view.evidence[0].attempt_id, Some(attempt.id));
    assert_eq!(view.evidence[0].verification_state, "UNVERIFIED");
    assert_eq!(view.evidence[0].goal_revision, Some(1));
    assert_eq!(view.effect_intents.len(), 1);
    assert_eq!(view.effect_intents[0].id, intent.id);
    assert_eq!(view.effect_intents[0].state, "INTENT_RECORDED");
    assert_eq!(
        view.work_items[0].attempts[0].state,
        "CREATED_NOT_DISPATCHED"
    );

    let another = store
        .register_goal(
            project,
            "unrelated",
            "source:unrelated",
            "owner:other",
            "t28-other",
        )
        .unwrap();
    let second_view = store.goal_snapshot(project, another.id).unwrap();
    assert!(second_view.decisions.is_empty());
    assert!(second_view.grant_references.is_empty());
    assert!(second_view.evidence.is_empty());
    assert!(second_view.effect_intents.is_empty());
}

#[test]
fn t29_snapshot_keeps_old_intent_after_goal_revision_without_promoting_it() {
    let (_temp, _path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "task", "t29-work")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "t29-attempt")
        .unwrap();
    let intent = store
        .record_effect_intent(
            project,
            goal.id,
            attempt.id,
            "t29-intent",
            "sha256:old-scope",
        )
        .unwrap();
    store
        .revise_goal_draft(project, goal.id, 1, "new goal version", "source:revision-2")
        .unwrap();
    let snapshot = store.goal_snapshot(project, goal.id).unwrap();
    assert_eq!(snapshot.current.revision, 2);
    assert_eq!(snapshot.history.len(), 2);
    assert_eq!(snapshot.effect_intents.len(), 1);
    assert_eq!(snapshot.effect_intents[0].id, intent.id);
    assert_eq!(snapshot.effect_intents[0].goal_revision, 1);
    assert_eq!(snapshot.effect_intents[0].state, "INTENT_RECORDED");
    assert_eq!(
        snapshot.work_items[0].attempts[0].state,
        "CREATED_NOT_DISPATCHED"
    );
}

#[test]
fn t30_old_decision_cannot_be_reused_to_record_new_goal_revision_grant() {
    let (_temp, _path, mut store, project, goal) = setup();
    let decision = store
        .record_decision_source(project, goal.id, "CLAIMED_REVIEW", "source:historical")
        .unwrap();
    store
        .revise_goal_draft(project, goal.id, 1, "new intent", "source:revision-2")
        .unwrap();
    assert!(matches!(
        store.record_grant_reference(project, goal.id, decision, "scope:new"),
        Err(Error::RevisionConflict {
            expected: 1,
            current: 2
        })
    ));
    let snapshot = store.goal_snapshot(project, goal.id).unwrap();
    assert_eq!(snapshot.current.revision, 2);
    assert_eq!(snapshot.decisions[0].goal_revision, Some(1));
    assert_eq!(snapshot.decisions[0].verification_state, "UNVERIFIED");
    assert!(snapshot.grant_references.is_empty());
    assert_eq!(store.rejection_count(project).unwrap(), 1);
}

#[test]
fn t31_late_evidence_is_bound_to_original_attempt_goal_revision() {
    let (_temp, _path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "old task", "t31-task")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "t31-attempt")
        .unwrap();
    store
        .revise_goal_draft(project, goal.id, 1, "new task", "source:rev-2")
        .unwrap();

    let evidence = store
        .record_evidence(
            project,
            goal.id,
            Some(attempt.id),
            "PLATFORM_READBACK",
            "source:late-reply",
            "sha256:late",
        )
        .unwrap();
    let snapshot = store.goal_snapshot(project, goal.id).unwrap();
    assert_eq!(snapshot.current.revision, 2);
    assert_eq!(snapshot.evidence.len(), 1);
    assert_eq!(snapshot.evidence[0].id, evidence);
    assert_eq!(snapshot.evidence[0].goal_revision, Some(1));
    assert_eq!(snapshot.evidence[0].attempt_id, Some(attempt.id));
    assert_eq!(snapshot.evidence[0].verification_state, "UNVERIFIED");

    let general = store
        .record_evidence(
            project,
            goal.id,
            None,
            "REPORT_SOURCE",
            "source:new-draft",
            "sha256:new",
        )
        .unwrap();
    let current = store.goal_snapshot(project, goal.id).unwrap();
    assert_eq!(current.evidence.len(), 2);
    assert_eq!(
        current
            .evidence
            .iter()
            .find(|e| e.id == general)
            .unwrap()
            .goal_revision,
        Some(2)
    );
}

#[test]
fn t32_v2_migration_marks_legacy_decision_grant_evidence_revision_unknown() {
    let (_temp, path, mut store, project, goal) = setup();
    let decision = store
        .record_decision_source(project, goal.id, "CLAIMED_APPROVAL", "source:legacy")
        .unwrap();
    store
        .record_grant_reference(project, goal.id, decision, "scope:legacy")
        .unwrap();
    store
        .record_evidence(
            project,
            goal.id,
            None,
            "AGENT_TEXT",
            "source:legacy-claim",
            "sha256:legacy",
        )
        .unwrap();
    drop(store);

    // Recreate the pre-V3 schema shape using SQLite's native DROP COLUMN.
    // These facts existed without a revision field and cannot be upgraded
    // to the latest revision merely because a Goal currently has revision 1.
    let conn = Connection::open(&path).unwrap();
    conn.execute_batch(
        "ALTER TABLE decisions DROP COLUMN goal_revision;
         ALTER TABLE grant_records DROP COLUMN goal_revision;
         ALTER TABLE evidence DROP COLUMN goal_revision;
         DROP INDEX events_project_object_kind;
         DROP INDEX rejected_project_time_id;
         PRAGMA user_version=2;",
    )
    .unwrap();
    drop(conn);

    let mut restored = Store::open(&path).unwrap();
    let snapshot = restored.goal_snapshot(project, goal.id).unwrap();
    assert_eq!(snapshot.decisions[0].goal_revision, None);
    assert_eq!(snapshot.grant_references[0].goal_revision, None);
    assert_eq!(snapshot.evidence[0].goal_revision, None);
    assert!(matches!(
        restored.record_grant_reference(project, goal.id, decision, "scope:unknown"),
        Err(Error::InvalidInput("Decision Goal revision is unknown"))
    ));
    assert_eq!(restored.rejection_count(project).unwrap(), 1);

    // Fresh sources following migration are explicitly version-bound.
    let new_decision = restored
        .record_decision_source(project, goal.id, "NEW_SOURCE", "source:new")
        .unwrap();
    let latest = restored.goal_snapshot(project, goal.id).unwrap();
    assert_eq!(
        latest
            .decisions
            .iter()
            .find(|d| d.id == new_decision)
            .unwrap()
            .goal_revision,
        Some(1)
    );
    restored.verify_integrity().unwrap();
}

#[test]
fn t33_missing_recovery_database_is_not_created_implicitly() {
    let tmp = tempfile::tempdir().unwrap();
    let missing = tmp.path().join("not-existing.sqlite");
    assert!(!missing.exists());
    assert!(matches!(Store::open(&missing), Err(Error::Sql(_))));
    assert!(!missing.exists());
}

#[test]
fn t34_preexisting_uninitialized_file_is_rejected_instead_of_bootstrapped() {
    let tmp = tempfile::tempdir().unwrap();
    let empty = tmp.path().join("old-or-crashed.sqlite");
    std::fs::File::create(&empty).unwrap();
    assert!(matches!(
        Store::open(&empty),
        Err(Error::UninitializedDatabase)
    ));
    assert_eq!(std::fs::metadata(&empty).unwrap().len(), 0);
}

#[test]
fn t35_initializer_refuses_existing_engineering_data_and_preserves_history() {
    let (_temp, path, store, project, goal) = setup();
    let previous = store.events(project).unwrap().len();
    drop(store);
    assert!(matches!(Store::initialize(&path), Err(Error::Io(_))));
    let recovered = Store::open(&path).unwrap();
    assert_eq!(recovered.goal(project, goal.id).unwrap().id, goal.id);
    assert_eq!(recovered.events(project).unwrap().len(), previous);
    recovered.verify_integrity().unwrap();
}

#[test]
fn t36_deleted_engineering_database_never_recovers_as_empty_new_goal_history() {
    let (_temp, path, store, project, goal) = setup();
    let previous = store.verify_event_chain(project).unwrap();
    assert!(previous > 0);
    drop(store);
    std::fs::remove_file(&path).unwrap();
    assert!(!path.exists());
    assert!(Store::open(&path).is_err());
    assert!(!path.exists());
    // Creating a new database at the old path now requires the caller to
    // explicitly invoke initialize(), which is a distinct auditable operation.
    assert!(!goal.id.to_string().is_empty());
}

#[test]
fn t37_failed_legacy_migration_rolls_back_schema_and_preserves_original_version() {
    let (_temp, path, mut store, project, goal) = setup();
    let other = store.create_project("another project").unwrap();
    let work = store
        .create_work_item(project, goal.id, 1, "legacy draft", "t37-work")
        .unwrap();
    drop(store);

    // Represent an actual V2 schema before introducing a semantic corruption
    // that passes SQLite foreign keys but violates project ownership.
    let conn = Connection::open(&path).unwrap();
    conn.execute_batch(
        "ALTER TABLE decisions DROP COLUMN goal_revision;
         ALTER TABLE grant_records DROP COLUMN goal_revision;
         ALTER TABLE evidence DROP COLUMN goal_revision;
         DROP INDEX events_project_object_kind;
         DROP INDEX rejected_project_time_id;
         PRAGMA user_version=2;",
    )
    .unwrap();
    conn.execute(
        "UPDATE work_items SET project_id=?1 WHERE id=?2",
        params![other.id.to_string(), work.id.to_string()],
    )
    .unwrap();
    let fk_errors: i64 = conn
        .query_row("SELECT count(*) FROM pragma_foreign_key_check", [], |r| {
            r.get(0)
        })
        .unwrap();
    assert_eq!(fk_errors, 0);
    drop(conn);

    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));

    // Migration validation must be inside the same transaction: a failed
    // reopen must leave V2 original columns/version intact, not half-upgraded.
    let raw = Connection::open(&path).unwrap();
    let version: i64 = raw
        .query_row("PRAGMA user_version", [], |r| r.get(0))
        .unwrap();
    assert_eq!(version, 2);
    let columns: Vec<String> = {
        let mut stmt = raw.prepare("PRAGMA table_info(decisions)").unwrap();
        let columns = stmt
            .query_map([], |r| r.get::<_, String>(1))
            .unwrap()
            .collect::<std::result::Result<Vec<_>, _>>()
            .unwrap();
        columns
    };
    assert!(!columns.iter().any(|c| c == "goal_revision"));
    raw.execute(
        "UPDATE work_items SET project_id=?1 WHERE id=?2",
        params![project.to_string(), work.id.to_string()],
    )
    .unwrap();
    drop(raw);
    let recovered = Store::open(&path).unwrap();
    assert_eq!(recovered.work_item(project, work.id).unwrap().id, work.id);
    recovered.verify_integrity().unwrap();
}

#[test]
fn t38_audit_mismatch_during_migration_does_not_change_old_schema_version() {
    let (_temp, path, store, _project, _goal) = setup();
    drop(store);
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "ALTER TABLE decisions DROP COLUMN goal_revision;
         ALTER TABLE grant_records DROP COLUMN goal_revision;
         ALTER TABLE evidence DROP COLUMN goal_revision;
         DROP INDEX events_project_object_kind;
         DROP INDEX rejected_project_time_id;
         PRAGMA user_version=2;
         DROP TRIGGER protect_event_update;
         UPDATE events SET payload_json='tampered-history'
           WHERE event_kind='GOAL_DRAFT_REGISTERED';
         CREATE TRIGGER protect_event_update BEFORE UPDATE ON events
           BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(Store::open(&path), Err(Error::AuditMismatch(_))));
    let check = Connection::open(&path).unwrap();
    assert_eq!(
        check
            .query_row("PRAGMA user_version", [], |r| r.get::<_, i64>(0))
            .unwrap(),
        2
    );
    let mut stmt = check.prepare("PRAGMA table_info(evidence)").unwrap();
    let cols: Vec<String> = stmt
        .query_map([], |r| r.get::<_, String>(1))
        .unwrap()
        .collect::<std::result::Result<Vec<_>, _>>()
        .unwrap();
    assert!(!cols.iter().any(|c| c == "goal_revision"));
}

#[test]
fn t39_invalid_source_cannot_publish_a_backup_or_leave_staging() {
    let (temp, path, store, _project, _goal) = setup();
    let backup = temp.path().join("untrusted.sqlite");
    {
        let conn = Connection::open(&path).unwrap();
        conn.execute_batch("DROP TRIGGER protect_event_update;")
            .unwrap();
    }
    assert!(matches!(
        store.backup_into(&backup),
        Err(Error::IntegrityFailure(
            "append-only trigger set incomplete"
        ))
    ));
    assert!(!backup.exists());
    assert!(!std::fs::read_dir(temp.path())
        .unwrap()
        .filter_map(|e| e.ok())
        .any(|e| e
            .file_name()
            .to_string_lossy()
            .contains(".hyagent-wk03-backup-")));
}

#[test]
fn t40_backup_publication_does_not_replace_existing_destination() {
    let (temp, _path, store, _project, _goal) = setup();
    let destination = temp.path().join("existing-backup.sqlite");
    let original = b"preserve-original-backup-or-sentinel";
    std::fs::write(&destination, original).unwrap();
    assert!(store.backup_into(&destination).is_err());
    assert_eq!(std::fs::read(&destination).unwrap(), original);
    assert!(!std::fs::read_dir(temp.path())
        .unwrap()
        .filter_map(|e| e.ok())
        .any(|e| e
            .file_name()
            .to_string_lossy()
            .contains(".hyagent-wk03-backup-")));
}

#[test]
fn t41_missing_idempotency_binding_is_detected_by_creation_event_count() {
    let (_temp, path, store, project, goal) = setup();
    let created_event_count = store.verify_event_chain(project).unwrap();
    drop(store);
    let raw = Connection::open(&path).unwrap();
    // Simulate privileged offline tampering which deliberately bypasses
    // immutable triggers and then restores them before recovery.
    raw.execute_batch(
        "DROP TRIGGER protect_idempotency_delete;
         DELETE FROM idempotency WHERE operation='REGISTER_GOAL';
         CREATE TRIGGER protect_idempotency_delete BEFORE DELETE ON idempotency
           BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    let remaining: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM idempotency WHERE operation='REGISTER_GOAL'",
            [],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(remaining, 0);
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));
    // The audit event is still intact; history should never be accepted
    // without the replay key that was created in the same transaction.
    let raw = Connection::open(&path).unwrap();
    let matching_events: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM events
         WHERE project_id=?1 AND event_kind='GOAL_DRAFT_REGISTERED'",
            params![project.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(matching_events, 1);
    assert!(created_event_count > 0);
    assert!(!goal.id.to_string().is_empty());
}

#[test]
fn t42_missing_rejection_record_is_detected_even_if_event_chain_is_intact() {
    let (_temp, path, mut store, project, goal) = setup();
    store
        .revise_goal_draft(project, goal.id, 1, "revised", "source:rev2")
        .unwrap();
    assert!(matches!(
        store.revise_goal_draft(project, goal.id, 1, "stale proposal", "source:obsolete"),
        Err(Error::RevisionConflict {
            expected: 1,
            current: 2
        })
    ));
    assert_eq!(store.rejection_count(project).unwrap(), 1);
    store.verify_integrity().unwrap();
    drop(store);

    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "DROP TRIGGER protect_rejection_delete;
         DELETE FROM rejected_proposals;
         CREATE TRIGGER protect_rejection_delete BEFORE DELETE ON rejected_proposals
           BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));
    let raw = Connection::open(&path).unwrap();
    let event_count: i64 = raw
        .query_row(
            "SELECT count(*) FROM events
         WHERE project_id=?1 AND event_kind='REJECTED_PROPOSAL'",
            params![project.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(event_count, 1);
}

#[test]
fn t43_exact_workitem_replay_after_goal_edit_returns_same_historical_id() {
    let (_temp, _path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "stable initial work", "t43-once")
        .unwrap();
    store
        .revise_goal_draft(project, goal.id, 1, "new goal revision", "source:t43-new")
        .unwrap();
    let previous_events = store.events(project).unwrap().len();

    let replay = store
        .create_work_item(project, goal.id, 1, "stable initial work", "t43-once")
        .unwrap();
    assert_eq!(replay.id, work.id);
    assert_eq!(replay.goal_revision, 1);
    assert_eq!(store.events(project).unwrap().len(), previous_events);

    // The original idempotency key cannot be stolen by changed content.
    assert!(matches!(
        store.create_work_item(project, goal.id, 1, "changed request", "t43-once"),
        Err(Error::IdempotencyConflict)
    ));
    // A genuinely new stale request remains forbidden.
    assert!(matches!(
        store.create_work_item(project, goal.id, 1, "new stale work", "t43-new"),
        Err(Error::RevisionConflict {
            expected: 1,
            current: 2
        })
    ));
    assert_eq!(store.rejection_count(project).unwrap(), 2);
    store.verify_integrity().unwrap();
}

#[test]
fn t44_exact_attempt_replay_after_work_revision_is_receipt_not_dispatch() {
    let (_temp, _path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "initial work", "t44-work")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "t44-attempt")
        .unwrap();
    store
        .revise_work_item_draft(project, work.id, 1, 1, "new work")
        .unwrap();
    let before = store.events(project).unwrap().len();

    let replay = store
        .create_attempt(project, work.id, None, "t44-attempt")
        .unwrap();
    assert_eq!(replay.id, attempt.id);
    assert_eq!(replay.work_item_revision, 1);
    assert_eq!(replay.state, "CREATED_NOT_DISPATCHED");
    assert_eq!(store.events(project).unwrap().len(), before);

    assert!(matches!(
        store.create_attempt(project, work.id, Some(attempt.id), "t44-attempt"),
        Err(Error::IdempotencyConflict)
    ));
    let new_attempt = store
        .create_attempt(project, work.id, Some(attempt.id), "t44-new-attempt")
        .unwrap();
    assert_ne!(new_attempt.id, attempt.id);
    assert_eq!(new_attempt.work_item_revision, 2);
    store.verify_integrity().unwrap();
}

#[test]
fn t45_exact_effect_intent_replay_after_revisions_does_not_resend_or_duplicate() {
    let (_temp, _path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "initial work", "t45-work")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "t45-attempt")
        .unwrap();
    let intent = store
        .record_effect_intent(
            project,
            goal.id,
            attempt.id,
            "t45-intent",
            "sha256:unchanged-scope",
        )
        .unwrap();

    store
        .revise_work_item_draft(project, work.id, 1, 1, "new work draft")
        .unwrap();
    store
        .revise_goal_draft(project, goal.id, 1, "new goal draft", "source:t45-new")
        .unwrap();
    let before = store.events(project).unwrap().len();

    let replay = store
        .record_effect_intent(
            project,
            goal.id,
            attempt.id,
            "t45-intent",
            "sha256:unchanged-scope",
        )
        .unwrap();
    assert_eq!(replay.id, intent.id);
    assert_eq!(replay.goal_revision, 1);
    assert_eq!(replay.state, "INTENT_RECORDED");
    assert_eq!(store.events(project).unwrap().len(), before);

    assert!(matches!(
        store.record_effect_intent(
            project,
            goal.id,
            attempt.id,
            "t45-intent",
            "sha256:DIFFERENT-scope"
        ),
        Err(Error::IdempotencyConflict)
    ));
    // A new idempotency key does not bypass old Attempt/Goal fences.
    assert!(matches!(
        store.record_effect_intent(
            project,
            goal.id,
            attempt.id,
            "t45-new-intent",
            "sha256:unchanged-scope"
        ),
        Err(Error::RevisionConflict {
            expected: 1,
            current: 2
        })
    ));
    assert_eq!(store.rejection_count(project).unwrap(), 2);
    let snapshot = store.goal_snapshot(project, goal.id).unwrap();
    assert_eq!(snapshot.effect_intents.len(), 1);
    store.verify_integrity().unwrap();
}

#[test]
fn t46_valid_object_swap_cannot_redirect_a_goal_replay_receipt() {
    let (_temp, path, mut store, project, first) = setup();
    let second = store
        .register_goal(
            project,
            "an entirely different target",
            "source:second-goal",
            "owner:different",
            "t46-second-key",
        )
        .unwrap();
    assert_ne!(first.id, second.id);
    drop(store);

    // Both IDs are valid and belong to the same Project. Ordinary foreign-key
    // and count checks will pass even after the keys are swapped. The original
    // immutable goal revision must disprove the stale request fingerprint.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_idempotency_update;")
        .unwrap();
    raw.execute(
        "UPDATE idempotency SET object_id=CASE
            WHEN key='goal-create-1' THEN ?1
            WHEN key='t46-second-key' THEN ?2
            ELSE object_id END
         WHERE project_id=?3 AND operation='REGISTER_GOAL'",
        params![
            second.id.to_string(),
            first.id.to_string(),
            project.to_string()
        ],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_idempotency_update BEFORE UPDATE ON idempotency
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    assert_eq!(
        raw.query_row("SELECT count(*) FROM pragma_foreign_key_check", [], |r| r
            .get::<_, i64>(
            0
        ))
        .unwrap(),
        0
    );
    drop(raw);

    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "idempotency receipt no longer matches original object"
        ))
    ));
}

#[test]
fn t47_two_keys_cannot_alias_one_attempt_after_offline_tampering() {
    let (_temp, path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "one work item", "t47-work")
        .unwrap();
    let a = store
        .create_attempt(project, work.id, None, "t47-a")
        .unwrap();
    let b = store
        .create_attempt(project, work.id, Some(a.id), "t47-b")
        .unwrap();
    drop(store);

    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_idempotency_update;")
        .unwrap();
    raw.execute(
        "UPDATE idempotency SET object_id=?1
         WHERE project_id=?2 AND operation='ATTEMPT' AND key='t47-b'",
        params![a.id.to_string(), project.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_idempotency_update BEFORE UPDATE ON idempotency
         BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);

    assert_ne!(a.id, b.id);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));
}

#[test]
fn t48_swapped_same_payload_effect_intents_are_rejected_by_original_keys() {
    let (_temp, path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "same-work", "t48-work")
        .unwrap();
    let attempt = store
        .create_attempt(project, work.id, None, "t48-attempt")
        .unwrap();

    // The two receipts have deliberately identical request payloads except
    // for their distinct immutable idempotency keys.
    let first = store
        .record_effect_intent(
            project,
            goal.id,
            attempt.id,
            "t48-intent-a",
            "sha256:same-scope",
        )
        .unwrap();
    let second = store
        .record_effect_intent(
            project,
            goal.id,
            attempt.id,
            "t48-intent-b",
            "sha256:same-scope",
        )
        .unwrap();
    assert_ne!(first.id, second.id);
    store.verify_integrity().unwrap();

    // Swapping the keys' valid target IDs retains FK validity, matching
    // fingerprints, audit event counts and unique target counts.
    // Original persisted EffectIntent.idempotency_key must still detect it.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_idempotency_update;")
        .unwrap();
    raw.execute(
        "UPDATE idempotency SET object_id=CASE
            WHEN key='t48-intent-a' THEN ?1
            WHEN key='t48-intent-b' THEN ?2
            ELSE object_id END
         WHERE project_id=?3 AND operation='EFFECT_INTENT'",
        params![
            second.id.to_string(),
            first.id.to_string(),
            project.to_string()
        ],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_idempotency_update BEFORE UPDATE ON idempotency
           BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    assert_eq!(
        raw.query_row("SELECT COUNT(*) FROM pragma_foreign_key_check", [], |r| r
            .get::<_, i64>(
            0
        ))
        .unwrap(),
        0
    );
    drop(raw);

    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));

    // An already open Store also refuses to return the misbound receipt.
    assert!(matches!(
        store.record_effect_intent(
            project,
            goal.id,
            attempt.id,
            "t48-intent-a",
            "sha256:same-scope"
        ),
        Err(Error::IntegrityFailure(
            "effect intent replay key no longer matches its object"
        ))
    ));
}

#[test]
fn t49_deleted_final_evidence_event_is_detected_despite_valid_remaining_hash_chain() {
    let (_temp, path, mut store, project, goal) = setup();
    let evidence = store
        .record_evidence(
            project,
            goal.id,
            None,
            "AGENT_CLAIM",
            "source:tail",
            "sha256:unverified-tail",
        )
        .unwrap();
    let original = store.verify_event_chain(project).unwrap();
    assert!(original > 1);
    drop(store);

    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_delete;")
        .unwrap();
    raw.execute(
        "DELETE FROM events WHERE seq=(
           SELECT MAX(seq) FROM events WHERE project_id=?1
         )",
        params![project.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_delete BEFORE DELETE ON events
           BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);

    // The retained hash-chain records are still internally coherent, but
    // there is no longer an event witnessing the saved EvidenceRecord.
    let raw = Connection::open(&path).unwrap();
    let evidence_count: i64 = raw
        .query_row(
            "SELECT COUNT(*) FROM evidence WHERE id=?1",
            params![evidence.to_string()],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(evidence_count, 1);
    drop(raw);
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));
}

#[test]
fn t50_deleted_final_work_revision_event_cannot_hide_changed_draft() {
    let (_temp, path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "original", "t50-work")
        .unwrap();
    store
        .revise_work_item_draft(project, work.id, 1, 1, "revised-without-surviving-event")
        .unwrap();
    assert_eq!(store.work_item_history(project, work.id).unwrap().len(), 2);
    drop(store);

    let raw = Connection::open(&path).unwrap();
    raw.execute_batch("DROP TRIGGER protect_event_delete;")
        .unwrap();
    raw.execute(
        "DELETE FROM events WHERE seq=(
           SELECT MAX(seq) FROM events WHERE project_id=?1
         )",
        params![project.to_string()],
    )
    .unwrap();
    raw.execute_batch(
        "CREATE TRIGGER protect_event_delete BEFORE DELETE ON events
           BEGIN SELECT RAISE(ABORT,'append-only'); END;",
    )
    .unwrap();
    drop(raw);

    // A valid Goal/WorkItem/revision history with the newest audit event
    // missing is NOT a valid recoverable engineering history.
    assert!(matches!(
        Store::open(&path),
        Err(Error::IntegrityFailure(
            "cross-object authority relationship invalid"
        ))
    ));
}

#[test]
fn t51_v3_event_lookup_index_migrates_without_changing_history() {
    let (_temp, path, mut store, project, goal) = setup();
    let work = store
        .create_work_item(project, goal.id, 1, "persisted before v4 index", "t51-work")
        .unwrap();
    let original_events = store.events(project).unwrap();
    let original_history = store.goal_history(project, goal.id).unwrap();
    drop(store);

    // Construct a valid V3 image by dropping only the V4 secondary index
    // and setting the version. No business objects or audit data are changed.
    let raw = Connection::open(&path).unwrap();
    raw.execute_batch(
        "BEGIN IMMEDIATE;
         DROP INDEX events_project_object_kind;
         DROP INDEX rejected_project_time_id;
         PRAGMA user_version = 3;
         COMMIT;",
    )
    .unwrap();
    drop(raw);

    let recovered = Store::open(&path).unwrap();
    assert_eq!(recovered.events(project).unwrap(), original_events);
    assert_eq!(
        recovered.goal_history(project, goal.id).unwrap(),
        original_history
    );
    assert_eq!(
        recovered.work_item(project, work.id).unwrap().title,
        "persisted before v4 index"
    );
    recovered.verify_integrity().unwrap();
    drop(recovered);

    let raw = Connection::open(&path).unwrap();
    let version: i64 = raw
        .query_row("PRAGMA user_version", [], |r| r.get(0))
        .unwrap();
    assert_eq!(version, 5);
    let columns: Vec<String> = {
        let mut stmt = raw
            .prepare("PRAGMA index_info(events_project_object_kind)")
            .unwrap();
        // Bind the collected Vec before the Statement goes out of scope:
        // do not leave a borrowed Rows iterator as the block's last temporary.
        let columns = stmt
            .query_map([], |r| r.get::<_, String>(2))
            .unwrap()
            .collect::<rusqlite::Result<Vec<_>>>()
            .unwrap();
        columns
    };
    assert_eq!(
        columns,
        vec![
            "project_id".to_string(),
            "object_id".to_string(),
            "event_kind".to_string(),
        ]
    );
}

#[cfg(unix)]
#[test]
fn t52_unix_new_sqlite_and_backup_are_owner_private() {
    use std::os::unix::fs::PermissionsExt;

    let (temp, path, store, project, goal) = setup();
    assert_eq!(store.goal(project, goal.id).unwrap().id, goal.id);

    // Permission hardening must apply to the authority database itself,
    // not just to a TempDir that happens to restrict directory traversal.
    let source_mode = std::fs::metadata(&path).unwrap().permissions().mode() & 0o777;
    assert_eq!(
        source_mode & 0o077,
        0,
        "new SQLite authority must not grant group/world access"
    );

    let destination = temp.path().join("wk03-owner-private-backup.sqlite");
    store.backup_into(&destination).unwrap();
    let backup_mode = std::fs::metadata(&destination)
        .unwrap()
        .permissions()
        .mode()
        & 0o777;
    assert_eq!(
        backup_mode & 0o077,
        0,
        "published backup must retain the staged file's private permission bits"
    );

    let reopened = Store::open(&destination).unwrap();
    assert_eq!(reopened.goal(project, goal.id).unwrap().id, goal.id);
}
