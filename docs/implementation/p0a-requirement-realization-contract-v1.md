# P0A Requirement Realization Implementation Contract V1

> WBS V2：P0A-03  
> Technology Proof：TP-23  
> 状态：READY AS IMPLEMENTATION CONTRACT / BLOCKED BY FACTSTORE + GOAL GUARD

## Goal

让 Current Requirement 不再只存在于文档，而能查询其如何被系统保证、验证和验收。

Canonical chain：

`Requirement → Mechanism → Evidence → Validation → Acceptance`

## Minimum Mechanism Types

- `DETERMINISTIC_ENFORCEMENT`
- `OWNER_REVIEW`
- `RUNTIME_EVIDENCE_VALIDATION`

## Required Properties

每条 realization 至少记录：

- requirement stable identity / revision；
- mechanism type + implementation reference；
- evidence requirement；
- produced evidence references；
- validation claim/result；
- acceptance authority/result；
- current/superseded state；
- provenance。

## Invariants

- commit != realization；
- test exists != test passed；
- Result != Acceptance；
- superseded Requirement 不得继续投影为 current realization；
- Evidence 缺失时不能生成 PASS；
- Human acceptance 与 Engineering acceptance 分层。

## TP-23 Minimum Proof

选择至少三条 P0 Requirement：

1. deterministic enforcement；
2. Owner review；
3. runtime Evidence validation。

三条都必须从 Requirement 查询到最终 Acceptance，并能在 crash/restart 后恢复。

## Stop Condition

三类 Requirement 的 traceability proof PASS 即停止，不在本 item 内实现通用 ALM/requirements-management product。