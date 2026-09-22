# ADR-0001 — Design First, Migration Second

- Status: Proposed for Design Baseline
- Date: 2026-09-22
- Decision source: Human Owner / ADS #14

## Context

ADS originated inside Huayan and currently has substantial source implementation, rules, schemas, tests and execution mechanisms there.

The initial standalone roadmap treated Huayan -> ADS extraction as an early primary objective. This creates a structural risk: migration work can accidentally promote Huayan-specific, historical or still-candidate behavior into the Standalone ADS target architecture simply because that code already exists.

The risk became concrete when accepted Owner-centric bounded execution and a still-candidate Worker Assignment Loop were temporarily conflated during standalone planning.

## Decision

ADS / HyAgent development adopts the following order:

```text
System Design
-> Design Review / Design Gate
-> Capability Map
-> Usable Slice + Technical Wave
-> Migration Mapping
-> WBS / Atomic Tasks
-> Implementation
-> Conformance / Acceptance
```

Huayan source is treated as:

- provenance source；
- implementation evidence；
- reference consumer；
- candidate reuse source。

It is **not** the target design authority.

M1 Core Extraction remains HOLD until the ADS #14 Design Baseline passes its Design Gate.

## Migration disposition

Every Huayan source object must be classified against the target design as one of:

- `REUSE_EXACT`
- `ADAPT_TO_TARGET`
- `REWRITE_FROM_CONTRACT`
- `PROJECT_SPECIFIC`
- `PROVIDER_SPECIFIC`
- `REFERENCE_ONLY`
- `RETIRE_REJECT`

No object is migrated merely because it exists in the source implementation.

## Consequences

Positive:

- prevents accidental Huayan coupling；
- separates accepted/candidate/historical semantics；
- makes migration measurable against an explicit target；
- allows rewrite where the historical implementation is architecturally wrong；
- gives HyAgent a coherent long-term architecture before implementation pressure fragments it。

Cost:

- migration starts later；
- some M0 manifest work must be reclassified after design freeze；
- existing Baseline Draft documents require reconciliation/supersession。

## Supersession impact

The following remain useful design inputs but no longer independently authorize migration sequencing:

- `docs/product/business-functional-design.md`
- `docs/architecture/technical-architecture.md`
- `docs/roadmap/ads-stage-scope-and-migration.md`
- ADS #2 migration-first ordering。

ADS #10 remains compatible: **system design complete, implementation by usable vertical slices**.
