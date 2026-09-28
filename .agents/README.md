# `.agents` — HyAgent Workspace Facts

`.agents/` is the canonical machine-manageable fact and governance root for this HyAgent workspace.

This repository is dogfooding the HyAgent workspace model while HyAgent itself is still under design. Keep the bootstrap intentionally small: prove semantics through real work before expanding the schema.

## Current canonical areas

- `requirements/evidence/` — raw Human Requirement Evidence and provenance captured before analysis.
- `requirements/analysis/` — Owner Requirements Analysis derived from Evidence. This area may synthesize, reconcile, classify, and assess current product intent, but MUST NOT rewrite or replace raw Human Evidence.
- `decisions/product/` — accepted Human/Product Authority decisions that change the active product/engineering mainline. Decision records MUST point back to their supporting Evidence and MUST NOT replace raw Human Evidence.

Additional areas such as goals, reviews, execution, validation, delivery, and learning may be introduced only when their product semantics are sufficiently clear through requirements discussion and self-hosting evidence.

## Mandatory distinction

Raw Human Evidence != Owner Analysis != Product Requirement != Product Design != Accepted Decision.

A conversation may produce evidence, but the conversation itself is not the persistent fact model.

## Current product baseline

Human Product Gate has passed for the current product direction.

- Target Product Requirements：`docs/product/hyagent-product-requirements-v3.md`
- Target Product Design：`docs/product/hyagent-product-design-v4.md`
- Requirement → Product Design mapping：`docs/product/requirements/target-requirements-product-design-map-v3.json`
- Product Gate Decision：`decisions/product/HYDEC-20260928-001-human-product-gate-pass-v3-v4.md`

## Current mainline

`Requirement Evidence → Requirements Analysis → Accepted Target Product Requirements → Accepted Target Product Design → Internal Technical Architecture`

Internal Technical Architecture is now ACTIVE / allowed to proceed. Technology Selection, Detailed Design and Implementation WBS remain HOLD until their preceding gates are satisfied.
