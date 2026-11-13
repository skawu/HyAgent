# WK-03 Rust durable core

Scope: Human-authorized **WK-03 only** (#151; R142). This is executable product code, not an Office document, integration of legacy Go/Wails, or complete G5 approval.

The crate persists distinct Project, Goal, WorkItem, Attempt, decision-source records, non-executing Grant records, unverified Evidence, append-only Events, and write-ahead EffectIntent metadata. It uses a local SQLite database with WAL, conditional revisions and an auditable event chain. Goal and WorkItem drafts both have compare-and-swap revisions, immutable historical snapshots and project-scoped read interfaces for later UI integration. A V1-to-V2 migration adds WorkItem revision history without rewriting existing Attempts. An old Attempt cannot record new effect intent after its WorkItem has been revised. **No SDK, network, shell, process dispatch, Code-OSS, or remote-write code exists in this crate.**

The local SQLite implementation does **not** prescribe PostgreSQL/SQLite for every deployment. Cross-device team authority, native grant validation, Work admission, reconciliation and external effect execution remain different authorized work packages.

### Database lifecycle: fail-closed recovery

New databases and existing databases are deliberately separate operations:

```rust
// Only for an explicitly new local engineering store; never overwrites a file.
let mut store = hyagent_wk03::Store::initialize("/local/path/hyagent.sqlite")?;

// Reopen or recover an existing project: missing/uninitialized DB is an ERROR,
// never a silently recreated empty engineering history.
let recovered = hyagent_wk03::Store::open("/local/path/hyagent.sqlite")?;
```

`initialize` uses exclusive filesystem creation and refuses existing files. `open` uses SQLite read-write **without CREATE**, and refuses uninitialized schema (user_version=0), bad version, corrupt audit or cross-object relations. An interrupted first initialization is not automatically retried over the same file. A missing or misplaced database is a recovery incident, not permission to start a new project. No default-path fallback is provided. These rules are local WK-03 storage behavior, not approval of any team-wide authority service.

### Local verification

From this crate directory, with Rust/Cargo available:

```sh
cargo fmt --all -- --check
cargo test --all-targets --locked
cargo clippy --all-targets -- -D warnings
```

After the first trusted `cargo generate-lockfile`, preserve `Cargo.lock` in the feature branch for reproducible runs. Tests include SQLite concurrency and a separate crash-probe process killed with an uncommitted transaction. Do not describe these tests as PASS until a real Rust toolchain runs them and the exact commit, exit codes, OS, SQLite and Rust versions are retained.

### Safety

* Goal edits are **DRAFT** revisions; no source string, Agent statement or recorded decision upgrades them to approved.
* Grant records are **RECORDED_UNVERIFIED**, not permits. Effect intents are **INTENT_RECORDED**, not dispatch confirmations.
* Project scoping and typed identities are enforced in each storage operation; the append-only audit chain detects accidental record mutation. No local digest proves an external authority.
* Data path must reside on a supported local filesystem. SQLite WAL is not safe to share over general network filesystems. SQLite multi-process contention requires `busy_timeout`; a shared authority service is not supplied here.
* Schema migrations are monotonic and execute under a single SQLite IMMEDIATE transaction. Before committing a changed schema version, WK-03 checks physical integrity, cross-object relationships, foreign keys, immutable-record guards and every project's audit chain. Any failure rolls back the schema and version changes together. A future schema version is rejected, not downgraded.
* Backups use `VACUUM INTO` a uniquely reserved staging file in the destination directory, verify the staged database using the normal recovery/integrity checks, flush its content, and only then publish with a non-clobbering filesystem hard link. Failed staging images are removed; existing destinations are never replaced. Backup publication requires hard-link support on the local filesystem and does not promise directory-entry durability through power failure; an administrator must separately arrange filesystem backups and disaster-recovery policy.

Current execution-environment limitation: Rust/Cargo unavailable in the ChatGPT container at initial authoring. Until independent machine execution, the PR MUST remain Draft and tests NOT_RUN.
