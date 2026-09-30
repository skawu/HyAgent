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
collection       622 tests collected, 43 collection errors
run (--continue-on-collection-errors)
                 275 failed, 343 passed, 3 skipped, 55 errors, 113 subtests passed
```

Neither number is a Phase 2/Phase 3 target: the corpus was migrated from the origin project and its
expectations belong to that project. The run is recorded so the boundary stays visible instead of being
hidden or averaged into a headline.

Collection-error taxonomy:

```text
origin-only runtime family, never migrated   native_v2*, executor_host_broker/launcher, owner_dispatcher,
                                            acceptance_decision, check_execution_contract,
                                            check_text_encoding, bootstrap_remote_main,
                                            _local_execution_bootstrap_impl   -> REFERENCE_ONLY
ownership-split path assumption              tests compute ROOT = parents[1] and expect the tool next to
                                            them (prepare_ready.py, prepare_ready_v2.py,
                                            check_local_workspace_authority.py) while those tools are Core
                                            -> harness artifact of the split, no gate impact
G3 relocation                                test imports `from agent_governance import
                                            work_control_v2_owner`; the module now lives in
                                            reference/runtime-dependent/  -> reference-side import to update
```

The harness conftest in this directory puts `tools/governance`, this directory and
`reference/runtime-dependent` on `sys.path`, so reference tests whose subject module *was* migrated can
still be collected. Fixing the remaining three categories would only cosmetically raise a number that is
deliberately not part of any PASS gate; it is recorded here as evidence rather than worked around.
