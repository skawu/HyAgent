# HyAgent Technology Selection

> 当前阶段：**TECHNOLOGY SELECTION — REWORK / EXTERNAL ECOSYSTEM BENCHMARK ACTIVE**  
> Product Gate：PASS  
> Architecture Gate：PASS  
> Detailed Design Gate：PASS  
> Human Correction：`HRE-20260928-008`  
> Implementation WBS：**HOLD**

本目录回答：

> **用哪些具体技术实现已经稳定的 Product / Architecture / Detailed Design 语义，同时尽可能复用主流开放标准、官方 SDK、成熟框架和生态能力，避免在 HyAgent 内部重复造轮子？**

技术选型必须同时完成两条证据链：

1. **Inside-out**：从 Accepted Product / Architecture / Detailed Design 推导实现约束；
2. **Outside-in**：对照主流 AI Coding、Agent Runtime、Model API、MCP/A2A、IDE Protocol、Tooling、Artifact/Signing 生态，决定 BUILD / REUSE / ADAPT / RETIRE。

只有两条证据链同时闭合，Technology Selection 才能再次提交 Human Gate。

## 当前入口

| 文档 | 用途 |
|---|---|
| `technology-ecosystem-benchmark-v1.md` | **当前主线。** 外部主流技术/标准/SDK/框架基准 |
| `technology-selection-criteria-v2.md` | **当前选型方法。** 五级评价 + BUILD/REUSE/ADAPT/RETIRE Gate 证据标准 |
| `technology-reuse-boundary-v1.md` | **复用边界。** 明确什么直接复用、什么做 Adapter、什么必须由 HyAgent 自有 |
| `model-mcp-integration-benchmark-v1.md` | **模型与 MCP 专项。** Provider SDK、Capability Router、MCP 三种接入模式、Agent Runtime 复用边界 |
| `technology-selection-v1.md` | Inside-out 第一轮候选技术栈；保留为输入，但不再是充分 Technology Gate 基线 |
| `technology-selection-matrix-v1.md` | 第一轮候选技术比较，待 V2 外部基准后重做 |
| `technology-validation-plan-v1.md` | 第一轮 PoC 计划，待 V2 更新 |
| `technology-gate-v1.md` | 当前 Gate：**REWORK / EXTERNAL BENCHMARK REQUIRED** |

## 当前已经形成的复用原则

> **通用基础设施尽量买/用/适配；只有 HyAgent 的产品语义与治理主干才自研。**

优先复用 / benchmark 的生态包括：

- OpenAI / Anthropic / Google 官方模型 SDK；
- MCP official protocol / SDK；
- A2A（外部独立 Agent interoperability）；
- Git / worktree；
- LSP / DAP / Tree-sitter；
- Playwright / Playwright MCP；
- SQLite / PostgreSQL；
- OIDC / OAuth2；
- OpenTelemetry；
- OCI / ORAS / Sigstore/Cosign；
- OpenAI Agents SDK / LangGraph / Temporal / AutoGen / Microsoft Agent Framework / Google ADK 等 Agent Runtime 候选。

HyAgent 自研边界保留在：Requirement/Product/Goal semantic、Goal Stewardship、ADS Governance、Authority、Evidence/Acceptance、Shared Semantic Truth、Experience/Capability Governance 与 Human-facing Product projection。

## V1 当前结论的变化

- Qt Desktop：从已选定降为 preferred candidate，需对 VS Code Extension/Fork、Electron/Tauri 做正式 benchmark；
- Go `hyagentd`：继续强候选，但需对 Agent Runtime 框架复用边界做评估；
- Model Adapter：官方 Provider SDK 优先，自定义 JSON-RPC 只作 escape hatch；
- Tool：MCP-first，HyAgent Native 只补治理和 MCP 无法表达的特有 execution metadata；
- Agent-to-Agent：优先评估 A2A；
- `.hycap` 自定义分发/签名：重新比较 OCI/ORAS/Sigstore；
- Code intelligence/debugger：优先 LSP/DAP/现有 IDE，不自研语言服务和调试器。

## 当前主线

`Accepted Detailed Design V1 → External Ecosystem Benchmark → Technology Selection V2 → Human Technology Gate → Implementation WBS`
