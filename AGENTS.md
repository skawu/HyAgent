# HyAgent Workspace Contract

This repository is the first HyAgent self-hosting workspace.

## Bootstrap rule

Any HyAgent/Owner/Executor that works in this workspace MUST begin from this file and the `.agents/` workspace facts before relying on conversational context.

## Source-of-truth boundaries

- `AGENTS.md` defines stable workspace entry rules and guardrails.
- `.agents/` is the canonical HyAgent workspace fact and governance root.
- `docs/` contains derived product/engineering artifacts unless an artifact explicitly declares otherwise.
- Conversation is an interaction channel and evidence source; it is not the requirement system or workspace source of truth.

## Requirement capture order

For Human product/requirement statements:

1. Persist the raw Human statement as Requirement Evidence under `.agents/requirements/evidence/`.
2. Preserve provenance and chronology; never silently rewrite prior Human evidence.
3. Keep Owner interpretation/analysis separate from Human raw evidence.
4. Only after evidence capture may Requirements Analysis, Product Requirement, Product Design, Architecture, implementation, and validation be derived.
5. Human correction/supersession creates new evidence and an explicit relationship; it does not erase history.

## Validation execution policy

- **Local build and local test are the default machine-validation path.** Engineering work must not implicitly depend on GitHub Actions, GitLab CI, hosted runners, self-hosted runners, or another workflow pipeline.
- Missing, disabled, failing, or unconfigured workflow infrastructure is not an implementation blocker when the required validation can be performed locally.
- A workflow/CI pipeline may be used only when the Human explicitly requests workflow-based validation. Before relying on it, the Owner must discuss and design the pipeline jobs with the Human.
- Do not create, repair, enable, require, or wait for workflow/runner infrastructure merely to obtain ordinary build/test evidence unless the Human has explicitly authorized that workflow path.
- Local machine PASS is machine Evidence only. It does not replace semantic validation, Requirement Realization, Owner Review, Human Authority, or Engineering Acceptance where those gates apply.

Canonical Human Evidence: `HRE-20260928-027`.

## Executor dispatch / handoff policy

- When work requires a local Executor and an authorized direct cross-Agent/local-Agent dispatch channel is available, the Owner should dispatch directly rather than making the Human relay ordinary Agent messages.
- When the current environment genuinely cannot invoke that Executor, the Owner must explicitly state that boundary and provide **one self-contained, copy/paste-ready Human forwarding packet**. Do not say only “let the local Agent continue”.
- The packet must include: repository/workspace, authoritative Issue/PR, target branch/worktree, current goal, allowed scope, forbidden scope, exact local actions/commands, required Evidence, stop conditions, and exact result format to return.
- Before using Human forwarding, the Owner must complete all work that can be done in its own environment. Human forwarding is a capability fallback, not a way to offload Owner analysis, planning, review, or integration.
- Once the Human confirms that the packet has been transferred, the Owner must treat the local work as **DISPATCHED / WAITING EXECUTOR EVIDENCE**, not repeatedly ask the Human to re-transfer or press “continue”.
- After Executor output returns, the Owner resumes synthesis, review, acceptance/rework, and next-step dispatch; Human is not responsible for manually reconciling Executor results.

Canonical Human Evidence: `HRE-20260928-028`.

## Current self-hosting constraint

HyAgent is being designed using its own ADS/HyAgent operating model. Until the executable HyAgent product can enforce this contract automatically, the responsible Owner must enforce it through repository-backed facts and reviewable changes.

Do not invent additional `.agents` schema merely for convenience. Extend the workspace structure only when product requirements or validated operating needs justify it.
