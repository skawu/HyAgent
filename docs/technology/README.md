# HyAgent 技术选型

> 当前阶段：**Technology Selection V2 — Human PASS / ACCEPTED**  
> 产品评审：PASS  
> 架构评审：PASS  
> 详细设计评审：PASS  
> 技术选型评审：PASS  
> Human Evidence：`HRE-20260928-013`  
> Implementation WBS：**ACTIVE**

技术选型必须同时完成两条证据链：

1. **由内向外**：已接受的产品 / 架构 / 详细设计决定技术必须满足什么；
2. **由外向内**：主流产品、开放标准、官方 SDK、成熟框架决定哪些能力根本不应该 HyAgent 再造一次。

核心方法：

`需求 / 架构约束 → 外部生态基准 → 自研 / 复用 / 适配 / 退役 → 技术验证 → Human 技术选型评审`

说明：`BUILD / REUSE / ADAPT / RETIRE` 仅保留为机器枚举；Human-facing 文档和界面使用“自研 / 复用 / 适配 / 退役”。

## 当前已接受基线

| 文档 | 用途 |
|---|---|
| `technology-selection-v2.md` | **当前技术基线** |
| `technology-gate-v2.md` | **Human 技术选型评审：PASS** |
| `technology-validation-plan-v2.md` | Phase 0 TP-01..TP-20 技术验证 |
| `technology-selection-criteria-v2.md` | 当前选型方法与评审证据标准 |
| `technology-reuse-boundary-v1.md` | 自研 / 复用 / 适配主边界 |

Decision：`.agents/decisions/technology/HYDEC-20260928-001-human-technology-selection-gate-pass-v2.md`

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

## 当前 Implementation 入口

技术选型评审通过不表示 TP 已经成功。当前执行：

- WBS：`../implementation/implementation-wbs-v1.md`
- GitHub 主线：#86
- 当前唯一 ACTIVE：#87 P0A-02 Semantic Fact Repository
- 后续依赖：#88 → #89 → #90 → #91 → #92

当前主线：

`Accepted Technology Selection V2 → Phase 0 技术验证 → MVS-01 → 真实用户试用 → Evidence 驱动复评`

技术基线不是永久冻结；核心 PoC 或真实用户 Evidence 可以触发受控重新选型。