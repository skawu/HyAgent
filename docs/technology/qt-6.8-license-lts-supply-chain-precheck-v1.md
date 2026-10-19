# HyAgent Qt 6.8 License / LTS / Supply Chain Precheck V1

> 对应：#92 / TP-20  
> 状态：**HISTORICAL PRECHECK / HUMAN OSS POLICY ACCEPTED 2026-10-09 / TP-20 NOT PASSED**  
> 日期：2026-09-28

**Current binding override:** Human 2026-10-09 explicitly prohibits Qt Commercial and adopts Qt open-source LGPLv3-compatible commercial-use route (`HRE-20261009-001`, `HYDEC-20261009-001`). Historical Owner recommendation below does **not** authorize Qt Commercial. Qt GRPC is GPLv3-only under Qt 6.8 OSS, so proprietary HyAgent Desktop must instead use upstream gRPC C++/Protobuf with Qt Quick/QML bridge. Open-source Qt DLL replacement, source availability, notices and audited packaging remain release gates. See `docs/implementation/qt-license-decision-gate-v1.md`.

## 1. 当前事实

Qt 6.8 是 5 年 LTS line。Qt 官方说明 Qt 6.8 从 2024-10 起维护到 2029-10。

2026-09-16 Qt 已发布 Commercial LTS Qt 6.8.9，包含约 660 项 bug fix、安全更新和其他改进；下一商业 LTS patch 6.8.10 计划 2026-12。

官方维护政策明确区分 Commercial LTS 与 Community Edition：商业 LTS 客户在维护期内直接获得 maintenance releases/security patches；Community Edition 需要更频繁升级或自行处理 patch/backport。

## 2. License 两条合法路线

### A. Commercial Qt

适合 proprietary desktop product，希望：

- 使用商业许可条款发布闭源产品；
- 获得 Qt 6.8 LTS maintenance/security patch；
- 使用 Qt 官方商业支持/Customer Portal/LTS repository；
- 降低 LGPL/GPL 合规操作复杂度。

Qt 官方 FAQ 明确：商业开发团队应为开发人员配置适用商业 developer license；商业许可与开源许可不能在同一产品开发路径中随意混用。

### B. Qt Community / LGPLv3（仅使用 LGPL-compatible modules）

技术上可用于闭源应用，但必须满足 LGPLv3 及 Qt 官方列出的义务，包括 relinking mechanism、license/acknowledgement、Qt source availability、对 Qt library modifications 的开放要求等；GPL-only module 不能被 proprietary application 当作 LGPL 模块使用。

该路线还意味着 Qt 6.8 商业 LTS patch 并非按商业客户方式直接提供，需要建立社区版本升级、安全补丁跟踪和合规流程。

## 3. HyAgent 推荐策略

Owner Recommendation：**Commercial Qt**。

原因不是“闭源就一定不能 LGPL”，而是 HyAgent 当前明确选择 Qt 6.8 LTS 作为专业桌面产品长期主线，并要求稳定安全维护、可审计供应链、跨平台安装与企业采用。Commercial Qt 与这些目标更一致，也避免后续在产品已经大量开发后再切换许可路径。

若公司明确已有 Qt Commercial 许可，应将实际 license entitlement / version access / CI build-server rights / developer seats 作为 Evidence 归档。

若公司选择 LGPL，则必须先建立正式 OSS compliance checklist，再扩大 Qt 产品代码基线。

## 4. Build / Link / Packaging Policy

最终策略需按 Human license choice 固化。

Commercial 路线：

- Qt 6.8.x commercial LTS patch pin；
- Qt libraries 与应用版本锁定；
- installer 携带必要 Qt runtime；
- third-party notices / SBOM 仍必须生成；
- Qt 自带 third-party dependencies 单独扫描，不因商业许可而忽略其 notices。

LGPL 路线：

- 默认动态链接优先；
- 必须提供用户可替换/relink Qt library 的合规机制；
- installer/notices/source-offer/relink instructions 纳入 release gate；
- 禁止无审查使用 GPL-only module；
- 静态链接只有在法务确认完整 LGPL relinking obligation 可满足后才允许。

## 5. Supply Chain

TP-20 最终至少记录：

- Qt exact version / patch provenance；
- Qt module license inventory；
- Qt third-party dependency inventory；
- SBOM；
- notices；
- CVE/security patch intake；
- installer runtime files；
- build-server / developer license entitlement（若 Commercial）；
- next LTS migration rehearsal。

## 6. Release Gate

当前只能给出 **PRECHECK PASS**，不能给最终 TP-20 PASS。

最终 PASS 需要：

1. Human/Company 明确选择 Commercial 或 LGPL 路线；
2. 若 Commercial，取得实际 entitlement Evidence；若 LGPL，取得 OSS compliance checklist / legal review Evidence；
3. #91 Desktop PoC 产出真实 packaging/runtime file list；
4. 生成 notices + SBOM；
5. 证明升级到当前受支持 Qt 6.8.x patch 的流程；
6. 定义下一 LTS line migration policy。

## 7. Sources

- Qt 6.8 support lifecycle: https://www.qt.io/blog/qt-6.5-reaches-end-of-support
- Qt Commercial LTS 6.8.9: https://www.qt.io/blog/commercial-lts-qt-6.8.9-released
- Qt maintenance periods: https://www.qt.io/development/qt-framework/maintenance-periods
- Qt licensing overview: https://www.qt.io/development/qt-framework/qt-licensing
- Qt Commercial licensing FAQ: https://www.qt.io/faq/qt-commercial-licensing
- Qt LGPL/GPL obligations: https://www.qt.io/development/open-source-lgpl-obligations
- Qt open-source download/obligations: https://www.qt.io/development/download-open-source

本文件是工程许可预检查，不替代公司法务或 Qt 官方商业授权确认。