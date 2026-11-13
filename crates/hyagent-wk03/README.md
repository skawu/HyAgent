# WK-03 Rust durable core

Scope: Human-authorized **WK-03 only** (#151; R142). This is executable product code, not an Office document, integration of legacy Go/Wails, or complete G5 approval.

The crate persists distinct Project, Goal, WorkItem, Attempt, decision-source records, non-executing Grant records, unverified Evidence, append-only Events, and write-ahead EffectIntent metadata. It uses a local SQLite database with WAL, conditional revisions and an auditable event chain. Goal and WorkItem drafts both have compare-and-swap revisions, immutable historical snapshots and project-scoped read interfaces for later UI integration. A V1-to-V2 migration adds WorkItem revision history without rewriting existing Attempts. An old Attempt cannot record new effect intent after its WorkItem has been revised. **No SDK, network, shell, process dispatch, Code-OSS, or remote-write code exists in this crate.**

The local SQLite implementation does **not** prescribe PostgreSQL/SQLite for every deployment. Cross-device team authority, native grant validation, Work admission, reconciliation and external effect execution remain different authorized work packages.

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
* Schema migrations are monotonic. A future schema version makes this binary refuse to open the database; it does not downgrade or rewrite facts.
* A backup is a consistent SQLite `VACUUM INTO` snapshot; verify restore on a separate local path. Existing backup destinations are not overwritten.

Current execution-environment limitation: Rust/Cargo unavailable in the ChatGPT container at initial authoring. Until independent machine execution, the PR MUST remain Draft and tests NOT_RUN.
