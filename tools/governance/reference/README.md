# `tools/governance/reference` - non-normative extracted material

> Status: REFERENCE / NOT PART OF THE CORE CONFORMANCE SET (Issue #116 Phase 2)

This directory holds migrated material that must NOT be treated as core authority:

- `runtime-dependent/` - tools that import the owner/executor runtime family
  (`native_v2*`, `_local_execution_bootstrap_impl`, executor host broker/launcher). That family
  is deliberately NOT activated in HyAgent (packet rule: migrated executor/bootstrap code is not
  authorization to start product runtime), so these tools cannot run standalone. They stay with
  the originating project until the executor binding is explicitly authorised.
- project-conformance suites - checkers whose pass/fail is defined by one project's asset ids,
  paths or scenarios rather than by registry-declared data:
  - `check_agent_root_contract.py` - seven originating-project root-contract anchor tables plus
    frozen rules/routes/scopes/skills tables (errors=131 against a tree that is not that project);
  - `check_agent_context.py` - scenarios pinned to route `ui.qml` and `apps/designer/**` paths;
  - `check_local_ai_tooling.py` - `REQUIRED_PROJECT_FILES` lists originating-project files.

To use any of these for another project they must first be re-authored so that the asset
universe and scenarios come from that project's registry data. Until then they are evidence,
not gates.
