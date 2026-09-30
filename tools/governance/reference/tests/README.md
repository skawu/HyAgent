# Reference test corpus (non-normative, excluded from the Phase 3 standalone gate)

> Ownership class: REFERENCE_CASE (Issue #116 P2-H1)

These tests were migrated from the Huayan-hosted ADS implementation. Their assertions depend on
that project's asset universe, route ids, rule documents, frozen source baselines or
owner/executor runtime family, which HyAgent deliberately does not own or activate.

They are kept as reference evidence and are **physically outside** `tools/governance/tests/`, so a
standalone Core run (`unittest discover -s tools/governance/tests`) cannot pick them up. They must
not be counted as Core conformance and must not be made green by re-importing origin expectations
into Core.

Reclassification rule used: a test is Core only if it exercises generic Core library/checker
behaviour through registry/profile inputs and its assertions contain no origin project ids, paths,
rule names, frozen hashes or route ids.

## G4 corpus run — measured state (not a gate)

Run from a HyAgent-only checkout (`PYTHONPATH=tools/governance`):

```text
collection (before the self-inflicted fixes)   622 tests collected, 43 collection errors
collection (after them, current)               657 tests collected, 41 collection errors
run (--continue-on-collection-errors)          275 failed, 343 passed, 3 skipped, 55 errors, 113 subtests passed
```

Neither number is a Phase 2/Phase 3 target: the corpus was migrated from the origin project and its
expectations belong to that project. The run is recorded so the boundary stays visible instead of being
hidden or averaged into a headline.

Collection-error taxonomy (corrected after the fixes; an earlier revision of this file described the
`prepare_ready*` case as a path artifact, which was wrong — those modules are simply not in this
repository):

```text
FIXED — self-inflicted by the ownership split / relocation
  check_local_workspace_authority   the checker is Core-owned; the reference test resolved it next to
                                    itself -> now resolves to tools/governance/  (collectable)
  work_control_v2_owner             module moved to reference/runtime-dependent/ while reference tests
                                    kept `from agent_governance import work_control_v2_owner` -> bare
                                    import (the harness conftest already exposes that directory)
  net effect                        +35 collectable tests, 2 fewer error files; the other files that
                                    imported work_control_v2_owner now fail later, on a never-migrated
                                    module, so they stay REFERENCE_ONLY

REMAINING — origin-only, cannot be resolved here (no path or import fix exists)
  never migrated into HyAgent        _local_execution_bootstrap_impl, acceptance_decision,
                                    bootstrap_remote_main, check_execution_contract, check_text_encoding,
                                    executor_host_broker, executor_host_launcher, native_v2,
                                    native_v2_continuation, native_v2_owner, native_v2_result,
                                    owner_dispatcher, owner_v2, self_discovery, self_discovery_core,
                                    validation_runner
  referenced but never present       prepare_ready.py, prepare_ready_v2.py (their two tests are the last
                                    FileNotFoundError pair)
  -> REFERENCE_ONLY. Resolving these means migrating the origin runtime family, which is out of scope
     for this migration (it is the #100/#93/#101 surface) and is deliberately not attempted.
```

The harness conftest in this directory puts `tools/governance`, this directory and
`reference/runtime-dependent` on `sys.path`, so reference tests whose subject module *was* migrated can
still be collected. The remaining errors only affect a number that is deliberately not part of any PASS
gate; they are recorded here as evidence rather than worked around.
