# HyAgent 技术选型

> 当前阶段：**Technology Selection V3 — Human PASS / Current Accepted Baseline**  
> 产品评审：Requirements V4 / Product Design V5 — PASS  
> 架构评审：Internal Architecture V3 — PASS  
> 详细设计评审：Detailed Design V2 — PASS  
> 技术评审：Technology Selection V3 — PASS  
> 历史技术基线：Technology Selection V2 — historical accepted  
> Implementation：**WBS V2 delta replan ACTIVE**

技术选型继续遵循两条证据链：

1. **由内向外**：current 产品 / 架构 / 详细设计决定技术必须满足什么；
2. **由外向内**：主流产品、开放标准、官方 SDK、成熟框架决定哪些机制不应重复自研。

核心方法：

`current semantic baseline → historical technology applicability → external freshness → RETAIN/EXTEND/REWORK/RETIRE → Proof Plan → Human Technology Gate → Implementation delta replan`

## 当前 V3 基线

| 文档 | 用途 |
|---|---|
| `technology-selection-v3-delta-impact-analysis.md` | V2 → V3 applicability / invalidation |
| `technology-selection-v3.md` | **当前已接受技术基线** |
| `technology-validation-plan-v3.md` | TP-01..TP-26 Proof Plan |
| `technology-traceability-v3.json` | Detailed Design V2 11/11 delta contracts 技术追踪 |
| `technology-ecosystem-refresh-20260928.md` | 当前外部生态 freshness |
| `technology-gate-v3.md` | Owner PASS / Human PASS |
| `.agents/decisions/technology/HYDEC-20260928-006-human-technology-selection-gate-pass-v3.md` | Human 决策事实 |

## V3 核心判断

> **不换主干，补齐系统执行纪律。**

继续保留：

- Qt 6.8 LTS + C++20 + QML Product Workbench；
- Go 1.27.x `hyagentd`；
- SQLite + WAL + FTS5 + content-addressed objects；
- Protobuf + gRPC local typed IPC；
- official Model Provider Go SDK；
- official MCP Go SDK；
- optional A2A external-agent adapter；
- Git / worktree / LSP / DAP / Playwright；
- Team Server Go + PostgreSQL；
- Vue 3 + TypeScript；
- OIDC/OAuth2 + OpenTelemetry；
- OCI/ORAS + Sigstore/Cosign；
- Temporal threshold-based optional adoption。

V3 新增强制技术责任：

- Goal Contract durable facts；
- deterministic Admission / Drift Guard；
- Blocking Boundary / Allowed Work Set；
- Requirement Realization index；
- Relationship / Responsibility fail-closed；
- Deferred Work；
- Engineering Solution Candidate / Evaluation；
- Managed Resource / Resource Attribution / Resource Governor；
- Provider Runtime Binding；
- Feedback Impact Reconciliation。

## 外部生态刷新

2026-09-28 freshness check 未推翻主干：

- Qt 6.8 LTS 仍有效；
- Go 1.27 line 当前有效；
- Provider official Go SDK 路线继续成立；
- MCP official Go SDK 已支持 2026-07-28，V3 Proof 必须覆盖新 lifecycle/negotiation，并避免依赖 deprecated roots/sampling/logging；
- A2A 1.0 + official Go SDK maturity 风险下降，但仍保持 optional external interoperability。

## Implementation 状态

Technology Gate 已 PASS，因此 #86 不再处于“等待 Technology Gate”的全局 HOLD。

但 Human PASS 不会自动让历史实现继续：现有代码 / PR #94 / Evidence 全部保留，必须先经过 WBS V2 delta replan 与 #87 V3 delta review。

当前主线：

`Accepted Product V5 → Accepted Architecture V3 → Accepted Detailed Design V2 → Accepted Technology V3 → WBS V2 Delta Replan → Phase 0 TP-01..TP-26 → MVS`

当前已知基础设施阻断 #95 仍有效：GitHub Actions job 未获得 runner，`steps=[] / runner_id=0` 不能被解释为代码测试 FAIL 或 PASS。该阻断只收缩依赖真实 Execution Evidence 的 Allowed Work Set，不应让不依赖 runner 的设计、治理和资料验证全部停机。