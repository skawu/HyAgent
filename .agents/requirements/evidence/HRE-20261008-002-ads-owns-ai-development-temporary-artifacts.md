# HRE-20261008-002 — ADS Ownership of AI Development Temporary Artifacts

- Evidence ID: `HRE-20261008-002`
- Date: 2026-10-08
- Type: Human Requirement Correction / ADS Engineering Governance
- Status: CAPTURED — interpretation and design follow separately
- Source: Human follow-up in HyAgent conversation, 2026-10-08
- Relationship: **CLARIFIES / SUPERSEDES THE EARLIER OWNER INTERPRETATION** attached to HRE-20261008-001 and Issue #126, **NOT** the raw Human input in HRE-20261008-001. Earlier raw evidence remains immutable.

## Raw Human Input (verbatim)

> 两个问题，git管理的是项目代码，ADS管的是AI开发，AI开发产生的临时文件应该由ADS规范进行管理，存放位置要在工作区划分专门的目录，并及时清理，如果需要持续使用可暂时保留，如果长期使用需评估是否内置于HyAgent中，我觉得这才是解决问题的思路

## Evidence Boundary

This record captures Human intent, not an implementation approval for unrelated file deletion or automatic promotion of all scripts into HyAgent. Project code remains Git-managed; governance of AI-development scratch artifacts belongs to ADS. The location/retention/promotion rules must be designed and validated against existing workspace authority and ownership boundaries before implementation.
