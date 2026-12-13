//! Deliberate uncommitted SQLite writer for the WK-03 kill-and-recover test.
//! It performs no Agent, Shell, Git or network actions.
use std::env;
use std::fs;
use std::thread;
use std::time::Duration;

use rusqlite::{params, Connection};

fn main() {
    let mut args = env::args();
    let _self = args.next();
    let path = args.next().expect("database path");
    let marker = args.next().expect("ready marker path");
    assert!(args.next().is_none(), "unexpected argument");

    let connection = Connection::open(path).expect("SQLite open");
    connection
        .execute_batch("PRAGMA foreign_keys=ON; PRAGMA busy_timeout=5000; BEGIN IMMEDIATE;")
        .expect("begin immediate transaction");
    connection
        .execute(
            "INSERT INTO projects (id,name,created_at_ms) VALUES (?1,'crash-in-progress',0)",
            params!["crash-test-project"],
        )
        .expect("insert uncommitted project");
    connection.execute(
        "INSERT INTO goals (id,project_id,revision,title,source_ref,owner_ref,state,created_at_ms)
         VALUES ('crash-test-goal',?1,1,'incomplete','source:probe','owner:probe','DRAFT',0)",
        params!["crash-test-project"],
    ).expect("insert uncommitted goal");

    // This marker signals that both inserts happened but transaction is NOT committed.
    fs::write(marker, b"UNCOMMITTED").expect("ready marker");
    loop {
        thread::sleep(Duration::from_secs(2));
    }
}
