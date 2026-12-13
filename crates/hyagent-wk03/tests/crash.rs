use std::process::Command;
use std::thread;
use std::time::{Duration, Instant};

use hyagent_wk03::Store;
use rusqlite::Connection;

#[test]
fn t05_killed_process_cannot_publish_half_a_transaction() {
    let dir = tempfile::tempdir().unwrap();
    let db = dir.path().join("transaction.sqlite");
    let marker = dir.path().join("uncommitted.marker");

    // Initialize schema, then simulate a writer killed with an IMMEDIATE write
    // transaction containing an object graph and no COMMIT.
    drop(Store::initialize(&db).unwrap());
    let binary = env!("CARGO_BIN_EXE_wk03-crash-probe");
    let mut child = Command::new(binary)
        .arg(&db)
        .arg(&marker)
        .spawn()
        .expect("spawn killable SQLite writer");

    let deadline = Instant::now() + Duration::from_secs(12);
    while !marker.exists() && Instant::now() < deadline {
        if let Some(status) = child.try_wait().expect("poll probe") {
            panic!("crash probe exited before marker: {status}");
        }
        thread::sleep(Duration::from_millis(20));
    }
    if !marker.exists() {
        let _ = child.kill();
        let _ = child.wait();
        panic!("crash probe did not reach uncommitted transaction");
    }
    assert_eq!(std::fs::read(&marker).unwrap().as_slice(), b"UNCOMMITTED");

    child.kill().expect("terminate writer before commit");
    let _ = child.wait().expect("reap killed probe");

    // Reopen *after* the OS releases writer resources. No partial business
    // objects or events are permitted to survive a process kill.
    drop(Store::open(&db).expect("recover SQLite WAL"));
    let conn = Connection::open(&db).unwrap();
    let projects: i64 = conn
        .query_row(
            "SELECT count(*) FROM projects WHERE id='crash-test-project'",
            [],
            |r| r.get(0),
        )
        .unwrap();
    let goals: i64 = conn
        .query_row(
            "SELECT count(*) FROM goals WHERE id='crash-test-goal'",
            [],
            |r| r.get(0),
        )
        .unwrap();
    let events: i64 = conn
        .query_row(
            "SELECT count(*) FROM events WHERE object_id='crash-test-goal'",
            [],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!((projects, goals, events), (0, 0, 0));
}
