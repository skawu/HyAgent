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
