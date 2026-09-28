# `.agents` — HyAgent Workspace Facts

`.agents/` is the canonical machine-manageable fact and governance root for this HyAgent workspace.

This repository is dogfooding the HyAgent workspace model while HyAgent itself is still under design. Keep the bootstrap intentionally small: prove semantics through real work before expanding the schema.

## Current canonical areas

- `requirements/evidence/` — raw Human Requirement Evidence and provenance captured before analysis.
- `requirements/analysis/` — Owner Requirements Analysis derived from Evidence. This area may synthesize, reconcile, classify, and assess current product intent, but MUST NOT rewrite or replace raw Human Evidence.
- `decisions/product/` — accepted Human/Product Authority decisions that change the active product/engineering mainline. Decision records MUST point back to their supporting Evidence and MUST NOT replace raw Human Evidence.
- `decisions/architecture/` — accepted Human/Architecture Authority decisions that establish or change the active Internal Architecture baseline. Decision records MUST point back to Human Evidence and must not silently imply Technology Selection.

Additional areas such as goals, reviews, execution, validation, delivery, and learning may be introduced only when their product semantics are sufficiently clear through requirements discussion and self-hosting evidence.

## Mandatory distinction

Raw Human Evidence != Owner Analysis != Product Requirement != Product Design != Internal Architecture != Accepted Decision.

A conversation may produce evidence, but the conversation itself is not the persistent fact model.

## Current accepted baselines

Human Product Gate and Human Architecture Gate have both passed for the current direction.

### Product

- Target Product Requirements：`docs/product/hyagent-product-requirements-v3.md`
- Target Product Design：`docs/product/hyagent-product-design-v4.md`
- Requirement → Product Design mapping：`docs/product/requirements/target-requirements-product-design-map-v3.json`
- Product Gate Decision：`decisions/product/HYDEC-20260928-001-human-product-gate-pass-v3-v4.md`

### Architecture

- Internal Architecture：`docs/architecture/hyagent-internal-architecture-v2.md`
- Architecture Traceability：`docs/architecture/architecture-v2-requirements-traceability.json`
- Architecture Reference Cases：`docs/architecture/architecture-v2-reference-cases.md`
- Architecture Gate：`docs/architecture/architecture-gate-v2.md`
- Architecture Gate Decision：`decisions/architecture/HYDEC-20260928-001-human-architecture-gate-pass-v2.md`

## Current mainline

`Requirement Evidence → Requirements Analysis → Accepted Target Product Requirements → Accepted Target Product Design → Accepted Internal Architecture V2 → Detailed Design`

Detailed Design is now ACTIVE / allowed to proceed. Technology Selection remains HOLD until Detailed Design stabilizes the required contracts, data/state semantics and runtime constraints. Implementation WBS remains HOLD until Technology Selection and its preceding design work are complete.
