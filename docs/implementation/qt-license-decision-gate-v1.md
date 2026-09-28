# HyAgent Qt License Policy Decision Gate V1

> Source：`../technology/qt-6.8-license-lts-supply-chain-precheck-v1.md`  
> Scope：#92 / TP-20  
> Owner Recommendation：**1 / Commercial Qt**

## Decision

### 1 — Commercial Qt（推荐）

选择 Qt Commercial 作为 HyAgent Desktop 正式开发/发布许可主线。

结果：

- 以 Qt 6.8 commercial LTS patch line 为维护基线；
- 归档实际 developer/build entitlement；
- 后续 #92 聚焦 packaging、SBOM、notices、patch intake 和 next-LTS migration；
- 若公司当前尚无对应 entitlement，则采购/授权成为 release-readiness blocker，但不改变技术主线。

### 2 — LGPLv3 Community Route

允许 proprietary HyAgent Desktop 使用 LGPL-compatible Qt modules，但必须先建立并通过正式 OSS compliance gate：dynamic linking/relink mechanism、license/acknowledgement、Qt source availability、module license inventory、GPL-only exclusion、notices/SBOM、安全 patch 策略。

### 3 — HOLD / Legal Review

当前不选择许可路线；停止扩大 Qt Desktop 产品代码，先由公司法务/采购/Qt 官方授权渠道确认。

## Owner Recommendation

**1 / Commercial Qt**。

理由：HyAgent 已选择 Qt 6.8 LTS 作为长期专业桌面产品主线；Commercial Qt 对 LTS security/maintenance、闭源发布和企业供应链治理更直接。