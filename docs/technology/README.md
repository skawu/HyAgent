# HyAgent 技术选型

> 当前阶段：**Technology Selection V3 — Human PASS / Current Accepted Baseline**  
> 产品评审：Requirements V4 / Product Design V5 — PASS  
> 架构评审：Internal Architecture V3 — PASS  
> 详细设计评审：Detailed Design V2 — PASS  
> 技术评审：Technology Selection V3 — PASS  
> 历史技术基线：Technology Selection V2 — historical accepted  
> Implementation：**#87 ENGINEERING ACCEPTED / INTEGRATED**（PR #118 已合并，merge `8e630c5`）；HyAgent 产品实现 **HOLD**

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

Qt Desktop 的 Commercial 路线（`HRE-20260928-026`）已被 2026-10-09 的 Human 决策取代：**禁止 Commercial Qt**，改走 OSS LGPLv3 合规（`HRE-20261009-001` / `HYDEC-20261009-001`）；V1 Workbench 本身采用 Vue 3 + Wails v2（`HYDEC-20261010-002`）。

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

- Qt 6.8 LTS 仍有效；当时记录的 Commercial Qt 路线已由 2026-10-09 的 Human 决策否决（禁止 Commercial Qt，改走 OSS LGPLv3）；
- Go 1.27 line 当前有效；
- Provider official Go SDK 路线继续成立；
- MCP official Go SDK 已支持 2026-07-28，V3 Proof 必须覆盖新 lifecycle/negotiation，并避免依赖 deprecated roots/sampling/logging；
- A2A 1.0 + official Go SDK maturity 风险下降，但仍保持 optional external interoperability。

## Validation Execution Policy

Human Evidence `HRE-20260928-027`：

- 默认 Machine Validation 使用**本地构建 + 本地测试**；
- workflow/CI/runner 不属于默认技术验证依赖；
- workflow 只有 Human 明确要求后，先沟通并设计 pipeline jobs，再进入授权执行路径；
- Evidence Requirement 与 Execution Transport 必须分离；
- Local PASS 仍不自动等于 Engineering Acceptance。

## Implementation 状态

Technology Gate 已 PASS，因此 #86 不再处于“等待 Technology Gate”的全局 HOLD。

现有代码 / Evidence 全部保留（原 PR #94 已 superseded 关闭；集成 PR 为 #110），并已完成 WBS V2 delta replan 与 #87 V3 delta review。

当前主线：

`Accepted Product V5 → Accepted Architecture V3 → Accepted Detailed Design V2 → Accepted Technology V3 → WBS V2 → #87 local proof → Phase 0 TP-01..TP-26 → MVS`

历史 #95 GitHub Actions runner blocker 已按 Human policy 退休并关闭。当前 #87 的真实本地 Go 1.27.x build/test Evidence 已取得并完成 Engineering Acceptance；集成由 PR #110（clean stacked）承接。不得因为 workflow 状态停止主线，也不得用静态 Review 伪造执行 PASS。
