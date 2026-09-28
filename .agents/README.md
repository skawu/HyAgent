# `.agents` — HyAgent Workspace Facts

`.agents/` is the canonical machine-manageable fact and governance root for this HyAgent workspace.

This repository is dogfooding the HyAgent workspace model while HyAgent itself is still under design. Keep the bootstrap intentionally small: prove semantics through real work before expanding the schema.

## Current canonical areas

- `requirements/evidence/` — raw Human Requirement Evidence and provenance captured before analysis.
- `requirements/analysis/` — Owner Requirements Analysis derived from Evidence. This area may synthesize, reconcile, classify, and assess current product intent, but MUST NOT rewrite or replace raw Human Evidence.
- `decisions/product/` — accepted Human/Product Authority decisions that change the active product/engineering mainline.
- `decisions/architecture/` — accepted Human/Architecture Authority decisions that establish or change the active Internal Architecture baseline.
- `decisions/design/` — accepted Human/Detailed-Design Authority decisions that establish object/state/contract baselines and unlock Technology Selection.

Decision records MUST point back to supporting Human Evidence and MUST NOT silently imply acceptance of downstream stages.

Additional areas such as goals, reviews, execution, validation, delivery, learning, and technology decisions may be introduced only when their semantics are sufficiently clear and exercised by real work.

## Mandatory distinction

Raw Human Evidence != Owner Analysis != Product Requirement != Product Design != Internal Architecture != Detailed Design != Technology Selection != Accepted Decision.

A conversation may produce evidence, but the conversation itself is not the persistent fact model.

## Current accepted baselines

### Product

- Target Product Requirements：`docs/product/hyagent-product-requirements-v3.md`
- Target Product Design：`docs/product/hyagent-product-design-v4.md`
- Product Gate Decision：`decisions/product/HYDEC-20260928-001-human-product-gate-pass-v3-v4.md`

### Architecture

- Internal Architecture：`docs/architecture/hyagent-internal-architecture-v2.md`
- Architecture Gate：`docs/architecture/architecture-gate-v2.md`
- Architecture Gate Decision：`decisions/architecture/HYDEC-20260928-001-human-architecture-gate-pass-v2.md`

### Detailed Design

- Detailed Design：`docs/design/hyagent-detailed-design-v1.md`
- Detailed Design Gate：`docs/design/detailed-design-gate-v1.md`
- Detailed Design Decision：`decisions/design/HYDEC-20260928-003-human-detailed-design-gate-pass-v1.md`
- Supporting contracts：`docs/design/semantic-fact-product-model-v1.md`、`goal-delivery-ads-runtime-v1.md`、`capability-model-execution-v1.md`、`collaboration-authority-v1.md`、`evidence-acceptance-learning-v1.md`

## Current mainline

`Requirement Evidence → Requirements Analysis → Accepted Product → Accepted Architecture V2 → Accepted Detailed Design V1 → Technology Selection`

Technology Selection is now ACTIVE / allowed to proceed. Implementation WBS remains HOLD until Technology Selection completes its Gate.
