# WK-03 Rust durable core

Scope: Human-authorized **WK-03 only** (#151; R142). This is executable product code, not an Office document, integration of legacy Go/Wails, or complete G5 approval.

The crate persists distinct Project, Goal, WorkItem, Attempt, decision-source records, non-executing Grant records, unverified Evidence, append-only Events, and write-ahead EffectIntent metadata. It uses a local SQLite database with WAL, conditional revisions and an auditable event chain. Goal and WorkItem drafts both have compare-and-swap revisions, immutable historical snapshots and project-scoped read interfaces for later UI integration. A V1-to-V2 migration adds WorkItem revision history without rewriting existing Attempts. V3 preserves unknown legacy GoalRevision provenance as NULL, V4 adds the versioned `(project_id, object_id, event_kind)` audit lookup index, and V5 adds `(project_id, created_at_ms, id)` for bounded rejected-proposal readback. None of these migrations rewrite an existing Event or refusal record. An old Attempt cannot record new effect intent after its WorkItem has been revised. **No SDK, network, shell, process dispatch, Code-OSS, or remote-write code exists in this crate.**

The local SQLite implementation does **not** prescribe PostgreSQL/SQLite for every deployment. Cross-device team authority, native grant validation, Work admission, reconciliation and external effect execution remain different authorized work packages.

### Idempotent replay vs. new work

The `REGISTER_GOAL`, `WORK_ITEM`, `ATTEMPT` and `EFFECT_INTENT` creation keys are scoped to one Project and one operation type. A retry with the original key and identical request returns the existing object identity, **including after a Goal or WorkItem revision changes**. A historical receipt is not a new operation or an authorization to reuse an old Attempt. For WorkItem/Attempt, the returned object may represent its current draft state; use immutable revision history to inspect the original request. For EffectIntent, the returned state remains `INTENT_RECORDED` (not sent).

Reusing the same key with changed inputs is rejected and recorded as a conflicting proposal. Supplying a *new* key for work against an obsolete Goal or Attempt revision remains rejected by the revision gate; historical retry handling must not bypass this gate. No method in this crate can send the recorded intent to an Agent or external system.

### Idempotency integrity on recovery

Recovery checks now verify more than the number of replay-key records. Each mapping must reference a valid original creation Event, map uniquely to the expected object, and have a stored request fingerprint that can be recomputed from the **immutable original** Goal or WorkItem revision, Attempt identity, or EffectIntent. An altered mapping to another valid object with different input is rejected, including during schema migration.

This is **local consistency checking**, not a cryptographic proof against a database administrator. Older creation events did not contain a trusted copy of the idempotency key. For legacy Goal, WorkItem and Attempt records, if two separate objects were created with *exactly identical* original request fields, swapping their corresponding historical replay-key mappings cannot be disproved solely from the current SQLite data. EffectIntent is different: its original idempotency key is stored on the object, and both recovery validation and live replay compare that key to the replay mapping, rejecting an equal-payload swap. External trustworthy event anchors and independently authorized provenance verification remain outside WK-03; do not claim tamper-proof audit.

### Database lifecycle: fail-closed recovery

New databases and existing databases are deliberately separate operations:

```rust
// Only for an explicitly new local engineering store; never overwrites a file.
let mut store = hyagent_wk03::Store::initialize("/local/path/hyagent.sqlite")?;

// Reopen or recover an existing project: missing/uninitialized DB is an ERROR,
// never a silently recreated empty engineering history.
let recovered = hyagent_wk03::Store::open("/local/path/hyagent.sqlite")?;
```

`initialize` uses exclusive filesystem creation and refuses existing files. On Unix, new authority files and backup staging files are created with owner-only `0600` permission bits (subject to a more restrictive umask); published backups inherit those staged-file bits. This fixes the ordinary `umask=0022` case where default file creation might expose the engineering database as `0644`. **Existing databases are not silently chmod'ed or migrated to new filesystem permissions**; operators must review and explicitly remediate legacy filesystem access. On Windows, actual private access depends on the parent directory's ACL, which is **not established by the Unix-only mode setting** and remains subject to real Windows review. `open` uses SQLite read-write **without CREATE**, and refuses uninitialized schema (user_version=0), bad version, corrupt audit or cross-object relations. It also preflights the **final database path component**, refusing symbolic links/non-regular files; on Unix it rejects databases with hard-link aliases (link count other than one), because SQLite's WAL/-shm identity depends on path names. This check is **not** an atomic no-follow handle binding and cannot defeat a concurrent path-swap adversary; parent-directory ownership and filesystem isolation remain required. Windows hard-link identity, junction/reparse behavior and ACL enforcement have **not** been verified in this environment. An interrupted first initialization is not automatically retried over the same file. A missing or misplaced database is a recovery incident, not permission to start a new project. No default-path fallback is provided. These rules are local WK-03 storage behavior, not approval of any team-wide authority service.

### Repeatable machine-evidence entrypoints

Run the following **from a clean checkout of this exact PR branch**. These scripts are source-controlled runners, not completed tests or GitHub Actions workflows. Evidence is written outside the checkout by default, or to `WK03_EVIDENCE_DIR` when set.

- Linux: `bash crates/hyagent-wk03/scripts/verify-linux.sh` (run from repository root)
- Windows PowerShell: `powershell -NoProfile -ExecutionPolicy Bypass -File crates/hyagent-wk03/scripts/verify-windows.ps1` (run from repository root)

Both record source SHA, platform/tool versions, individual command exit codes, stdout/stderr (Windows) or combined per-step logs (Linux), and a summary state. **Each run must use a new evidence directory**: when setting `WK03_EVIDENCE_DIR`, specify a path that does not yet exist. Both runners refuse to reuse an existing directory (exit 27 on Linux), preventing different HEADs from silently sharing or overwriting logs. Git source-status failures also abort explicitly rather than appearing clean. The `cargo metadata --locked --format-version 1` step records the resolved dependency graph for subsequent licensing/SBOM review, but does not itself approve dependencies. Once the toolchain, lockfile and dependency metadata gates succeed, the runner executes **all four** `cargo fmt`, `cargo check`, `cargo test` and `cargo clippy` checks even if one reports a nonzero exit code. All per-step exit codes and logs are retained; any failed check produces `FAILED_MACHINE_COMMANDS` (overall exit code 28) and a `failed_steps.txt` manifest. This enables a single machine session to identify format, compile, test and lint failures together instead of hiding later failures behind the first formatting error. An absent compiler is `BLOCKED_TOOLCHAIN_ABSENT`, not PASS. If `Cargo.lock` is absent, the runner first invokes `cargo generate-lockfile`, but even with all commands returning zero the result is **provisional** until that lockfile is reviewed and committed. A clean, matching-SHA run only reports `MACHINE_COMMANDS_EXIT_ZERO_PENDING_INDEPENDENT_REVIEW`; independent WK-03/T01–T12 acceptance must still inspect evidence, including actual process-kill/backup/transaction cases, on both operating systems.

The Linux runner has been syntax-checked and exercised in a **mock Git fixture** for missing toolchain, dirty source, uncommitted lockfile, simulated command failures, duplicate evidence paths and **aggregated format/compile failures** (fake Cargo 37, runner 28, with later mock steps still recorded). Mock commands do **not** compile or test HyAgent. The Windows PowerShell script has **not** run on Windows or under PowerShell; it is source-reviewed only.

There is presently **no current-head CI run or commit status** for PR #152 and no Rust/Cargo toolchain in the available ChatGPT execution container. Adding these scripts does not generate an actual machine PASS.

### Local verification

From this crate directory on a trusted Windows or Linux build machine, with Rust/Cargo installed, first generate and review a lockfile because the WK-03 feature branch does **not yet** include `Cargo.lock`:

```sh
cargo generate-lockfile
cargo fmt --all -- --check
cargo check --all-targets --locked
cargo test --all-targets --locked
cargo clippy --all-targets --locked -- -D warnings
```

Review and commit the generated `Cargo.lock` for reproducibility **before** treating a subsequent `--locked` build as controlled acceptance evidence. On **each** required Windows and Linux target, capture the exact commit SHA, toolchain and SQLite versions, commands, exit codes, logs and test artifacts. T05 must actually spawn and kill the separate crash-probe process. A successful compile on one OS does not prove either the other OS or crash/backup/transaction semantics. Until both required platforms and T01–T12 negative cases have real, independently reviewed results, keep the PR Draft / NOT_ACCEPTED / NO_MERGE.

### Safety

* Goal edits are **DRAFT** revisions; no source string, Agent statement or recorded decision upgrades them to approved.
* Grant records are **RECORDED_UNVERIFIED**, not permits. Effect intents are **INTENT_RECORDED**, not dispatch confirmations.
* Project scoping and typed identities are enforced in each storage operation. A hash-valid **remaining** audit chain does not by itself detect deletion of its final event. Recovery additionally requires exactly one creation event per retained object, the correct number of Goal/WorkItem revision events, and matching counts for idempotent receipts and rejected proposals. This catches missing trailing provenance while its durable source object survives. Paired or privileged database rewrites can still evade local checks; no local digest proves external authority.
* Data path must reside on a supported local filesystem. SQLite WAL is not safe to share over general network filesystems. SQLite multi-process contention requires `busy_timeout`; a shared authority service is not supplied here.
* Schema migrations (through V5) are monotonic and execute under a single SQLite IMMEDIATE transaction. V4 introduces the event lookup index; V5 adds only the rejected-proposal range index. V3/V4 recovery preserves all historical event and rejection records. Independent SQLite 3.46.1 experiments on the source SQL demonstrated the query-plan improvement and transaction rollback of the V4 index on an injected failure. These are SQLite-only checks; the full Rust Store recovery and Windows/Linux machine tests remain NOT_RUN. Before committing a changed schema version, WK-03 checks physical integrity, cross-object relationships, foreign keys, immutable-record guards and every project's audit chain. Any failure rolls back the schema and version changes together. A future schema version is rejected, not downgraded.
* Rejected proposals are durable read-only engineering facts. `Store::rejected_proposals(project_id, after_id, page_size)` returns refusal reason, original payload, identity and recorded timestamp; the cursor is Project-scoped and pages are limited to 1–500 records. They never imply `ALLOW` or dispatch. V5's composite index and row-value cursor avoid a project-wide scan for each page. Newly written V2 refusal events bind the rejection ID, reason, original request **and one shared timestamp** captured for both the rejection row and audit Event; reopen/backup compare both timestamps to the V2 witness and reconcile both directions in linear scans, including repeated legacy payloads. Earlier V1 ID/reason/request witnesses and still older raw-payload events remain readable. An earlier V1 witness never authenticated the timestamp, and a raw-payload event never authenticated the original reason or timestamp. Local hashes are not signatures or independent authority anchors.
* Recovery and backup use full SQLite `integrity_check` (not just `quick_check`), exact versioned audit/rejection index definitions, and the known 20 append-only guards with no unversioned extra triggers. `verify_integrity()` reads physical, schema, ownership, refusal and Event checks under one DEFERRED WAL read transaction so separate queries cannot inspect inconsistent snapshots while other Store instances commit. Event-chain and idempotency-receipt verification stream their rows rather than holding full `Vec` collections. Rejection witness reconciliation still builds a per-ledger `HashMap`/`HashSet`, so recovery memory is **not constant** and requires a measured upper bound on realistic data. Full checks cost more; measure real platform startup, peak RAM and backup latency before accepting this implementation.
* Backups use `VACUUM INTO` a uniquely reserved staging file in the destination directory, verify the staged database using the normal recovery/integrity checks, flush its content, and only then publish with a non-clobbering filesystem hard link. Failed staging images are removed; existing destinations are never replaced. Backup publication requires hard-link support on the local filesystem and does not promise directory-entry durability through power failure; an administrator must separately arrange filesystem backups and disaster-recovery policy.

Current execution-environment limitation: Rust/Cargo unavailable in the ChatGPT container at initial authoring. Until independent machine execution, the PR MUST remain Draft and tests NOT_RUN.
