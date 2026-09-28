# `.agents` — HyAgent Workspace Facts

`.agents/` is the canonical machine-manageable fact and governance root for this HyAgent workspace.

This repository is dogfooding the HyAgent workspace model while HyAgent itself is still under design. Keep the bootstrap intentionally small: prove semantics through real work before expanding the schema.

## Current canonical areas

- `requirements/evidence/` — raw Human Requirement Evidence and provenance captured before analysis.
- `requirements/analysis/` — Owner Requirements Analysis derived from Evidence. This area may synthesize, reconcile, classify, and assess current product intent, but MUST NOT rewrite or replace raw Human Evidence.

Additional areas such as decisions, goals, reviews, execution, validation, delivery, and learning may be introduced only when their product semantics are sufficiently clear through requirements discussion and self-hosting evidence.

## Mandatory distinction

Raw Human Evidence != Owner Analysis != Product Requirement != Product Design.

A conversation may produce evidence, but the conversation itself is not the persistent fact model.

## Current analysis baseline

`requirements/analysis/hyagent-level1-product-model-convergence-v1.md` is the current一级产品模型收敛分析基线. It is a derived Owner analysis, not a Human Evidence record and not yet the formal Target Product Requirements or Product Design baseline.
