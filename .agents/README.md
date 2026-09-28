# `.agents` — HyAgent Workspace Facts

`.agents/` is the canonical machine-manageable fact and governance root for this HyAgent workspace.

This repository is dogfooding the HyAgent workspace model while HyAgent itself is still under design. Keep the bootstrap intentionally small: prove semantics through real work before expanding the schema.

## Current canonical areas

- `requirements/evidence/` — raw Human Requirement Evidence and provenance captured before analysis.
- `requirements/analysis/` — Owner Requirements Analysis derived from Evidence. This area may synthesize, reconcile, classify, and assess current product intent, but MUST NOT rewrite or replace raw Human Evidence.
- `decisions/product/` — accepted Human/Product Authority decisions that change the active product/engineering mainline. Decision records MUST point back to their supporting Evidence and MUST NOT replace raw Human Evidence.
- `decisions/architecture/` — accepted Human/Architecture Authority decisions that establish or change the active Internal Architecture baseline. Decision records MUST point back to Human Evidence and must not silently imply Technology Selection.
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

### Architecture

- Internal Architecture：`docs/architecture/hyagent-internal-architecture-v2.md`
- Architecture Gate Decision：`decisions/architecture/HYDEC-20260928-001-human-architecture-gate-pass-v2.md`

### Detailed Design

- Detailed Design：`docs/design/hyagent-detailed-design-v1.md`
- Detailed Design Gate：PASS
- Human Evidence：`requirements/evidence/HRE-20260928-007-human-detailed-design-gate-pass-v1.md`

## Current Technology mainline

Technology Selection V1 was an inside-out candidate derived from accepted Product / Architecture / Detailed Design. Human correction `HRE-20260928-008` identified a missing outside-in ecosystem benchmark and Build/Reuse analysis.

Therefore current Technology state is:

- Technology Gate：**REWORK / EXTERNAL BENCHMARK REQUIRED**
- Implementation WBS：**HOLD**
- Current entry：`docs/technology/README.md`
- External benchmark：`docs/technology/technology-ecosystem-benchmark-v1.md`
- Selection criteria：`docs/technology/technology-selection-criteria-v2.md`
- Reuse boundary：`docs/technology/technology-reuse-boundary-v1.md`
- Model / MCP benchmark：`docs/technology/model-mcp-integration-benchmark-v1.md`

Current mainline:

`Accepted Detailed Design V1 → External Ecosystem Benchmark → Technology Selection V2 → Human Technology Gate → Implementation WBS`

Technology Selection MUST NOT proceed as a closed HyAgent-only exercise. Mainstream protocols, official provider SDKs, agent runtimes, IDE protocols and mature infrastructure must be benchmarked before deciding BUILD / REUSE / ADAPT / RETIRE.
