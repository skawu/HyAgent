# HyAgent Technology Selection

> 当前阶段：**TECHNOLOGY SELECTION V2 — PASS CANDIDATE / READY FOR HUMAN TECHNOLOGY GATE**  
> Product Gate：PASS  
> Architecture Gate：PASS  
> Detailed Design Gate：PASS  
> Human Corrections：`HRE-20260928-008` / `009` / `010`  
> Implementation WBS：**HOLD**

Technology Selection 必须同时完成两条证据链：

1. **Inside-out**：Accepted Product / Architecture / Detailed Design 决定技术必须满足什么；
2. **Outside-in**：主流产品、开放标准、官方 SDK、成熟 Framework 决定哪些能力根本不应该 HyAgent 再造一次。

核心方法：

`Requirement / Architecture Constraints → External Benchmark → BUILD / REUSE / ADAPT / RETIRE → Technology Proof → Human Technology Gate`

## 当前 Human Gate 入口

| 文档 | 用途 |
|---|---|
| `technology-selection-v2.md` | **当前 Technology Candidate** |
| `technology-gate-v2.md` | **当前 Human Technology Gate；Owner = PASS CANDIDATE** |
| `technology-validation-plan-v2.md` | Phase 0 TP-01..TP-20 Technology Proof |
| `technology-selection-criteria-v2.md` | 当前选型方法与 Gate 证据标准 |
| `technology-reuse-boundary-v1.md` | BUILD / REUSE / ADAPT 主边界 |

## 当前外部 Benchmark

- `technology-ecosystem-benchmark-v1.md` — 综合生态基准；
- `desktop-ide-benchmark-v1.md` — Qt / VS Code Extension/Fork / Electron / Tauri；
- `agent-runtime-durable-execution-benchmark-v1.md` — OpenAI Agents / ADK / MS Agent Framework / LangGraph / Temporal；
- `model-mcp-integration-benchmark-v1.md` — Provider official SDK / MCP / A2A；
- `capability-artifact-signing-benchmark-v1.md` — OCI / ORAS / Sigstore/Cosign。

## V2 核心结论

> **复用机制，自有语义。**

HyAgent 自有：Requirement / Product / Goal semantic、Goal Stewardship、ADS Governance、Authority、Progress/Alignment、Evidence/Acceptance、Shared Semantic Truth、Experience/Capability Governance、Human-facing Product Workbench。

优先复用/适配：

- Qt framework，但不重造完整 IDE；
- existing IDE + VS Code companion；
- Git / LSP / DAP；
- Playwright；
- OpenAI / Anthropic / Gemini official SDK；
- MCP official SDK；
- A2A external agent interoperability；
- optional Agent Framework adapters；
- SQLite / PostgreSQL；
- OIDC/OAuth2；
- OpenTelemetry；
- OCI / ORAS / Sigstore/Cosign；
- Temporal only when real durability/scale threshold justifies it。

## V1 状态

- `technology-selection-v1.md`：inside-out 历史候选输入；
- `technology-selection-matrix-v1.md`：历史第一轮比较；
- `technology-validation-plan-v1.md`：被 V2 Proof Plan 替代；
- `technology-gate-v1.md`：REWORK 历史 Gate，由 V2 Gate 替代。

## 当前主线

`Accepted Detailed Design V1 → Technology Selection V2 → Human Technology Gate → Implementation WBS / Phase 0 Technology Proof`

Technology Gate 未经 Human PASS 前，Implementation WBS 继续 HOLD。
