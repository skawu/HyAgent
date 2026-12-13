#!/usr/bin/env bash
# WK-03 machine evidence runner. Source code or a passing exit is not a Human acceptance.
set -Eeuo pipefail

ROOT="$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
CRATE="$ROOT/crates/hyagent-wk03"
# Every run gets a fresh evidence directory. Reusing a previous run's
# logs could combine different source SHAs and make a failure appear valid.
if [ -n "${WK03_EVIDENCE_DIR:-}" ]; then
  EVIDENCE="$WK03_EVIDENCE_DIR"
  if [ -e "$EVIDENCE" ] || [ -L "$EVIDENCE" ]; then
    printf 'WK03 refuses to reuse evidence directory: %s\n' "$EVIDENCE" >&2
    exit 27
  fi
  ( umask 077; mkdir -- "$EVIDENCE" ) || exit 27
else
  EVIDENCE="$(mktemp -d "${TMPDIR:-/tmp}/hyagent-wk03-linux.XXXXXXXX")"
fi
RESULT="$EVIDENCE/results.tsv"
printf 'step\texit_code\tlog\n' > "$RESULT"
STATUS="NOT_RUN"
SOURCE_SHA="$(git -C "$ROOT" rev-parse HEAD)"
END_SHA="$SOURCE_SHA"
LOCK_STATUS="UNDETERMINED"

finish() {
  local rc=$?
  END_SHA="$(git -C "$ROOT" rev-parse HEAD 2>/dev/null || echo UNKNOWN)"
  {
    printf 'source_sha=%s\n' "$SOURCE_SHA"
    printf 'end_sha=%s\n' "$END_SHA"
    printf 'status=%s\n' "$STATUS"
    printf 'lockfile_status=%s\n' "$LOCK_STATUS"
    printf 'exit_code=%s\n' "$rc"
    printf 'evidence_directory=%s\n' "$EVIDENCE"
  } > "$EVIDENCE/summary.txt"
  printf '\nWK03 status=%s exit=%s evidence=%s\n' "$STATUS" "$rc" "$EVIDENCE"
}
trap finish EXIT

{
  date -u '+utc_start=%Y-%m-%dT%H:%M:%SZ'
  printf 'source_sha=%s\n' "$SOURCE_SHA"
  uname -a
  git -C "$ROOT" status --porcelain --untracked-files=all -- crates/hyagent-wk03
  if command -v rustc >/dev/null; then rustc -Vv; else echo rustc=ABSENT; fi
  if command -v cargo >/dev/null; then cargo -V; else echo cargo=ABSENT; fi
  if command -v sqlite3 >/dev/null; then sqlite3 --version; else echo sqlite3_cli=ABSENT_BUNDLED_SQLITE_UNVERIFIED; fi
} > "$EVIDENCE/environment.txt" 2>&1

if ! command -v rustc >/dev/null || ! command -v cargo >/dev/null; then
  STATUS="BLOCKED_TOOLCHAIN_ABSENT"
  exit 21
fi
if ! git -C "$ROOT" status --porcelain --untracked-files=all -- crates/hyagent-wk03 > "$EVIDENCE/worktree_before.txt"; then
  STATUS="BLOCKED_SOURCE_STATUS_UNAVAILABLE"
  exit 26
fi
if [ -s "$EVIDENCE/worktree_before.txt" ]; then
  STATUS="BLOCKED_DIRTY_WK03_SOURCE"
  exit 22
fi
cd "$CRATE"

run() {
  local label="$1"
  shift
  local code=0
  "$@" > "$EVIDENCE/$label.log" 2>&1 || code=$?
  printf '%s\t%s\t%s\n' "$label" "$code" "$label.log" >> "$RESULT"
  if [ "$code" -ne 0 ]; then
    STATUS="FAILED_$label"
    return "$code"
  fi
}
# Once dependencies are available, always attempt each independent check,
# even when format fails. Aggregate all real command failures at the end so
# a single machine run captures compile, test and lint evidence too.
failed_steps=""
run_check() {
  local label="$1"
  if run "$@"; then
    return 0
  else
    local code=$?
    failed_steps="${failed_steps:+$failed_steps,}$label:$code"
    return 0
  fi
}

if [ ! -f Cargo.lock ]; then
  LOCK_STATUS="PROVISIONAL_NOT_COMMITTED"
  run generate_lockfile cargo generate-lockfile
else
  LOCK_STATUS="PRESENT"
fi
# A lockfile that was generated after HEAD was recorded is not a controlled
# committed dependency baseline. This run may diagnose failures, but cannot
# qualify as final release/merge evidence.
if ! git -C "$ROOT" ls-files --error-unmatch crates/hyagent-wk03/Cargo.lock >/dev/null 2>&1; then
  LOCK_STATUS="PROVISIONAL_NOT_COMMITTED"
fi

# Record the exact resolved dependency graph for later SBOM/license review.
# This is evidence for review, not a completed license approval.
run metadata cargo metadata --locked --format-version 1
run_check format cargo fmt --all -- --check
run_check compile cargo check --all-targets --locked
run_check tests cargo test --all-targets --locked
run_check clippy cargo clippy --all-targets --locked -- -D warnings

if [ -n "$failed_steps" ]; then
  printf '%s\n' "$failed_steps" > "$EVIDENCE/failed_steps.txt"
  STATUS="FAILED_MACHINE_COMMANDS"
  exit 28
fi

if [ "$(git -C "$ROOT" rev-parse HEAD)" != "$SOURCE_SHA" ]; then
  STATUS="BLOCKED_SHA_CHANGED_DURING_RUN"
  exit 23
fi
if [ "$LOCK_STATUS" != "PRESENT" ]; then
  STATUS="PROVISIONAL_PASS_LOCKFILE_NOT_COMMITTED_NOT_ACCEPTED"
  exit 24
fi
if ! git -C "$ROOT" status --porcelain --untracked-files=all -- crates/hyagent-wk03 > "$EVIDENCE/worktree_after.txt"; then
  STATUS="BLOCKED_SOURCE_STATUS_UNAVAILABLE"
  exit 26
fi
if [ -s "$EVIDENCE/worktree_after.txt" ]; then
  STATUS="PROVISIONAL_PASS_SOURCE_DIRTY_NOT_ACCEPTED"
  exit 25
fi
STATUS="MACHINE_COMMANDS_EXIT_ZERO_PENDING_INDEPENDENT_REVIEW"
