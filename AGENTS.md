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

## Current self-hosting constraint

HyAgent is being designed using its own ADS/HyAgent operating model. Until the executable HyAgent product can enforce this contract automatically, the responsible Owner must enforce it through repository-backed facts and reviewable changes.

Do not invent additional `.agents` schema merely for convenience. Extend the workspace structure only when product requirements or validated operating needs justify it.
