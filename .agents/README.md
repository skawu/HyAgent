# `.agents` — HyAgent Workspace Facts

`.agents/` is the canonical machine-manageable fact and governance root for this HyAgent workspace.

This repository is dogfooding the HyAgent workspace model while HyAgent itself is still under design. Keep the bootstrap intentionally small: prove semantics through real work before expanding the schema.

## Current canonical areas

- `requirements/evidence/` — raw Human Requirement Evidence and provenance captured before analysis.
- `requirements/analysis/` — Owner Requirements Analysis derived from Evidence. This area may synthesize, reconcile, classify, and assess current product intent, but MUST NOT rewrite or replace raw Human Evidence.
- `decisions/product/` — accepted Human/Product Authority decisions that change the active product/engineering mainline.
- `decisions/architecture/` — accepted Human/Architecture Authority decisions that establish or change the active Internal Architecture baseline.
- `decisions/design/` — accepted Human Detailed Design decisions that establish object/state/contract baselines before Technology Selection.

Additional areas such as goals, reviews, execution, validation, delivery, and learning may be introduced only when their product semantics are sufficiently clear through requirements discussion and self-hosting evidence.

## Mandatory distinction

Raw Human Evidence != Owner Analysis != Product Requirement != Product Design != Internal Architecture != Detailed Design != Technology Selection != Accepted Decision.

A conversation may produce evidence, but the conversation itself is not the persistent fact model.

## Current accepted baselines

### Product

- Target Product Requirements：`docs/product/hyagent-product-requirements-v3.md`
- Target Product Design：`docs/product/hyagent-product-design-v4.md`
- Product Gate Decision：`decisions/product/HYDEC-20260928-001-human-product-gate-pass-v3-v4.md`
- Product baseline amendment：`docs/product/solution-formation-discipline-v1.md`

### Architecture

- Internal Architecture：`docs/architecture/hyagent-internal-architecture-v2.md`
- Architecture Gate Decision：`decisions/architecture/HYDEC-20260928-001-human-architecture-gate-pass-v2.md`

### Detailed Design

- Detailed Design：`docs/design/hyagent-detailed-design-v1.md`
- Detailed Design Gate：PASS
- Human Evidence：`requirements/evidence/HRE-20260928-007-human-detailed-design-gate-pass-v1.md`

## Current Technology mainline

Human correction `HRE-20260928-008` identified that Technology Selection must not remain inside the HyAgent-only design space; `HRE-20260928-009/010` further established that HyAgent itself and future user-facing solution delivery must not jump from a requirement directly to a preferred implementation without impact-depth analysis, architecture where needed, explicit selection criteria, external benchmark and Human constraints.

Technology V1 was therefore returned to REWORK. External benchmarks have now produced Technology Selection V2.

Current state:

- Technology Selection V2：**PASS CANDIDATE / HUMAN GATE PENDING**
- Implementation WBS：**HOLD**
- Current entry：`docs/technology/README.md`
- Candidate：`docs/technology/technology-selection-v2.md`
- Gate：`docs/technology/technology-gate-v2.md`
- Proof Plan：`docs/technology/technology-validation-plan-v2.md`
- Selection Method：`docs/technology/technology-selection-criteria-v2.md`

Current mainline:

`Accepted Detailed Design V1 → Technology Selection V2 → Human Technology Gate → Implementation WBS / Phase 0 Technology Proof`

Stable technology principle:

> **Reuse mechanisms; own HyAgent semantics.** Mainstream standards, official provider SDKs, IDE protocols, MCP/A2A, artifact/signing and mature infrastructure are preferred unless they cannot preserve accepted HyAgent Product/Authority semantics.
