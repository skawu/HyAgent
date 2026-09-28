# HyAgent Qt License Policy Decision Gate V1

> Source：`../technology/qt-6.8-license-lts-supply-chain-precheck-v1.md`  
> Scope：#92 / TP-20  
> Human Decision：**1 / Commercial Qt — ACCEPTED 2026-09-28**  
> Decision Fact：`.agents/decisions/technology/HYDEC-20260928-007-qt-commercial-license-maintenance-route.md`

## Accepted Decision

选择 **Qt Commercial** 作为 HyAgent Desktop 正式开发/发布许可主线。

结果：

- 以 Qt 6.8 commercial LTS patch line 为当前维护基线；
- 归档实际 developer/build entitlement；
- 后续 #92 聚焦真实 packaging、SBOM、notices、patch intake 和 next-LTS migration；
- 若公司当前尚无对应 entitlement，则采购/授权成为 release-readiness blocker，但不改变已接受的技术主线；
- 最终商业发布仍需要公司许可/法务 Evidence，本决策不替代法律意见或授权证明。

Human Evidence：`.agents/requirements/evidence/HRE-20260928-026-human-qt-commercial-policy-decision.md`。

## Superseded Options

### 2 — LGPLv3 Community Route

未选择。保留为历史候选，不作为当前 HyAgent Desktop 发布路线。

### 3 — HOLD / Legal Review

未选择。只有后续真实许可/法务 Evidence 触发冲突时才重新进入 Human Decision。

## Remaining TP-20 Gate

许可路线已决策，但 TP-20 最终 PASS 仍需结合 #91 的真实 Desktop packaging/runtime file list，完成 entitlement、SBOM、notices、patch intake 与供应链 Evidence。
