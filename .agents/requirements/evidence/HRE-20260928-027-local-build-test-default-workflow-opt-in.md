# HRE-20260928-027 — Local Build/Test Default; Workflow Opt-In Only

- Evidence ID: `HRE-20260928-027`
- Date: 2026-09-28
- Type: Human Requirement / Governance Decision Evidence
- Status: ACTIVE

## Human Input

Human explicitly requires: do **not** rely on workflow/CI testing. This applies to current and future work. Unless the Human explicitly requests use of a workflow pipeline, validation must be based primarily on local build and local test. If a workflow pipeline is desired, first communicate with the Human and design the pipeline jobs before treating it as an execution or acceptance path.

## Accepted Meaning

1. Local build/test is the default machine-validation path for HyAgent development.
2. GitHub Actions, GitLab CI, hosted runners, self-hosted runners, or other workflow pipelines are **not** implicit prerequisites for Engineering Acceptance.
3. A missing/failing/unconfigured workflow does not block implementation or acceptance when equivalent required local evidence can be produced.
4. Workflow/CI may only become an active validation path after explicit Human instruction to use it and prior Human-facing discussion/design of the pipeline jobs.
5. Local machine PASS is still only machine evidence: semantic review, requirement realization, Owner Review and any required Human Authority remain separate acceptance gates.

## Derived Enforcement

This rule must be reflected in `AGENTS.md`, WBS execution policy, current Issues/PRs, and future execution packets. Existing #95 workflow-runner blocker is retired as not applicable to the accepted validation model.
