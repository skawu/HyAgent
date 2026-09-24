# `.agents` — HyAgent Workspace Facts

`.agents/` is the canonical machine-manageable fact and governance root for this HyAgent workspace.

This repository is dogfooding the HyAgent workspace model while HyAgent itself is still under design. Keep the bootstrap intentionally small: prove semantics through real work before expanding the schema.

## Current canonical area

- `requirements/evidence/` — raw requirement evidence and provenance captured before analysis.

Additional areas such as analysis, decisions, goals, reviews, execution, validation, delivery, and learning may be introduced only when their product semantics are sufficiently clear through requirements discussion and self-hosting evidence.

## Mandatory distinction

Raw Human Evidence != Owner Analysis != Product Requirement != Product Design.

A conversation may produce evidence, but the conversation itself is not the persistent fact model.
