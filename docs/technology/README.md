# HyAgent 技术选型

> 当前阶段：**Technology Selection V2 — 候选通过 / 等待 Human 技术选型评审**  
> 产品评审：PASS  
> 架构评审：PASS  
> 详细设计评审：PASS  
> Human Corrections：`HRE-20260928-008` / `009` / `010` / `011`  
> Implementation WBS：**HOLD**

技术选型必须同时完成两条证据链：

1. **由内向外**：已接受的产品 / 架构 / 详细设计决定技术必须满足什么；
2. **由外向内**：主流产品、开放标准、官方 SDK、成熟框架决定哪些能力根本不应该 HyAgent 再造一次。

核心方法：

`需求 / 架构约束 → 外部生态基准 → 自研 / 复用 / 适配 / 退役 → 技术验证 → Human 技术选型评审`

说明：`BUILD / REUSE / ADAPT / RETIRE` 仅保留为机器枚举；Human-facing 文档和界面使用“自研 / 复用 / 适配 / 退役”。

## 当前 Human 技术选型评审入口

| 文档 | 用途 |
|---|---|
| `technology-selection-v2.md` | **当前技术候选基线** |
| `technology-gate-v2.md` | **当前 Human 技术选型评审；Owner = 候选通过** |
| `technology-validation-plan-v2.md` | Phase 0 TP-01..TP-20 技术验证 |
| `technology-selection-criteria-v2.md` | 当前选型方法与评审证据标准 |
| `technology-reuse-boundary-v1.md` | 自研 / 复用 / 适配主边界 |

## 当前外部生态基准

- `technology-ecosystem-benchmark-v1.md` — 综合生态基准；
- `desktop-ide-benchmark-v1.md` — Qt / VS Code Extension/Fork / Electron / Tauri；
- `agent-runtime-durable-execution-benchmark-v1.md` — OpenAI Agents / ADK / Microsoft Agent Framework / LangGraph / Temporal；
- `model-mcp-integration-benchmark-v1.md` — Provider 官方 SDK / MCP / A2A；
- `capability-artifact-signing-benchmark-v1.md` — OCI / ORAS / Sigstore/Cosign。

## V2 核心结论

> **复用机制，自有语义。**

HyAgent 自有：Requirement / Product / Goal 语义、Goal Stewardship、ADS Governance、Authority、Progress / Alignment、Evidence / Acceptance、Shared Semantic Truth、Experience / Capability Governance、Human-facing 产品工作台。

优先复用或适配：

- Qt framework，但不重造完整 IDE；
- 现有 IDE + VS Code companion；
- Git / LSP / DAP；
- Playwright；
- OpenAI / Anthropic / Gemini 官方 SDK；
- MCP 官方 SDK；
- A2A 外部 Agent 互操作；
- 可选 Agent Framework 适配器；
- SQLite / PostgreSQL；
- OIDC / OAuth2；
- OpenTelemetry；
- OCI / ORAS / Sigstore / Cosign；
- Temporal 仅在真实 durability / scale 阈值达到后再引入。

## V1 状态

- `technology-selection-v1.md`：第一轮由内向外的历史候选输入；
- `technology-selection-matrix-v1.md`：历史第一轮比较；
- `technology-validation-plan-v1.md`：已被 V2 技术验证计划替代；
- `technology-gate-v1.md`：历史 REWORK Gate，由 V2 评审替代。

## 中文展示规则

当前技术主线已完成 Human-facing 术语校正：

- `BUILD` → 自研；
- `REUSE` → 复用；
- `ADAPT` → 适配；
- `RETIRE` → 退役。

英文仅在机器枚举、Schema、代码标识、协议名和第三方正式技术名称中保留。

## 当前主线

`已接受 Detailed Design V1 → Technology Selection V2 → Human 技术选型评审 → Implementation WBS / Phase 0 技术验证`

Human 技术选型评审未通过前，Implementation WBS 继续 HOLD。